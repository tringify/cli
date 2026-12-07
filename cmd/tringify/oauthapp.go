package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/tringify/cli/internal/devapi"
)

// OAuth apps add Sign in with Tringify to a developer's own website or
// service. They are never installed in stores. These commands manage them as
// the Developer Portal does; the app icon stays in the portal.

// oauthIssuer is the OpenID Connect issuer every OAuth app signs in against.
const oauthIssuer = "https://accounts.tringify.com"

type oauthApp struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	ClientID     string   `json:"client_id"`
	RedirectURIs []string `json:"redirect_uris"`
	Status       string   `json:"status"`
	Rotation     *struct {
		InProgress              bool       `json:"in_progress"`
		PreviousSecretExpiresAt *time.Time `json:"previous_secret_expires_at"`
	} `json:"client_secret_rotation,omitempty"`
	CreatedAt string `json:"created_at"`
}

func (a *app) oauthAppCommand(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(a.stdout, usage)
		return nil
	}
	switch args[0] {
	case "list":
		return a.oauthAppList(ctx, args[1:])
	case "show":
		return a.oauthAppShow(ctx, args[1:])
	case "create":
		return a.oauthAppCreate(ctx, args[1:])
	case "rename":
		return a.oauthAppRename(ctx, args[1:])
	case "redirect-uris":
		return a.oauthAppRedirectURIs(ctx, args[1:])
	case "activate":
		return a.oauthAppSetStatus(ctx, args[1:], true)
	case "disable":
		return a.oauthAppSetStatus(ctx, args[1:], false)
	case "secret":
		if len(args) > 1 {
			switch args[1] {
			case "rotate":
				return a.oauthAppSecretRotate(ctx, args[2:])
			case "finish-rotation":
				return a.oauthAppSecretFinishRotation(ctx, args[2:])
			}
		}
		return errors.New("usage: tringify oauth-app secret rotate|finish-rotation")
	case "delete":
		return a.oauthAppDelete(ctx, args[1:])
	}
	return fmt.Errorf("unknown oauth-app command %q", args[0])
}

// oauthAppPath is the API path of one OAuth app.
func oauthAppPath(id string) string { return "/oauth-apps/" + url.PathEscape(id) }

func requireOAuthApp(id string) (string, error) {
	if id = strings.TrimSpace(id); id == "" {
		return "", errors.New("pass --app ID (see `tringify oauth-app list`)")
	}
	return id, nil
}

