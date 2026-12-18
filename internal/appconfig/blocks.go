package appconfig

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// App blocks keep their Vascula source in files beside the configuration:
// each entry of storefront_blocks names its file in source_file
// ("blocks/<key>.vasc") where the Developer API has the source inline. A
// popup embed with settings does the same in storefront_embeds
// ("embeds/<key>.vasc"); embeds without a source have neither. Load reads the
// files in; Split writes them out.

// BlocksField is the configuration field that lists the app's blocks.
const BlocksField = "storefront_blocks"

// BlocksDir is where pull writes block sources, next to the configuration.
const BlocksDir = "blocks"

// EmbedsField lists the app's storefront embeds; EmbedsDir is where pull
// writes popup embed sources.
const (
	EmbedsField = "storefront_embeds"
	EmbedsDir   = "embeds"
)

// sourceLists are the configuration lists whose entries may keep a source in
// a file: field, directory, whether every entry has one, and its name.
var sourceLists = []struct {
	field, dir, noun string
	required         bool
}{
	{BlocksField, BlocksDir, "block", true},
	{EmbedsField, EmbedsDir, "embed", false},
}

// maxBlockFile bounds one block source file; the platform's own limit is
// lower and is checked by `tringify app block check`.
const maxBlockFile = 1 << 20

var blockKey = regexp.MustCompile(`^[a-z0-9]+(?:[-_][a-z0-9]+)*$`)

// field is one member of a JSON object, in document order.
type field struct {
	name  string
	value json.RawMessage
}

// fields reads a JSON object's members in order.
func fields(raw []byte) ([]field, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := decoder.Token(); err != nil || tok != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	var out []field
	for decoder.More() {
		tok, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		name, _ := tok.(string)
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		out = append(out, field{name, value})
	}
	return out, nil
}

func object(members []field) []byte {
	var out bytes.Buffer
	out.WriteByte('{')
	for i, m := range members {
		if i > 0 {
			out.WriteByte(',')
		}
		name, _ := json.Marshal(m.name)
		out.Write(name)
		out.WriteByte(':')
		out.Write(m.value)
	}
	out.WriteByte('}')
	return out.Bytes()
}

// mapBlocks rewrites each block entry of a configuration with change,
// keeping every other field and the field order as they are.
func mapBlocks(raw []byte, change func(i int, block []field) ([]field, error)) ([]byte, error) {
	return mapEntries(raw, BlocksField, change)
}

// mapEntries is mapBlocks for any list of objects named list.
func mapEntries(raw []byte, list string, change func(i int, block []field) ([]field, error)) ([]byte, error) {
	top, err := fields(raw)
	if err != nil {
		return nil, err
	}
	for t := range top {
		if top[t].name != list || string(top[t].value) == "null" {
			continue
		}
		var entries []json.RawMessage
		if err := json.Unmarshal(top[t].value, &entries); err != nil {
			return nil, fmt.Errorf("%s must be a list", list)
		}
		out := make([][]byte, len(entries))
		for i, entry := range entries {
			block, err := fields(entry)
			if err != nil {
				return nil, fmt.Errorf("%s entry %d is not an object", list, i+1)
			}
			if block, err = change(i, block); err != nil {
				return nil, err
			}
			out[i] = object(block)
		}
		top[t].value = append(append([]byte{'['}, bytes.Join(out, []byte{','})...), ']')
	}
	return Format(object(top))
}

func fieldValue(block []field, name string) (json.RawMessage, bool) {
	for _, f := range block {
		if f.name == name {
			return f.value, true
		}
	}
	return nil, false
}

func stringField(block []field, name string) (string, bool) {
	for _, f := range block {
		if f.name == name {
			var s string
			if json.Unmarshal(f.value, &s) != nil {
				return "", false
			}
			return s, true
		}
	}
	return "", false
}

// BlockFile is a block source file, relative to the configuration's
// directory with forward slashes.
type BlockFile struct {
	Key, Path string
	Source    []byte
}

// Split turns a configuration as the API serves it into the file Load
// reads: each block's source moves to blocks/<key>.vasc, named by
// source_file in place of source.
func Split(raw []byte) ([]byte, []BlockFile, error) {
	var files []BlockFile
	out, err := mapBlocks(raw, func(_ int, block []field) ([]field, error) {
		key, _ := stringField(block, "key")
		kept := block[:0]
		for _, f := range block {
			if f.name != "strings" {
				kept = append(kept, f)
				continue
			}
			if !blockKey.MatchString(key) || len(key) > 40 {
				return nil, fmt.Errorf("block key %q cannot name a directory", key)
			}
			strs, err := splitBlockStrings(key, f.value)
			if err != nil {
				return nil, err
			}
			for _, s := range strs {
				files = append(files, BlockFile{Key: key, Path: s.Path, Source: s.Data})
			}
		}
		return kept, nil
	})
	if err != nil {
		return nil, nil, err
	}
	for _, l := range sourceLists {
		out, err = mapEntries(out, l.field, func(i int, block []field) ([]field, error) {
			key, _ := stringField(block, "key")
			source, ok := stringField(block, "source")
			if !ok {
				if l.required {
					return nil, fmt.Errorf("%s %q has no source", l.noun, key)
				}
				return block, nil
			}
			if !blockKey.MatchString(key) || len(key) > 40 {
				return nil, fmt.Errorf("%s %d has key %q, which cannot name a file", l.noun, i+1, key)
			}
			name := l.dir + "/" + key + ".vasc"
			files = append(files, BlockFile{Key: key, Path: name, Source: []byte(source)})
			for j := range block {
				if block[j].name == "source" {
					block[j] = field{"source_file", mustJSON(name)}
				}
			}
			return block, nil
		})
		if err != nil {
			return nil, nil, err
		}
	}
	return out, files, nil
}

