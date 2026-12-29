package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
)

// The command list, shown by `tringify help` and printed as JSON by
// `tringify commands --json` for documentation generators. Every command
// listed here must answer `--help`; with TRINGIFY_DESCRIBE=json that prints
// the command's usage line, summary and flags as JSON (see newFlags).
type commandEntry struct {
	Path    string `json:"path"`
	Summary string `json:"summary"`
}

type commandGroup struct {
	Title    string         `json:"title"`
	Commands []commandEntry `json:"commands"`
}

var commandGroups = []commandGroup{
	{Title: "Account", Commands: []commandEntry{
		{"login", "Sign in to a developer organization"},
		{"login --store", "Sign in to a store (for theme push and theme dev)"},
		{"logout", "Sign out and revoke access"},
		{"whoami", "Show who you are signed in as"},
	}},
	{Title: "Themes", Commands: []commandEntry{
		{"theme init [DIR]", "Create a theme from Canvas, the default theme"},
		{"theme preview [DIR]", "Preview the theme locally with sample content"},
		{"theme build [DIR]", "Compile src/sections into sections/*.vasc"},
		{"theme check [DIR]", "Validate the theme"},
		{"theme package [DIR]", "Write an upload-ready ZIP"},
		{"theme context [DIR]", "Print the sample data a preview page receives"},
		{"theme contract", "Print the theme author contract as JSON"},
		{"theme components", "Copy the shared storefront components into your section sources"},
		{"theme reference", "Write the theme's reference pages (docs/ref-*.md) for theme docs"},
		{"theme push", "Add the theme to a store as a new, unpublished theme"},
		{"theme dev", "Sync your edits into an unpublished theme on a store"},
		{"theme pull", "Download a store theme or a published version into a new directory"},
		{"theme diff", "Compare the theme with a published version of your listing"},
		{"theme listings", "List your organization's theme listings"},
		{"theme create", "Create a free theme listing"},
		{"theme update", "Change a listing's text, category, screenshots, style covers and hero images"},
		{"theme categories", "List the Theme Store categories"},
		{"theme docs", "Publish the theme's documentation from markdown files"},
		{"theme docs status", "Show the theme documentation's draft, review and published version"},
		{"theme submit", "Submit a listing for Theme Store review"},
		{"theme publish", "Publish the theme as a new version of a listing"},
	}},
	{Title: "Apps", Commands: []commandEntry{
		{"app list", "List your organization's apps"},
		{"app create", "Create an app (choose its handle with --handle)"},
		{"app categories", "List the subcategory IDs for app create and app listing update"},
		{"app scopes", "List the Store API permissions for store_scopes in tringify.app.json"},
		{"app events", "List the events, payload fields and options for server_events in tringify.app.json"},
		{"app languages", "List the Store Admin languages for supported_languages in tringify.app.json"},
		{"app init", "Create a project for an app from the app starter"},
		{"app config pull", "Write the app's configuration to tringify.app.json"},
		{"app config push", "Replace the app's draft configuration with tringify.app.json"},
		{"app config check", "Check tringify.app.json with the app platform's rules, without pushing"},
		{"app block check", "Check the app's blocks with the app platform's rules"},
		{"app block context", "Print the sample data each app block receives on a page"},
		{"app block preview", "Preview the app's blocks inside a theme, as a store renders them"},
		{"app install-link", "Create a link that installs the app on a store"},
		{"app connect-link", "Print the link your own site sends merchants to, to connect a store"},
		{"app release", "Release the draft as a new version (--bump, or --version X.Y.Z)"},
		{"app versions", "List the app's versions"},
		{"app listing show", "Show the app's App Store listing"},
		{"app listing update", "Change the listing's text, support email, icon and screenshots"},
		{"app plan", "Show the app's plan, with its price, usage terms and features"},
		{"app plan update", "Change the plan's name, description, features or usage terms (--submit to send it for review)"},
		{"app privacy push", "Save privacy.md as the draft privacy policy (--submit to send it for review)"},
		{"app privacy status", "Show the privacy policy's draft, review and published version"},
		{"app terms push", "Save terms.md as the draft terms of service (--submit to send it for review)"},
		{"app terms status", "Show the terms of service's draft, review and published version"},
		{"app docs push", "Save docs/*.md as the draft documentation (--submit to send it for review)"},
		{"app docs status", "Show the documentation's draft, review and published version"},
		{"app api push", "Save api/*.md as the draft API reference (--submit to send it for review)"},
		{"app api status", "Show the API reference's draft, review and published version"},
		{"app publish VERSION", "Publish an approved version"},
		{"app unlist", "Take a published app out of the App Store; stores that have it keep it"},
		{"app relist", "List an unlisted app in the App Store again"},
		{"app webhook test", "Send a test webhook to the app's webhook URL"},
		{"app webhook rotate-key", "Issue a new webhook signing secret; requests are also signed with the previous one for 72 hours"},
		{"app webhook finish-rotation", "Stop signing requests with the previous webhook signing secret now"},
		{"app secret rotate", "Issue a new client secret; the previous one keeps working for 72 hours"},
		{"app secret finish-rotation", "Stop accepting the previous client secret now"},
		{"app deliveries", "List webhook deliveries to the app"},
		{"app retire", "Check whether the app can be retired, then confirm in the Developer Portal"},
		{"app delete", "Check whether the app can be deleted (never used only), then confirm in the Developer Portal"},
	}},
	{Title: "OAuth Apps (Sign in with Tringify)", Commands: []commandEntry{
		{"oauth-app list", "List your organization's OAuth apps"},
		{"oauth-app show", "Show an OAuth app's status, client ID, redirect URIs and issuer"},
		{"oauth-app create", "Create an OAuth app; its client secret is shown once"},
		{"oauth-app rename", "Change the name people see when they sign in"},
		{"oauth-app redirect-uris", "List, add or remove redirect URIs"},
		{"oauth-app activate", "Let people sign in with the OAuth app"},
		{"oauth-app disable", "Stop new sign-ins at once"},
		{"oauth-app secret rotate", "Issue a new client secret; the previous one keeps working for 72 hours"},
		{"oauth-app secret finish-rotation", "Stop accepting the previous client secret now"},
		{"oauth-app delete", "Delete an OAuth app; it leaves everyone's Connected Apps"},
	}},
	{Title: "Merchant support", Commands: []commandEntry{
		{"support cases list", "List support cases from merchants who use your apps and themes"},
		{"support cases get", "Show a case with its messages and what the merchant shared"},
		{"support cases reply", "Reply to the merchant (--solve to mark it solved)"},
		{"support cases note", "Add an internal note only your team sees"},
		{"support cases solve", "Mark a case solved"},
		{"support cases reopen", "Open a case solved in the last 7 days again"},
		{"support cases assign", "Assign a case to a member, yourself or no one"},
		{"support settings get", "Show your organization's support settings"},
	}},
	{Title: "Development stores", Commands: []commandEntry{
		{"store list", "List your organization's development stores"},
		{"store create", "Create a development store"},
	}},
}

