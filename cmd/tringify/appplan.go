package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/tringify/cli/internal/appconfig"
)

// App plans: what merchants choose between when they install the app, and
// what each plan includes. A published plan is changed through a new draft
// revision of it; submitting the draft sends it for review, and an approved
// revision reaches the App Store with the app's next release.

type planRevision struct {
	ID              string          `json:"id"`
	PlanID          string          `json:"plan_id"`
	Revision        int             `json:"revision"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	Features        []string        `json:"features"`
	BillingInterval string          `json:"billing_interval"`
	TrialDays       int             `json:"trial_days"`
	CommercialModel string          `json:"commercial_model"`
	Status          string          `json:"status"`
	StatusLabel     string          `json:"status_label"`
	IsDefault       bool            `json:"is_default"`
	UsageTerms      *planUsageTerms `json:"usage_terms,omitempty"`
}

type planUsageTerms struct {
	Terms string `json:"terms"`
}

type planPrice struct {
	PlanRevisionID       string   `json:"plan_revision_id"`
	LegalEntityID        string   `json:"legal_entity_id"`
	PricePointID         *string  `json:"price_point_id,omitempty"`
	Currency             string   `json:"currency"`
	FormattedAmount      string   `json:"formatted_amount"`
	EligibleCountryCodes []string `json:"eligible_country_codes"`
}

type planBundle struct {
	Plans  []planRevision `json:"plans"`
	Prices []planPrice    `json:"prices"`
}

func (a *app) appPlans(ctx context.Context, args []string) error {
	fs := newFlags("app plans [--app ID] [--all]", "List the app's plans: each revision's name, status, price, usage terms and features. Retired revisions show with --all. Change one with `tringify app plan update REVISION_ID`.")
	appFlag := fs.String("app", "", "app ID (default: app_id in "+appconfig.FileName+")")
	file := fs.String("file", appconfig.FileName, "configuration file")
	all := fs.Bool("all", false, "include retired revisions")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	appID, err := appTarget(*appFlag, *file)
	if err != nil {
		return err
	}
	bundle, err := a.loadPlans(ctx, appID)
	if err != nil {
		return err
	}
	if len(bundle.Plans) == 0 {
		a.println("This app has no plans.")
		return nil
	}
	for _, plan := range bundle.Plans {
		if plan.Status == "retired" && !*all {
			continue
		}
		status := plan.StatusLabel
		if status == "" {
			status = plan.Status
		}
		a.printf("%s  (revision %d, %s)\n", plan.Name, plan.Revision, status)
		a.printf("  %-14s %s\n", "ID:", plan.ID)
		a.printf("  %-14s %s\n", "Billing:", planBilling(plan, bundle.Prices))
		if plan.UsageTerms != nil && plan.UsageTerms.Terms != "" {
			a.printf("  %-14s %s\n", "Usage terms:", plan.UsageTerms.Terms)
		}
		if plan.Description != "" {
			a.printf("  %-14s %s\n", "Description:", plan.Description)
		}
		for i, feature := range plan.Features {
			label := ""
			if i == 0 {
				label = "Features:"
			}
			a.printf("  %-14s - %s\n", label, feature)
		}
		a.println("")
	}
	return nil
}

// planBilling is the plan's model and its first market price, in words.
func planBilling(plan planRevision, prices []planPrice) string {
	switch plan.CommercialModel {
	case "free":
		return "Free"
	case "usage":
		return "Usage charges only"
	}
	for _, price := range prices {
		if price.PlanRevisionID == plan.ID && price.FormattedAmount != "" {
			return price.FormattedAmount + " / " + plan.BillingInterval
		}
	}
	return plan.BillingInterval
}

func (a *app) appPlan(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] != "update" {
		return errors.New("usage: tringify app plan update REVISION_ID [flags]")
	}
	return a.appPlanUpdate(ctx, args[1:])
}

func (a *app) appPlanUpdate(ctx context.Context, args []string) error {
	fs := newFlags("app plan update REVISION_ID [--app ID] [--name N] [--description D] [--feature F]... [--usage-terms T] [--submit]",
		"Change a plan's name, description, features or usage terms. Only the parts you pass change; passing --feature replaces all features, in the order given. A published plan gets a new draft revision with the change (stores already on the plan keep theirs); a draft is changed in place. --submit sends the draft for review. An approved plan reaches the App Store with the next `tringify app release` and `tringify app publish`.")
	appFlag := fs.String("app", "", "app ID (default: app_id in "+appconfig.FileName+")")
	file := fs.String("file", appconfig.FileName, "configuration file")
	name := fs.String("name", "", "plan name")
	description := fs.String("description", "", "plan description")
	usageTerms := fs.String("usage-terms", "", "what the app charges for, for plans with usage charges")
	submit := fs.Bool("submit", false, "send the draft for review")
	var features stringList
	fs.Var(&features, "feature", "a feature line; repeat for each, in display order")
	rest, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(rest) != 1 {
		return errors.New("usage: tringify app plan update REVISION_ID [flags]")
	}
	revisionID := rest[0]
	appID, err := appTarget(*appFlag, *file)
	if err != nil {
		return err
	}
	bundle, err := a.loadPlans(ctx, appID)
	if err != nil {
		return err
	}
	var current *planRevision
	for i := range bundle.Plans {
		if bundle.Plans[i].ID == revisionID {
			current = &bundle.Plans[i]
		}
	}
	if current == nil {
		return fmt.Errorf("no plan revision %s on this app (list them with `tringify app plans`)", revisionID)
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	base := "/apps/" + url.PathEscape(appID) + "/pricing/plans/"
	draft := *current
	if current.Status != "draft" {
		var created planRevision
		if err := api.Do(ctx, http.MethodPost, base+url.PathEscape(current.ID)+"/successor", map[string]any{}, &created); err != nil {
			return fmt.Errorf("could not start a new revision of %s: %w", current.Name, err)
		}
		draft.ID, draft.Revision, draft.Status = created.ID, created.Revision, "draft"
	}
	if *name != "" {
		draft.Name = *name
	}
	if *description != "" {
		draft.Description = *description
	}
	if len(features) > 0 {
		draft.Features = []string(features)
	}
	if *usageTerms != "" {
		if draft.UsageTerms == nil && draft.CommercialModel != "usage" && draft.CommercialModel != "subscription" {
			return errors.New("--usage-terms needs a plan with usage charges")
		}
		draft.UsageTerms = &planUsageTerms{Terms: strings.TrimSpace(*usageTerms)}
	}
	prices := []map[string]any{}
	if draft.CommercialModel == "subscription" {
		for _, price := range bundle.Prices {
			if price.PlanRevisionID == current.ID && price.PricePointID != nil {
				prices = append(prices, map[string]any{"legal_entity_id": price.LegalEntityID, "price_point_id": *price.PricePointID, "eligible_country_codes": price.EligibleCountryCodes})
			}
		}
	}
	body := map[string]any{
		"name": draft.Name, "description": draft.Description, "features": draft.Features,
		"billing_interval": draft.BillingInterval, "trial_days": draft.TrialDays,
		"commercial_model": draft.CommercialModel, "is_default": draft.IsDefault, "prices": prices,
	}
	if draft.UsageTerms != nil {
		body["usage_terms"] = draft.UsageTerms
	}
	if err := api.Do(ctx, http.MethodPut, base+url.PathEscape(draft.ID), body, nil); err != nil {
		return err
	}
	a.printf("Saved %s as draft revision %d (%s).\n", draft.Name, draft.Revision, draft.ID)
	if !*submit {
		a.printf("Send it for review with `tringify app plan update %s --submit%s`.\n", draft.ID, appArg(*appFlag, appID))
		return nil
	}
	if err := api.Do(ctx, http.MethodPost, base+url.PathEscape(draft.ID)+"/submit", map[string]any{}, nil); err != nil {
		return err
	}
	a.printf("Submitted. Once it is approved, run `tringify app release` and `tringify app publish` to show it in the App Store.\n")
	return nil
}

func (a *app) loadPlans(ctx context.Context, appID string) (*planBundle, error) {
	api, _, err := a.devAPI()
	if err != nil {
		return nil, err
	}
	var bundle planBundle
	if err := api.Do(ctx, http.MethodGet, "/apps/"+url.PathEscape(appID)+"/pricing/plans", nil, &bundle); err != nil {
		return nil, err
	}
	return &bundle, nil
}
