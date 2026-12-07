package main

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"

	"github.com/tringify/cli/internal/devapi"
)

// appLanguages lists the values of supported_languages in tringify.app.json:
// the languages of Store Admin, read from the same public API the Developer
// Portal's Admin App Bridge page reads, so the list is never kept here.
func (a *app) appLanguages(ctx context.Context, args []string) error {
	fs := newFlags("app languages [--json]",
		"List the Store Admin languages an embedded app can support: the values of supported_languages in tringify.app.json. English is always supported; merchants using a language the app doesn't list see English.")
	asJSON := fs.Bool("json", false, "print the result as JSON")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	var languages []struct {
		Code       string `json:"code"`
		Name       string `json:"name"`
		NativeName string `json:"native_name"`
	}
	if err := devapi.Public(a.devAPIBase, version).Do(ctx, http.MethodGet, "/ui-languages", nil, &languages); err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(a.stdout).Encode(languages)
	}
	for _, l := range languages {
		a.printf("%-4s %s (%s)\n", l.Code, l.Name, l.NativeName)
	}
	return nil
}

// appScopes lists the values of store_scopes in tringify.app.json, the
// Store API permissions merchants approve, read from the same public API the
// Developer Portal's Permissions page reads.
func (a *app) appScopes(ctx context.Context, args []string) error {
	fs := newFlags("app scopes [--json]",
		"List the Store API permissions an app can ask for: the values of store_scopes in tringify.app.json, by group. Merchants approve the list when they install the app.")
	asJSON := fs.Bool("json", false, "print the result as JSON")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	type scope struct {
		Name          string   `json:"name"`
		Label         string   `json:"label"`
		ResourceLabel string   `json:"resource_label"`
		Description   string   `json:"description"`
		Implies       []string `json:"implies,omitempty"`
		SortOrder     int      `json:"sort_order"`
	}
	var data struct {
		Scopes []struct {
			Category  string  `json:"category"`
			SortOrder int     `json:"sort_order"`
			Scopes    []scope `json:"scopes"`
		} `json:"scopes"`
	}
	if err := devapi.Public(a.devAPIBase, version).Do(ctx, http.MethodGet, "/scopes", nil, &data); err != nil {
		return err
	}
	groups := data.Scopes
	sort.SliceStable(groups, func(i, j int) bool { return groups[i].SortOrder < groups[j].SortOrder })
	if *asJSON {
		return json.NewEncoder(a.stdout).Encode(groups)
	}
	for i, g := range groups {
		if i > 0 {
			a.printf("\n")
		}
		a.printf("%s\n", g.Category)
		sort.SliceStable(g.Scopes, func(x, y int) bool { return g.Scopes[x].SortOrder < g.Scopes[y].SortOrder })
		for _, s := range g.Scopes {
			a.printf("  %-36s %s %s\n", s.Name, s.Label, s.ResourceLabel)
		}
	}
	return nil
}