// redirectURIList splits each value at commas, as the Developer Portal's
// field does, and drops blanks.
func redirectURIList(values []string) []string {
	out := []string{}
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func (a *app) getOAuthApp(ctx context.Context, api *devapi.Client, id string) (*oauthApp, error) {
	var out oauthApp
	if err := api.Do(ctx, http.MethodGet, oauthAppPath(id), nil, &out); err != nil {
		return nil, appAccess(err)
	}
	return &out, nil
}

func (a *app) oauthAppList(ctx context.Context, args []string) error {
	fs := newFlags("oauth-app list [--json]", "List your organization's OAuth apps: ID, name, status and client ID.")
	asJSON := fs.Bool("json", false, "print the OAuth apps as JSON")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	api, session, err := a.devAPI()
	if err != nil {
		return err
	}
	all := []oauthApp{}
	for page := 1; ; page++ {
		var batch struct {
			Apps       []oauthApp `json:"apps"`
			TotalCount int        `json:"total_count"`
		}
		if err := api.Do(ctx, http.MethodGet, "/oauth-apps?per_page=50&page="+strconv.Itoa(page), nil, &batch); err != nil {
			return appAccess(err)
		}
		all = append(all, batch.Apps...)
		if len(batch.Apps) == 0 || len(all) >= batch.TotalCount {
			break
		}
	}
	if *asJSON {
		return json.NewEncoder(a.stdout).Encode(map[string]any{"oauth_apps": all})
	}
	if len(all) == 0 {
		a.printf("No OAuth apps in %s. Create one with `tringify oauth-app create`.\n", a.organizationName(ctx, session))
		return nil
	}
	for _, item := range all {
		a.printf("%s  %s  %s  %s\n", item.ID, item.Name, item.Status, item.ClientID)
	}
	return nil
}

func (a *app) oauthAppShow(ctx context.Context, args []string) error {
	fs := newFlags("oauth-app show --app ID [--json]", "Show an OAuth app: its status, client ID, redirect URIs, whether a secret rotation is in progress, and the issuer to sign in against.")
	appFlag := fs.String("app", "", "OAuth app ID")
	asJSON := fs.Bool("json", false, "print the OAuth app as JSON")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	id, err := requireOAuthApp(*appFlag)
	if err != nil {
		return err
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	item, err := a.getOAuthApp(ctx, api, id)
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(a.stdout).Encode(item)
	}
	a.printf("Name:           %s\n", item.Name)
	a.printf("Status:         %s\n", item.Status)
	a.printf("Client ID:      %s\n", item.ClientID)
	a.printf("Issuer:         %s\n", oauthIssuer)
	a.printf("Discovery:      %s/.well-known/openid-configuration\n", oauthIssuer)
	if len(item.RedirectURIs) == 0 {
		a.println("Redirect URIs:  none (add one with `tringify oauth-app redirect-uris --add URI`)")
	} else {
		a.println("Redirect URIs:")
		for _, u := range item.RedirectURIs {
			a.printf("  %s\n", u)
		}
	}
	if item.Rotation != nil && item.Rotation.InProgress && item.Rotation.PreviousSecretExpiresAt != nil {
		a.printf("The previous client secret keeps working until %s.\n", formatExpiry(*item.Rotation.PreviousSecretExpiresAt))
	}
	if item.Status == "draft" {
		a.println("Sign-in works once you activate it: tringify oauth-app activate --app " + item.ID)
	}
	return nil
}

func (a *app) oauthAppCreate(ctx context.Context, args []string) error {
	fs := newFlags("oauth-app create --name NAME [--redirect-uri URI]... [--pipe-to COMMAND | --json]", "Create an OAuth app for Sign in with Tringify on your own website or service. It starts as a draft; activate it once it has a redirect URI. Each redirect URI must use HTTPS (http://localhost is allowed while you develop) and is matched exactly; give --redirect-uri more than once or separate several with commas. The client secret is shown only in this command's output, or, with --pipe-to, handed to your secret store without being shown. Add an icon in the Developer Portal.")
	name := fs.String("name", "", "the name people see when they sign in")
	var uris stringList
	fs.Var(&uris, "redirect-uri", "where Tringify sends people back after they sign in; repeat it or separate several with commas")
	asJSON := fs.Bool("json", false, "print the result as JSON, for scripts and piping into a secret store")
	pipeTo := fs.String("pipe-to", "", "command that stores the client secret, given on its standard input; the secret is not printed")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	if strings.TrimSpace(*name) == "" {
		return errors.New("pass --name")
	}
	if *pipeTo != "" && *asJSON {
		return errors.New("use --pipe-to or --json, not both")
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	token, err := solveChallenge(ctx, api, "oauth_app_create")
	if err != nil {
		return err
	}
	body := map[string]any{"name": strings.TrimSpace(*name), "redirect_uris": redirectURIList(uris)}
	var created struct {
		App          oauthApp `json:"app"`
		ClientSecret string   `json:"client_secret"`
	}
	if err := api.DoWithHeaders(ctx, http.MethodPost, "/oauth-apps", body, map[string]string{"X-Challenge-Token": token}, &created); err != nil {
		return appAccess(err)
	}
	if created.ClientSecret == "" {
		return errors.New("the API did not return the client secret")
	}
	next := "tringify oauth-app activate --app " + created.App.ID
	if len(created.App.RedirectURIs) == 0 {
		next = "tringify oauth-app redirect-uris --app " + created.App.ID + " --add URI, then " + next
	}
	if *asJSON {
		return json.NewEncoder(a.stdout).Encode(map[string]any{
			"oauth_app_id": created.App.ID, "name": created.App.Name, "status": created.App.Status,
			"client_id": created.App.ClientID, "client_secret": created.ClientSecret,
			"redirect_uris": created.App.RedirectURIs, "issuer": oauthIssuer,
			"discovery_url": oauthIssuer + "/.well-known/openid-configuration",
		})
	}
	a.printf("Created %q (%s), a draft.\n\n", created.App.Name, created.App.ID)
	a.printf("Client ID:      %s\n", created.App.ClientID)
	if *pipeTo != "" {
		if err := a.storeSecret(ctx, "client secret", created.ClientSecret, *pipeTo, "The OAuth app was created; issue a secret you can store with `tringify oauth-app secret rotate --app "+created.App.ID+"`"); err != nil {
			return err
		}
	} else {
		a.printf("Client secret:  %s\n\n", created.ClientSecret)
		a.println("Store the secret now, on your server only; it is shown only once.")
	}
	a.printf("Issuer:         %s\n", oauthIssuer)
	a.printf("Discovery:      %s/.well-known/openid-configuration\n\n", oauthIssuer)
	a.println("Next: " + next)
	return nil
}

func (a *app) oauthAppRename(ctx context.Context, args []string) error {
	fs := newFlags("oauth-app rename --app ID --name NAME", "Change the name people see when they sign in.")
	appFlag := fs.String("app", "", "OAuth app ID")
	name := fs.String("name", "", "the new name")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	id, err := requireOAuthApp(*appFlag)
	if err != nil {
		return err
	}
	if strings.TrimSpace(*name) == "" {
		return errors.New("pass --name")
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	var updated oauthApp
	if err := api.Do(ctx, http.MethodPut, oauthAppPath(id), map[string]any{"name": strings.TrimSpace(*name)}, &updated); err != nil {
		return appAccess(err)
	}
	a.printf("Renamed the OAuth app to %q.\n", updated.Name)
	return nil
}

func (a *app) oauthAppRedirectURIs(ctx context.Context, args []string) error {
	fs := newFlags("oauth-app redirect-uris --app ID [--add URI]... [--remove URI]...", "List an OAuth app's redirect URIs, or add and remove some. Each must use HTTPS (http://localhost is allowed while you develop) and is matched exactly; repeat a flag or separate several with commas. An active OAuth app keeps at least one.")
	appFlag := fs.String("app", "", "OAuth app ID")
	var add, remove stringList
	fs.Var(&add, "add", "redirect URI to add; repeat it or separate several with commas")
	fs.Var(&remove, "remove", "redirect URI to remove; repeat it or separate several with commas")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	id, err := requireOAuthApp(*appFlag)
	if err != nil {
		return err
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	item, err := a.getOAuthApp(ctx, api, id)
	if err != nil {
		return err
	}
	toAdd, toRemove := redirectURIList(add), redirectURIList(remove)
	if len(toAdd) == 0 && len(toRemove) == 0 {
		if len(item.RedirectURIs) == 0 {
			a.println("No redirect URIs. Add one with --add URI.")
		}
		for _, u := range item.RedirectURIs {
			a.println(u)
		}
		return nil
	}
	drop := map[string]bool{}
	for _, u := range toRemove {
		drop[u] = true
	}
	next := []string{}
	have := map[string]bool{}
	for _, u := range item.RedirectURIs {
		if drop[u] {
			delete(drop, u)
			continue
		}
		have[u] = true
		next = append(next, u)
	}
	for u := range drop {
		return fmt.Errorf("%s is not one of the OAuth app's redirect URIs", u)
	}
	for _, u := range toAdd {
		if !have[u] {
			have[u] = true
			next = append(next, u)
		}
	}
	var updated oauthApp
	if err := api.Do(ctx, http.MethodPut, oauthAppPath(id), map[string]any{"redirect_uris": next}, &updated); err != nil {
		return appAccess(err)
	}
	a.printf("Saved. %q has %d redirect URI(s):\n", updated.Name, len(updated.RedirectURIs))
	for _, u := range updated.RedirectURIs {
		a.printf("  %s\n", u)
	}
	return nil
}

func (a *app) oauthAppSetStatus(ctx context.Context, args []string, enabled bool) error {
	verb, summary := "activate", "Activate an OAuth app so people can sign in with it. It needs at least one redirect URI."
	if !enabled {
		verb, summary = "disable", "Disable an OAuth app: new sign-ins stop at once. People already signed in to your service stay signed in there until your own session ends."
	}
	fs := newFlags("oauth-app "+verb+" --app ID", summary)
	appFlag := fs.String("app", "", "OAuth app ID")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	id, err := requireOAuthApp(*appFlag)
	if err != nil {
		return err
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	if err := api.Do(ctx, http.MethodPost, oauthAppPath(id)+"/toggle-status", map[string]bool{"enabled": enabled}, nil); err != nil {
		return appAccess(err)
	}
	if enabled {
		a.println("Activated. People can sign in with it now.")
	} else {
		a.println("Disabled. New sign-ins stop at once.")
	}
	return nil
}

func (a *app) oauthAppSecretRotate(ctx context.Context, args []string) error {
	fs := newFlags("oauth-app secret rotate --app ID [--pipe-to COMMAND | --json]", "Issue a new client secret for an OAuth app. For 72 hours the previous secret keeps working too, so you can deploy the new one; run `tringify oauth-app secret finish-rotation` to stop it sooner. Needs a verification code. The new secret is shown only in this command's output, or, with --pipe-to, handed to your secret store without being shown.")
	appFlag := fs.String("app", "", "OAuth app ID")
	asJSON := fs.Bool("json", false, "print the result as JSON, for scripts and piping into a secret store")
	pipeTo := fs.String("pipe-to", "", "command that stores the new secret, given on its standard input; the secret is not printed")
	code := fs.String("code", "", "verification code from your authenticator app (asked for when omitted)")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	if *pipeTo != "" && *asJSON {
		return errors.New("use --pipe-to or --json, not both")
	}
	id, err := requireOAuthApp(*appFlag)
	if err != nil {
		return err
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	otp, err := a.identityCode(ctx, api, "rotate_oauth_app_secret", "oauth_app", id, *code)
	if err != nil {
		return err
	}
	var rotated struct {
		ClientSecret            string     `json:"client_secret"`
		PreviousSecretExpiresAt *time.Time `json:"previous_secret_expires_at"`
	}
	if err := api.Do(ctx, http.MethodPost, oauthAppPath(id)+"/regenerate-secret", map[string]string{"otp_code": otp}, &rotated); err != nil {
		return appAccess(err)
	}
	if rotated.ClientSecret == "" {
		return errors.New("the API did not return the new client secret")
	}
	overlap := func() {
		if rotated.PreviousSecretExpiresAt != nil {
			a.printf("Until %s, the previous client secret keeps working too. Once the new secret is deployed, run `tringify oauth-app secret finish-rotation --app %s` to stop it sooner.\n", formatExpiry(*rotated.PreviousSecretExpiresAt), id)
		}
	}
	switch {
	case *pipeTo != "":
		if err := a.storeSecret(ctx, "client secret", rotated.ClientSecret, *pipeTo, "The new one was not shown; run this command again to issue another"); err != nil {
			return err
		}
		overlap()
		return nil
	case *asJSON:
		return json.NewEncoder(a.stdout).Encode(map[string]any{"oauth_app_id": id, "client_secret": rotated.ClientSecret, "previous_secret_expires_at": rotated.PreviousSecretExpiresAt})
	}
	a.printf("Client secret:  %s\n\n", rotated.ClientSecret)
	a.println("Store it now, on your server only; it is shown only once.")
	overlap()
	return nil
}

func (a *app) oauthAppSecretFinishRotation(ctx context.Context, args []string) error {
	fs := newFlags("oauth-app secret finish-rotation --app ID [--yes]", "Stop accepting an OAuth app's previous client secret now instead of when its 72 hours end. Run this once the new secret is deployed, or right away if the previous secret was exposed.")
	appFlag := fs.String("app", "", "OAuth app ID")
	yes := fs.Bool("yes", false, "revoke without asking")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	id, err := requireOAuthApp(*appFlag)
	if err != nil {
		return err
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	item, err := a.getOAuthApp(ctx, api, id)
	if err != nil {
		return err
	}
	if item.Rotation == nil || !item.Rotation.InProgress {
		a.println("No client secret rotation is in progress; only the current secret works.")
		return nil
	}
	if !*yes {
		question := "Stop accepting the previous client secret now?"
		if item.Rotation.PreviousSecretExpiresAt != nil {
			question = fmt.Sprintf("The previous client secret keeps working until %s. Stop accepting it now?", formatExpiry(*item.Rotation.PreviousSecretExpiresAt))
		}
		ok, err := confirmWith(a.stdin, a.stdout, question, "Pass --yes to revoke without confirming")
		if err != nil || !ok {
			if err == nil {
				a.println("Previous secret not revoked.")
			}
			return err
		}
	}
	if err := api.Do(ctx, http.MethodPost, oauthAppPath(id)+"/finish-secret-rotation", nil, nil); err != nil {
		return appAccess(err)
	}
	a.println("Revoked the previous client secret. Only the current secret works now.")
	return nil
}

func (a *app) oauthAppDelete(ctx context.Context, args []string) error {
	fs := newFlags("oauth-app delete --app ID [--code CODE] [--yes]", "Delete an OAuth app permanently. Everyone's connection to it ends at once, so it leaves their Tringify account's Connected Apps; the deletion is recorded in your organization's Activity. Needs a verification code.")
	appFlag := fs.String("app", "", "OAuth app ID")
	code := fs.String("code", "", "verification code from your authenticator app (asked for when omitted)")
	yes := fs.Bool("yes", false, "delete without asking")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	id, err := requireOAuthApp(*appFlag)
	if err != nil {
		return err
	}
	api, _, err := a.devAPI()
	if err != nil {
		return err
	}
	item, err := a.getOAuthApp(ctx, api, id)
	if err != nil {
		return err
	}
	if !*yes {
		ok, err := confirmWith(a.stdin, a.stdout, fmt.Sprintf("Delete %q permanently? Everyone signed in with it loses the connection, and it cannot be undone.", item.Name), "Pass --yes to delete without confirming")
		if err != nil || !ok {
			if err == nil {
				a.println("Not deleted.")
			}
			return err
		}
	}
	otp, err := a.identityCode(ctx, api, "delete_oauth_app", "oauth_app", id, *code)
	if err != nil {
		return err
	}
	if err := api.Do(ctx, http.MethodDelete, oauthAppPath(id), map[string]string{"otp": otp}, nil); err != nil {
		return appAccess(err)
	}
	a.printf("Deleted %q. It no longer appears in anyone's Connected Apps.\n", item.Name)
	return nil
}