func mustJSON(v any) json.RawMessage {
	out, _ := json.Marshal(v)
	return out
}

// Load reads the configuration at file with each block's source read from
// its source_file. It returns the document and its JSON as the API takes
// it, and each block's file.
func Load(file string) (Document, []byte, []BlockFile, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, nil, err
	}
	if _, err := Parse(raw); err != nil {
		return nil, nil, nil, fmt.Errorf("%s is %w", file, err)
	}
	dir := filepath.Dir(file)
	var files []BlockFile
	inline := raw
	for _, l := range sourceLists {
		inline, err = mapEntries(inline, l.field, func(i int, block []field) ([]field, error) {
			key, _ := stringField(block, "key")
			label := fmt.Sprintf("%s %q", l.noun, key)
			if key == "" {
				label = fmt.Sprintf("%s %d", l.noun, i+1)
			}
			if _, ok := stringField(block, "source"); ok {
				return nil, fmt.Errorf("%s: %s keeps its source in a file; replace \"source\" with \"source_file\": \"%s/%s.vasc\"", file, label, l.dir, key)
			}
			name, ok := stringField(block, "source_file")
			if !ok || name == "" {
				if !l.required {
					return block, nil
				}
				return nil, fmt.Errorf("%s: %s needs \"source_file\", the path of its .vasc file, such as \"%s/%s.vasc\"", file, label, l.dir, key)
			}
			clean := path.Clean(name)
			if path.IsAbs(name) || strings.Contains(name, `\`) || clean == ".." || strings.HasPrefix(clean, "../") || clean != name {
				return nil, fmt.Errorf("%s: %s source_file %q must be a relative path inside the project, such as \"%s/%s.vasc\"", file, label, name, l.dir, key)
			}
			local := filepath.Join(dir, filepath.FromSlash(name))
			info, err := os.Stat(local)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", file, label, err)
			}
			if !info.Mode().IsRegular() || info.Size() > maxBlockFile {
				return nil, fmt.Errorf("%s: %s source_file %s must be a file of at most 1 MiB", file, label, name)
			}
			source, err := os.ReadFile(local)
			if err != nil {
				return nil, err
			}
			files = append(files, BlockFile{Key: key, Path: name, Source: source})
			for j := range block {
				if block[j].name == "source_file" {
					block[j] = field{"source", mustJSON(string(source))}
				}
			}
			if l.field != BlocksField {
				return block, nil
			}
			if _, ok := fieldValue(block, "strings"); ok {
				return nil, fmt.Errorf("%s: %s keeps its strings in files; move \"strings\" to %s/<language>.json", file, label, StringsDir(key))
			}
			strs, err := loadBlockStrings(dir, file, label, key)
			if err != nil {
				return nil, err
			}
			if strs != nil {
				block = append(block, field{"strings", mustJSON(strs)})
			}
			return block, nil
		})
		if err != nil {
			return nil, nil, nil, err
		}
	}
	doc, err := Parse(inline)
	if err != nil {
		return nil, nil, nil, err
	}
	return doc, inline, files, nil
}

// Write saves a configuration as the API serves it: the file with
// source_file references, and each block's source in its file. It returns
// the block files that were written and the .vasc files in blocks/ that no
// block names any more, which it leaves in place.
func Write(file string, raw []byte) (written []string, unused []string, err error) {
	doc, files, err := Split(raw)
	if err != nil {
		return nil, nil, err
	}
	dir := filepath.Dir(file)
	named := map[string]bool{}
	for _, f := range files {
		named[f.Path] = true
		local := filepath.Join(dir, filepath.FromSlash(f.Path))
		if current, err := os.ReadFile(local); err == nil && bytes.Equal(current, f.Source) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
			return nil, nil, err
		}
		if err := os.WriteFile(local, f.Source, 0o644); err != nil {
			return nil, nil, err
		}
		written = append(written, f.Path)
	}
	if err := os.WriteFile(file, doc, 0o644); err != nil {
		return nil, nil, err
	}
	for _, l := range sourceLists {
		entries, _ := os.ReadDir(filepath.Join(dir, l.dir))
		for _, e := range entries {
			name := l.dir + "/" + e.Name()
			if e.Type().IsRegular() && strings.HasSuffix(e.Name(), ".vasc") && !named[name] {
				unused = append(unused, name)
			}
		}
	}
	sort.Strings(unused)
	return written, unused, nil
}

// SourceFiles maps each block key in a configuration file to its
// source_file, for pointing at the file a problem is in. Blocks without
// one are left out.
func SourceFiles(file string) map[string]string {
	out := map[string]string{}
	raw, err := os.ReadFile(file)
	if err != nil {
		return out
	}
	_, _ = mapBlocks(raw, func(_ int, block []field) ([]field, error) {
		key, _ := stringField(block, "key")
		if name, ok := stringField(block, "source_file"); ok {
			out[key] = name
		}
		return block, nil
	})
	return out
}

// AppendBlock adds block, a declaration with its source inline, to the end
// of a configuration's storefront_blocks.
func AppendBlock(raw []byte, block any) ([]byte, error) {
	top, err := fields(raw)
	if err != nil {
		return nil, err
	}
	entry, err := json.Marshal(block)
	if err != nil {
		return nil, err
	}
	for t := range top {
		if top[t].name != BlocksField {
			continue
		}
		var entries []json.RawMessage
		if string(top[t].value) != "null" {
			if err := json.Unmarshal(top[t].value, &entries); err != nil {
				return nil, fmt.Errorf("%s must be a list", BlocksField)
			}
		}
		top[t].value = mustJSON(append(entries, entry))
		return Format(object(top))
	}
	top = append(top, field{BlocksField, mustJSON([]json.RawMessage{entry})})
	return Format(object(top))
}
