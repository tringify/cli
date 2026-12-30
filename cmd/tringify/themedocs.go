package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
)

// theme docs: a theme listing's documentation on
// themes-support.tringify.com, in the same file format as `tringify app docs
// push`: one .md file per page, the file name is the page address, front
// matter gives the title and order.

type themeSite struct {
	ListingSlug  string        `json:"listing_slug"`
	PublicURL    string        `json:"public_url"`
	Limits       siteLimits    `json:"limits"`
	Draft        *siteRevision `json:"draft"`
	Submitted    *siteRevision `json:"submitted"`
	Published    *siteRevision `json:"published"`
	LastDecision *struct {
		Action string `json:"action"`
		Note   string `json:"note"`
	} `json:"last_decision"`
}

func (a *app) themeDocs(ctx context.Context, args []string) error {
	if len(args) > 0 && args[0] == "status" {
		return a.themeDocsStatus(ctx, args[1:])
	}
	if len(args) > 0 && args[0] == "push" {
		args = args[1:]
	}
	fs := newFlags("theme docs [push] --listing ID [--draft] [--oidc] [DIR] | theme docs status --listing ID [--oidc]", "Publish the theme's documentation on themes-support.tringify.com/<slug>/docs from the .md files in DIR (default ./docs), the same format as `tringify app docs push`: one file per page, the file name (without .md) is the page address, and each file starts with front matter (---, title: ..., order: N, ---). The pages are saved as the draft and submitted; Tringify reviews them before they go live. --draft only saves the draft. In a GitHub Actions job with `permissions: id-token: write` (or with --oidc) it uses trusted publishing, and --listing is optional.")
	listing := fs.String("listing", "", "theme listing ID (see `tringify theme listings`); optional with trusted publishing")
	draftOnly := fs.Bool("draft", false, "save the draft without submitting it")
	oidcFlag(fs)
	rest, err := parse(fs, args)
	if err != nil {
		return err
	}
	dir := "docs"
	if len(rest) > 0 {
		dir = rest[0]
	}
	listingID, err := a.themeListing(ctx, *listing)
	if err != nil {
		return err
	}
	base := "/org/themes/" + url.PathEscape(listingID) + "/docs"
	var site themeSite
	if err := a.mustDevAPIDo(ctx, http.MethodGet, base+"?view=summary", nil, &site); err != nil {
		return err
	}
	pages, err := readDocsPages(dir, site.Limits)
	if err != nil {
		return err
	}
	for _, p := range pages {
		a.warnImages(filepath.Join(dir, p.Slug+".md"), p.BodyMarkdown, site.Limits.ImageHosts)
	}
	locale := site.Limits.RequiredLocale
	if locale == "" {
		return errors.New("the Developer API did not provide the document language")
	}
	content := siteLocale{Pages: pages}
	digest := siteContentDigest(locale, content)
	if done, err := a.siteUpToDate(digest, site.Draft, site.Submitted, site.Published, !*draftOnly); done || err != nil {
		return err
	}
	if site.Draft == nil || site.Draft.ContentSHA256 != digest {
		body := map[string]any{"locales": map[string]siteLocale{locale: content}}
		site = themeSite{}
		if err := a.mustDevAPIDo(ctx, http.MethodPut, base+"/draft?view=summary", body, &site); err != nil {
			return err
		}
		if site.Draft == nil || site.Draft.ContentSHA256 != digest {
			return errors.New("the saved draft differs from the local document. Check the draft before submitting")
		}
		a.printf("Saved the draft with %d pages.\n", len(pages))
	}
	if *draftOnly {
		return nil
	}
	draftID := site.Draft.ID
	if err := a.mustDevAPIDo(ctx, http.MethodPost, base+"/submit?view=summary", map[string]any{"expected_sha256": digest}, &site); err != nil {
		return err
	}
	if site.Published != nil && site.Published.ID == draftID {
		a.printf("Published version %s: %s\n", versionLabel(site.Published), site.PublicURL)
		return nil
	}
	a.printf("Submitted for review. Once approved it is published at %s\n", site.PublicURL)
	return nil
}

func (a *app) themeDocsStatus(ctx context.Context, args []string) error {
	fs := newFlags("theme docs status --listing ID [--oidc]", "Show the theme documentation's published version, submission and draft. With trusted publishing (--oidc, or a GitHub Actions job with `permissions: id-token: write`) --listing is optional.")
	listing := fs.String("listing", "", "theme listing ID; optional with trusted publishing")
	oidcFlag(fs)
	if _, err := parse(fs, args); err != nil {
		return err
	}
	listingID, err := a.themeListing(ctx, *listing)
	if err != nil {
		return err
	}
	var site themeSite
	if err := a.mustDevAPIDo(ctx, http.MethodGet, "/org/themes/"+url.PathEscape(listingID)+"/docs", nil, &site); err != nil {
		return err
	}
	a.printf("Documentation of %s: %s\n", site.ListingSlug, site.PublicURL)
	show := func(label string, r *siteRevision) {
		if r == nil {
			return
		}
		line := fmt.Sprintf("  %-10s %s, %s", label, versionLabel(r), docsPageCount(r))
		if r.SiteStatus != "" {
			line += ", site " + r.SiteStatus
		}
		if r.SiteError != "" {
			line += ": " + r.SiteError
		}
		a.println(line)
	}
	show("Published", site.Published)
	show("Submitted", site.Submitted)
	show("Draft", site.Draft)
	if site.Published == nil && site.Submitted == nil && site.Draft == nil {
		a.println("  Nothing yet. Write the pages in ./docs and run `tringify theme docs --listing " + listingID + "`.")
	}
	if site.LastDecision != nil && site.LastDecision.Action == "reject" {
		a.println("  Changes requested: " + site.LastDecision.Note)
	}
	return nil
}