const usageHead = `Tringify CLI

Usage:
  tringify <command> [flags]

`

const usageTail = `
Publishing from GitHub Actions (trusted publishing, no stored secret):
  In a job with "permissions: id-token: write", or with --oidc, these commands
  exchange the job's ID token for a short-lived publishing token instead of
  using a login: theme publish, theme docs [status], theme update,
  app config check|push, app release, app publish, app docs push|status.
  --listing is optional for the theme commands; questions need --yes.

Other:
  version               Print the CLI version
  commands --json       List every command as JSON, for tools

Run "tringify <command> --help" for details.
`

var usage = renderUsage()

func renderUsage() string {
	var b strings.Builder
	b.WriteString(usageHead)
	for _, g := range commandGroups {
		b.WriteString(g.Title + ":\n")
		for _, c := range g.Commands {
			fmt.Fprintf(&b, "  %-21s %s\n", c.Path, c.Summary)
		}
		b.WriteString("\n")
	}
	b.WriteString(strings.TrimPrefix(usageTail, "\n"))
	return b.String()
}

// commands prints the command list; --json prints it for tools.
func (a *app) commands(args []string) error {
	fs := newFlags("commands [--json]", "List every command.")
	asJSON := fs.Bool("json", false, "print the command list as JSON")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	if !*asJSON {
		fmt.Fprint(a.stdout, usage)
		return nil
	}
	enc := json.NewEncoder(a.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{"version": version, "groups": commandGroups})
}

type flagDescription struct {
	Name    string `json:"name"`
	Usage   string `json:"usage"`
	Default string `json:"default,omitempty"`
	Bool    bool   `json:"bool,omitempty"`
}

// describeFlags prints one command's usage line, summary and flags as JSON.
func describeFlags(w io.Writer, name, summary string, fs *flag.FlagSet) {
	out := struct {
		Usage   string            `json:"usage"`
		Summary string            `json:"summary"`
		Flags   []flagDescription `json:"flags"`
	}{Usage: "tringify " + name, Summary: summary, Flags: []flagDescription{}}
	fs.VisitAll(func(f *flag.Flag) {
		d := flagDescription{Name: f.Name, Usage: f.Usage, Default: f.DefValue}
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			d.Bool = true
			if d.Default == "false" {
				d.Default = ""
			}
		}
		out.Flags = append(out.Flags, d)
	})
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(out)
}
