package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// appEvents lists what server_events in tringify.app.json can name: the
// events and their payload fields, consent purposes, page context, extra
// identifiers and traffic surfaces. It reads the same registry the Developer
// Portal's Event Delivery page reads, so the list is never kept here.
func (a *app) appEvents(ctx context.Context, args []string) error {
	fs := newFlags("app events [--event TYPE] [--json]",
		"List what server_events in tringify.app.json can declare: event types (event_types) with their payload fields (payload_projection), consent purposes (consent_purposes), page context (context_fields), extra identifiers (envelope_fields) and traffic surfaces (surfaces). --event shows one event's payload fields with their descriptions.")
	eventType := fs.String("event", "", "show one event's payload fields")
	asJSON := fs.Bool("json", false, "print the registry as JSON")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	type option struct {
		ID         string   `json:"id"`
		Label      string   `json:"label"`
		Hint       string   `json:"hint"`
		Transports []string `json:"transports,omitempty"`
		Scope      string   `json:"required_scope,omitempty"`
		Capability string   `json:"required_capability,omitempty"`
		Purpose    string   `json:"required_purpose,omitempty"`
		Default    bool     `json:"default,omitempty"`
	}
	type field struct {
		Name        string `json:"name"`
		Type        string `json:"type"`
		Required    bool   `json:"required"`
		Description string `json:"description"`
	}
	type event struct {
		Type           string  `json:"type"`
		Name           string  `json:"name"`
		Category       string  `json:"category"`
		Reliability    string  `json:"reliability"`
		DefaultPurpose string  `json:"default_consent_purpose"`
		Browser        bool    `json:"browser_eligible"`
		Server         bool    `json:"server_app_eligible"`
		PayloadFields  []field `json:"payload_fields"`
	}
	var raw json.RawMessage
	if err := api.Do(ctx, http.MethodGet, "/apps/event-delivery/registry", nil, &raw); err != nil {
		return err
	}
	if *asJSON && *eventType == "" {
		_, err := a.stdout.Write(append(raw, '\n'))
		return err
	}
	var reg struct {
		SchemaVersion   int      `json:"schema_version"`
		Events          []event  `json:"events"`
		Categories      []option `json:"categories"`
		ConsentPurposes []option `json:"consent_purposes"`
		ContextFields   []option `json:"context_fields"`
		EnvelopeFields  []option `json:"envelope_fields"`
		Surfaces        []option `json:"traffic_surfaces"`
	}
	if err := json.Unmarshal(raw, &reg); err != nil {
		return err
	}
	if *eventType != "" {
		for _, e := range reg.Events {
			if e.Type != *eventType {
				continue
			}
			if *asJSON {
				return json.NewEncoder(a.stdout).Encode(e)
			}
			a.printf("%s (%s): %s\n", e.Name, e.Type, transportsOf(e.Browser, e.Server))
			for _, f := range e.PayloadFields {
				required := ""
				if f.Required {
					required = ", required"
				}
				a.printf("  %-24s %s%s. %s\n", f.Name, f.Type, required, f.Description)
			}
			return nil
		}
		return fmt.Errorf("unknown event %q: `tringify app events` lists them", *eventType)
	}
	a.printf("Events (schema_version %d)\n", reg.SchemaVersion)
	for _, c := range reg.Categories {
		a.printf("  %s\n", c.Label)
		for _, e := range reg.Events {
			if e.Category != c.ID || (!e.Browser && !e.Server) {
				continue
			}
			names := make([]string, 0, len(e.PayloadFields))
			for _, f := range e.PayloadFields {
				names = append(names, f.Name)
			}
			a.printf("    %-22s %-16s %s; fields: %s\n", e.Type, transportsOf(e.Browser, e.Server), e.DefaultPurpose, strings.Join(names, ", "))
		}
	}
	section := func(title string, options []option) {
		a.printf("\n%s\n", title)
		for _, o := range options {
			notes := []string{}
			if len(o.Transports) > 0 {
				notes = append(notes, strings.Join(o.Transports, "+"))
			}
			if o.Scope != "" {
				notes = append(notes, "needs "+o.Scope)
			}
			if o.Capability != "" {
				notes = append(notes, "needs "+o.Capability)
			}
			if o.Purpose != "" {
				notes = append(notes, "needs an event with the "+o.Purpose+" purpose")
			}
			if o.Default {
				notes = append(notes, "default")
			}
			suffix := ""
			if len(notes) > 0 {
				suffix = " (" + strings.Join(notes, ", ") + ")"
			}
			a.printf("  %-26s %s%s\n", o.ID, o.Label, suffix)
		}
	}
	section("Consent purposes (consent_purposes)", reg.ConsentPurposes)
	section("Page context, server delivery (context_fields)", reg.ContextFields)
	section("Extra identifiers (envelope_fields)", reg.EnvelopeFields)
	section("Traffic surfaces, server delivery (surfaces)", reg.Surfaces)
	a.printf("\n`tringify app events --event TYPE` describes one event's payload fields.\n")
	return nil
}

func transportsOf(browser, server bool) string {
	switch {
	case browser && server:
		return "browser+server"
	case server:
		return "server only"
	case browser:
		return "browser only"
	}
	return "none"
}
