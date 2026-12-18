package appconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// A hosted_surface block's storefront words live beside its source, one file
// per language: blocks/<key>/locales/<lang>.json, a flat object of dotted
// keys and plain-text values with {placeholder}s ({"upload.button": "Upload
// a photo"}). en.json is the source; other languages are optional, and the
// platform translates the store languages left out. The Developer API takes
// them inline as the block's "strings" (language → key → text); Load reads
// the files in and Split writes them out.

// StringsDir is where a block's language files live, relative to the
// configuration: blocks/<key>/locales.
func StringsDir(key string) string { return BlocksDir + "/" + key + "/locales" }

// maxStringsFile bounds one language file; the platform's own limits are
// lower and are checked by `tringify app block check`.
const maxStringsFile = 256 << 10

var localeFile = regexp.MustCompile(`^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8})?\.json$`)

// StringsFile is one block language file, relative to the configuration's
// directory with forward slashes.
type StringsFile struct {
	Path string
	Data []byte
}

// loadBlockStrings reads blocks/<key>/locales/*.json under dir. nil when the
// block has none.
func loadBlockStrings(dir, file, label, key string) (map[string]map[string]string, error) {
	local := filepath.Join(dir, filepath.FromSlash(StringsDir(key)))
	entries, err := os.ReadDir(local)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", file, label, err)
	}
	out := map[string]map[string]string{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		rel := StringsDir(key) + "/" + name
		if !localeFile.MatchString(name) {
			return nil, fmt.Errorf("%s: %s must be named after a language code, such as en.json, fr.json or pt-BR.json", file, rel)
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() > maxStringsFile {
			return nil, fmt.Errorf("%s: %s must be a file of at most 256 KiB", file, rel)
		}
		raw, err := os.ReadFile(filepath.Join(local, name))
		if err != nil {
			return nil, err
		}
		var texts map[string]any
		if err := json.Unmarshal(raw, &texts); err != nil {
			return nil, fmt.Errorf("%s: %s must be a JSON object of keys and texts: %v", file, rel, err)
		}
		flat := make(map[string]string, len(texts))
		for k, v := range texts {
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("%s: %s: %q must be text; write nested keys flat with dots, such as \"upload.button\"", file, rel, k)
			}
			flat[k] = s
		}
		out[strings.TrimSuffix(name, ".json")] = flat
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// splitBlockStrings turns a block's inline strings into its language files.
func splitBlockStrings(key string, raw json.RawMessage) ([]StringsFile, error) {
	var strs map[string]map[string]string
	if err := json.Unmarshal(raw, &strs); err != nil {
		return nil, fmt.Errorf("block %q strings must map languages to keys and texts", key)
	}
	locales := make([]string, 0, len(strs))
	for locale := range strs {
		locales = append(locales, locale)
	}
	sort.Strings(locales)
	var files []StringsFile
	for _, locale := range locales {
		if !localeFile.MatchString(locale + ".json") {
			return nil, fmt.Errorf("block %q has strings for %q, which cannot name a file", key, locale)
		}
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(strs[locale]); err != nil {
			return nil, err
		}
		files = append(files, StringsFile{Path: StringsDir(key) + "/" + locale + ".json", Data: b.Bytes()})
	}
	return files, nil
}
