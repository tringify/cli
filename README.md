# Tringify CLI

The `tringify` command builds and ships Tringify themes and apps from your terminal. For themes: create one from Canvas, the default theme, preview it with sample content, add it to a development store, and publish versions to your theme listing. For apps: start a project from the app starter, keep the app's configuration in `tringify.app.json`, and release versions.

Full documentation: [dev-docs.tringify.com/cli](https://dev-docs.tringify.com/cli/).

## Install

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/tringify/cli/main/install.sh | sh
```

The script downloads the release for your platform, checks it against the published `SHA256SUMS`, and installs `tringify` in `~/.local/bin`. Set `TRINGIFY_CLI_VERSION` to install a specific release, or `TRINGIFY_CLI_BIN` to install into another directory.

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/tringify/cli/main/install.ps1 | iex
```

The script checks the download against `SHA256SUMS`, installs `tringify.exe` in `%LOCALAPPDATA%\Programs\tringify` and adds that folder to your `PATH`. Set `TRINGIFY_CLI_VERSION` to install a specific release, or `TRINGIFY_CLI_BIN` to install somewhere else.

Builds are available for macOS (Apple silicon and Intel), Linux (x86-64 and ARM64), and Windows (x86-64; Windows on Arm runs it too). To build from source: `go install github.com/tringify/cli/cmd/tringify@latest`.

The CLI is a single binary. For themes it needs nothing else installed (no Python, Node.js or other runtime), except git to publish a version. An app project from `tringify app init` is a TypeScript Cloudflare Worker, so building and running it needs Node.js and npm. The first time you check, package or preview a theme, or check or preview app blocks, it downloads the theme validator (`themecheck`) and preview renderer (`theme-preview-render`) from the [theme tools](https://github.com/tringify/theme-tools) release for your platform, verifies them against the release's `SHA256SUMS`, and keeps them in your user cache directory.

| System | Location |
| --- | --- |
| macOS | `~/Library/Caches/tringify/theme-tools` |
| Linux | `$XDG_CACHE_HOME/tringify/theme-tools` (usually `~/.cache/tringify/theme-tools`) |
| Windows | `%LocalAppData%\tringify\theme-tools` |

The CLI looks for a newer theme tools release at most every 15 minutes and keeps working offline with the one it has. To control this:

| Variable | Effect |
| --- | --- |
| `TRINGIFY_THEME_TOOLS_VERSION` | Use a specific theme tools release, for example `v0.1.0`. |
| `TRINGIFY_THEME_TOOLS_HOME` | Keep the theme tools in this directory instead of the cache. |
| `TRINGIFY_THEME_CHECK`, `TRINGIFY_THEME_PREVIEW` | Use a `themecheck` or `theme-preview-render` you already have. The `--checker` and `--renderer` options do the same for one command. |

## Quick start

```sh
tringify login                       # choose your developer organization
tringify theme init my-theme         # create a theme from Canvas, the default theme
cd my-theme
tringify theme preview               # live preview with sample content
tringify theme check                 # validate
```

Work against a real store with your own products:

```sh
tringify store create --name "Theme Lab" --country GB --currency GBP
tringify theme dev --store STORE_ID  # syncs every saved change into an unpublished theme
```

When the theme is ready, commit it and publish a version to your listing:

```sh
git init && git add . && git commit -m "First version"
tringify theme listings
tringify theme diff --listing LISTING_ID       # what changes compared with the published version
tringify theme publish --listing LISTING_ID --version 1.0.0 --notes "First release"
```

Create the listing first, with `tringify theme create` (a free listing) or in the [Developer Portal](https://dev.tringify.com) under **Themes**, and describe it with `tringify theme update`. Publishing a version does not list the theme in the Theme Store: once the listing and a published version are ready, send them for review with `tringify theme submit`. An approved listing appears in the Theme Store. To publish each version from GitHub Actions when you push a tag, with no stored secret, see [Publish from GitHub Actions](#publish-from-github-actions); `theme init` already added the workflow.

```sh
tringify theme create --name "Aurora" --slug aurora --support-url https://example.com/help
tringify theme categories
tringify theme update --listing LISTING_ID --tagline "Bold, image-led layouts" --category CATEGORY \
  --screenshot home.png --screenshot product.png
tringify theme publish --listing LISTING_ID --version 1.0.0 --notes "First release"
tringify theme submit --listing LISTING_ID
```

### Apps

```sh
tringify app create --name "My app" --type standard --distribution private
                                        # prints the app ID, client ID and client secret (shown once)
tringify app init --app APP_ID          # project from the app starter, with tringify.app.json
# edit tringify.app.json: scopes, webhook URL, admin URL, events
tringify app block preview              # the example block, blocks/instalments.vasc, in Canvas, the default theme
tringify app config check               # the platform's checks, without pushing
tringify app config push                # runs the check, shows what changes, then replaces the draft
tringify app webhook test               # sends a signed app.test webhook
tringify app install-link --store my-store.mytringify.com
```

`app config check` has the Developer API check the whole file exactly as a push would, and saves nothing. Each problem names the field it concerns, for example the click IDs and cookies an advertising app declares under `server_events.attribution`:

```text
Error: server_events.attribution.click_id_parameters: Event delivery: utm_click starts with utm_, which the platform reserves. (APP_SERVER_EVENTS_INVALID)
```

Stores see those names on the install screen under "Ad click IDs and cookies" and in the app's privacy section. The [app configuration file reference](https://dev-docs.tringify.com/apps/apps/configuration) lists the rules.

A marketplace app then releases versions; a private app releases each version to every store that installed it. Stores move to a new version by themselves; one that asks for more access waits until the store approves it.

```sh
tringify app release --bump minor --notes "First release"   # marketplace
tringify app release --version 1.1.0 --notes "New settings"  # marketplace, naming the version
tringify app publish 1.0.0                                   # once approved
tringify app release --notes "New settings page"             # private
```

To release from GitHub Actions when you push a tag, see [Publish from GitHub Actions](#publish-from-github-actions).

Every app needs a webhook URL: `app config push` and `app release` refuse it otherwise (`APP_WEBHOOK_URL_REQUIRED`). Every app receives the mandatory lifecycle and privacy events at that URL, even while webhooks are switched off: `app.store_redact` (48 hours after a store uninstalls the app, unless it reinstalls first, and at once when the store is deleted) and, for apps that can read customer data, `app.customer_data_request` and `app.customer_redact`. They cannot be unsubscribed; the [app starter](https://github.com/tringify/app-starter) handles all three.

`tringify.app.json` is where you change an app's settings; the Developer Portal shows the saved draft. It holds everything a release carries except the listing (name, descriptions, icon, screenshots, support email), which you change with `tringify app listing update` or in the Developer Portal; `tringify app listing show` shows it and what it still needs before a marketplace submit. Pushing replaces the whole draft: a field you delete from the file is cleared. Stores only see a change once you release a version and publish it.

### Privacy policy, terms, docs and API reference

Tringify hosts every app's privacy policy, terms of service and documentation at `https://apps-support.tringify.com/<app-handle>/privacy`, `/terms` and `/docs`. If your app offers an API, its reference is hosted there too, at `/api`, and only there. These documents are English only. App support is by email: the support email on your listing. You write them in markdown; each change is reviewed and published as a numbered, dated version, and stores that installed the app are notified of a new privacy policy or terms version. The top of the privacy policy, what the app can access, is written by the platform from the app's current release. A marketplace app needs a published privacy policy and terms before its listing can be submitted.

```sh
tringify app privacy push --submit      # privacy.md
tringify app terms push --submit        # terms.md
tringify app docs push --submit         # docs/*.md, one page each
tringify app api push --submit          # api/*.md, one page each
tringify app privacy status             # draft, review, published version and its URL
```

Each docs or API reference page starts with front matter; the file name without `.md` is the page's address, and the first page is the home page:

```markdown
---
title: Getting started
order: 1
---
Install the app from the App Store, then ...
```

The limits (length, number of pages, page addresses) come from the Developer API; the CLI checks them before sending and names the file that breaks one. Images must be on the Tringify CDN; others are shown as links.

### App blocks

App blocks are Vascula blocks merchants place in their theme. Each block's entry in `storefront_blocks` gives its `key`, `name`, `description`, `mode`, `pages` and, for hosted surfaces, `surface_key`; its source lives in its own file, named by `source_file`:

```json
"storefront_blocks": [
  {
    "key": "instalments",
    "name": "Instalments",
    "description": "Shows the product price split into equal interest-free payments.",
    "mode": "template",
    "pages": ["product"],
    "source_file": "blocks/instalments.vasc"
  }
]
```

A `template` block is markup only: the storefront renders it into the page and caches it with the page, so it may read only `shop`, `routes`, `product` and `collection`. A `hosted_surface` block also opens one of the app's hosted surfaces after its markup and may read `cart` too. A block that reads `product` or `collection` data lists that page alone in `pages`. Block markup uses reading elements, links and images, styled with the platform's `tf-ab-*` classes, which take the theme's font and colours; scripts, styles, event handlers, forms, ids and data attributes are refused. `tringify theme contract` lists the exact elements, attributes and classes.

```sh
tringify app block check                # FILE:LINE: problems, as the platform would refuse them
tringify app block context --page product   # the data each block receives on a product page
tringify app block preview              # the blocks in Canvas, the default theme, rebuilt as you edit
tringify app block preview --theme ../my-theme --page collection
```

`app config push` and `app release` run the check first and stop if it finds a problem.

### Block strings

A `hosted_surface` block's frame shows shoppers your words: buttons, labels, hints. Keep them in language files beside the block, one per language, in `blocks/<key>/locales/<lang>.json`: a flat object of dotted keys and plain-text values, with `{placeholders}` your code fills in.

```json
{
  "upload.button": "Upload a photo",
  "sheet.count": "{count} stickers per sheet"
}
```

`en.json` is the source and is required once a block has strings. Ship any other languages you like (`fr.json`, `pt-BR.json`); Tringify machine translates the store languages you leave out, and merchants can change any string in Translations. Your frame receives the block's strings in the shopper's language as `init.strings`, with `init.dir` (`ltr` or `rtl`); `surface.t("upload.button", "Upload a photo")` reads one, falling back to the text you give. Every key starts in English, other languages keep the English placeholders, and HTML is refused; `app config push` and `app release` carry the files, and `app config pull` writes them back out.

### Popup settings

A popup embed (`kind` `surface`) can give merchants settings and content blocks, edited under App embeds in the theme editor and saved with the theme. Its schema lives in its own file, named by `source_file`, and has no markup: your surface receives the merchant's values as `init.embed_settings`.

```json
"storefront_embeds": [
  {
    "key": "welcome-popup",
    "name": "Welcome popup",
    "kind": "surface",
    "surface": "global_overlay",
    "surface_key": "welcome",
    "consent_category": "essential",
    "campaigns_owner": "merchant",
    "source_file": "embeds/welcome-popup.vasc"
  }
]
```

```
{% schema %}
{
  "name": "Welcome popup",
  "kind": "embed",
  "settings": [
    {"id": "heading", "type": "text", "default": "10% off your first order", "editor": {"label": "Heading"}}
  ],
  "blocks": {"max": 5, "types": [
    {"type": "perk", "editor": {"label": "Perk"}, "settings": [{"id": "text", "type": "text", "editor": {"label": "Text"}}]}
  ]}
}
{% endschema %}
```

Settings take the types `text`, `textarea`, `select`, `checkbox`, `color`, `number`, `range` and `url`, each with an `editor.label`. With `campaigns_owner` `merchant` the merchant sets when the popup opens in the theme editor, and your app's campaigns call is refused; without it your app sets them.

## Publish from GitHub Actions

Themes and apps can be published from a GitHub Actions workflow with **trusted publishing**, the way PyPI and npm do it: no token or secret is stored in the repository. You say once, in the Developer Portal, which GitHub workflow may publish a theme listing or app; each run then proves who it is with the OIDC ID token GitHub gives the job, and the CLI exchanges it for a publishing token that lasts 15 minutes, can only publish that one listing or app, and is kept in memory only (never in a keychain or file, never printed).

1. In the [Developer Portal](https://dev.tringify.com), open the theme listing or app, then **Trusted publishing**, and add a publisher: the repository owner and name, the workflow file (`release.yml`), and optionally an environment (`release`). Only tag pushes matching the publisher's ref pattern (default `refs/tags/v*`) can publish.
2. Add the workflow below to the repository (`tringify theme init` and `tringify app init` write one for you as `.github/workflows/release.yml`).
3. Release by pushing a tag. The tag's message becomes the release notes:

```sh
git tag -a v1.2.0 -m "Faster product pages"
git push origin v1.2.0
```

Theme repository, `.github/workflows/release.yml`:

```yaml
name: Release
on:
  push:
    tags: ["v*"]
permissions:
  contents: read
jobs:
  release:
    runs-on: ubuntu-latest
    environment: release
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@v4
        with: {fetch-depth: 0}
      - run: curl -fsSL https://raw.githubusercontent.com/tringify/cli/main/install.sh | sh && echo "$HOME/.local/bin" >> "$GITHUB_PATH"
      - run: tringify theme check --mode sealed
      - name: Release notes from the tag message
        run: |
          git fetch --force origin "refs/tags/$GITHUB_REF_NAME:refs/tags/$GITHUB_REF_NAME"
          git tag -l --format='%(contents)' "$GITHUB_REF_NAME" > "$RUNNER_TEMP/notes.md"
      - run: tringify theme publish --version "$GITHUB_REF_NAME" --notes-file "$RUNNER_TEMP/notes.md" --yes
      - if: hashFiles('docs/*.md') != ''
        run: tringify theme docs
```

App repository (marketplace app), `.github/workflows/release.yml`:

```yaml
name: Release
on:
  push:
    tags: ["v*"]
permissions:
  contents: read
jobs:
  release:
    runs-on: ubuntu-latest
    environment: release
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@v4
        with: {fetch-depth: 0}
      - run: curl -fsSL https://raw.githubusercontent.com/tringify/cli/main/install.sh | sh && echo "$HOME/.local/bin" >> "$GITHUB_PATH"
      - name: Release notes from the tag message
        run: |
          git fetch --force origin "refs/tags/$GITHUB_REF_NAME:refs/tags/$GITHUB_REF_NAME"
          git tag -l --format='%(contents)' "$GITHUB_REF_NAME" > "$RUNNER_TEMP/notes.md"
      - run: tringify app config push --yes
      - run: tringify app release --version "$GITHUB_REF_NAME" --notes-file "$RUNNER_TEMP/notes.md" --yes
      - if: hashFiles('docs/*.md') != ''
        run: tringify app docs push --submit
  # Fails while the version is in review: once Tringify approves it,
  # re-run this job from the workflow run's page (it gets a fresh ID token).
  publish:
    needs: release
    runs-on: ubuntu-latest
    environment: release
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@v4
      - run: curl -fsSL https://raw.githubusercontent.com/tringify/cli/main/install.sh | sh && echo "$HOME/.local/bin" >> "$GITHUB_PATH"
      - run: tringify app publish "$GITHUB_REF_NAME"
```

For a private app, drop `--version` and the `publish` job: `tringify app release --notes-file "$RUNNER_TEMP/notes.md" --yes` sends the draft to every store that has the app, and Tringify numbers private updates itself.

How it works and what to know:

- Trusted publishing is used when the job has `permissions: id-token: write` (GitHub then sets `ACTIONS_ID_TOKEN_REQUEST_URL` and `ACTIONS_ID_TOKEN_REQUEST_TOKEN`), or when you pass `--oidc`. Without that permission the CLI stops with: *GitHub Actions did not give this job an ID token. Add `permissions: id-token: write` to the job that runs tringify.* The ID token's audience is always `tringify`.
- Only the publishing commands work this way: `theme publish`, `theme docs` (and `theme docs status`), `theme update`, `app config check`, `app config push`, `app release`, `app publish`, `app docs push` and `app docs status`. Other commands that need the Developer API stop with an error; commands that need no sign-in, such as `theme check`, work as usual.
- The theme commands take the listing from the publishing token, so `--listing` is optional. The app commands use `app_id` from `tringify.app.json`, or `--app`. If one workflow is the trusted publisher of several listings or apps, pass `--listing` or `--app` to choose.
- Questions are never asked: pass `--yes` to `theme publish`, `app config push` and `app release`. Without a terminal, a command that would ask stops and names `--yes` instead of waiting.
- `--version` accepts a tag name such as `v1.2.0`. `app release --version X.Y.Z` releases exactly that version; it must be the next patch, minor or major version after the newest one (the first version is always 1.0.0).
- `--notes-file FILE` (or `-` for standard input) reads release notes from a file, such as the annotated tag's message written by `git tag -l --format='%(contents)'`. Write it outside the checkout (`$RUNNER_TEMP`): `theme publish` refuses a work tree with untracked files.
- The run must be started by pushing a tag, from the workflow file named on the publisher; the tringify steps must be in that file, not in a reusable workflow it calls. Pull requests and other events cannot publish. When no publisher matches, the error shows the repository, repository ID, workflow, ref and environment GitHub reported, so you can compare them with the publisher.
- A publishing token has no more access than the organization member who added the trusted publisher has now. If that member leaves or loses the permission, the publisher stops working until someone adds it again. Every change made with a publishing token is in the organization's activity log as "Trusted publisher github.com/OWNER/REPO (WORKFLOW)".
- `theme publish --install-store` is not available with trusted publishing.

## Commands

| Command | What it does |
| --- | --- |
| `login` | Signs in to a developer organization in your browser. |
| `login --store` | Signs in to a store. `theme push`, `theme dev` and `theme pull` do this for you when needed. |
| `logout` | Signs out of the developer organization and revokes the CLI's access. `--store ID` signs out of one store; `--all` signs out everywhere. |
| `whoami` | Shows the organization and stores you are signed in to and the access each login has. |
| `theme init [DIR] [--name NAME] [--from SOURCE]` | Creates a theme from [Canvas](https://github.com/tringify/canvas), Tringify's default theme, or from a local theme directory with `--from`, then builds and validates it. The new theme gets its own name (`--name`, default: from `DIR`), version 1.0.0, draft status, a new README and a release workflow (`.github/workflows/release.yml`, see [Publish from GitHub Actions](#publish-from-github-actions)); the source's README, changelog, CI workflows, scripts and git history are not copied. `DIR` must not exist; nothing is created if validation fails. |
| `theme preview [DIR] [--port 9292] [--preset NAME] [--host ADDRESS]` | Serves a local preview with sample content at `127.0.0.1:9292` and rebuilds when you edit sources. A failed edit shows the error and keeps the last good page. |
| `theme build [DIR]` | Compiles `src/sections/<name>/` into `sections/<name>.vasc` and updates the section list in `theme.json`. |
| `theme check [DIR] [--mode sealed\|development]` | Validates the compiled theme, as it is, with the same rules used on upload. Run `theme build` first after editing `src/`. Sealed mode, the default, also needs a non-empty template for every page, including the Gift Card page (`templates/gift_card.json`); `--mode development` leaves that out while you build one page at a time. |
| `theme package [DIR] [OUTPUT]` | Builds in a temporary copy, validates, and writes an upload-ready ZIP (default `dist/<theme>.zip`; `--output FILE` also works). A failed validation never replaces an existing package. |
| `theme context [DIR] --page PAGE [--state STATE] [--entity HANDLE] [--preset NAME]` | Prints the exact sample data (CTX) the preview gives a page, such as `home`, `product`, `collection` or `page`. `--state` picks a gate page's state, for example `--page coming_soon --state ok`. |
| `theme contract` | Prints the theme author contract as JSON: CTX roots and fields, editor setting types and hosted form actions. |
| `theme components [DIR] [--check]` | Copies the shared storefront components (the date picker and the account tabs) into the section sources that mark their place with `{%- comment -%}tf:shared NAME{%- endcomment -%}{%- comment -%}/tf:shared NAME{%- endcomment -%}`. Run `theme build` afterwards. `--check` changes nothing and fails when a section is out of date. |
| `theme reference [DIR]` | Writes the theme's reference pages (`docs/ref-*.md`: theme settings, styles, page templates, sections and blocks) from the built theme and the descriptions in `docs-src/descriptions.json`, ready for `theme docs`. Every other `.md` file in `docs/` is left alone. Fails when a section, block or style has no description. |
| `theme push --store ID [--storefront ID] [DIR]` | Packages the theme and adds it to the store as a new, unpublished theme. The live theme is not changed. |
| `theme dev --store ID [--storefront ID] [--theme ID] [--with-demo] [DIR]` | Adds the theme to the store as an unpublished theme, then builds, validates and syncs it every time you save. The theme it uses is remembered in `.tringify/dev.json`; add `.tringify/` to your `.gitignore`. With `--theme` it syncs into that unpublished theme instead, such as a duplicate made in Store Admin; the default theme is refused. The store's published theme is never changed. `--with-demo` also adds the products and collections from `demo/catalog.json` to a development store. Products and collections the store already has are skipped, and only the images of the ones it adds are uploaded. |
| `theme pull --store ID --theme ID [DIR]` | Downloads a store theme's published files into a new directory. Without `--theme` it lists the storefront's themes. |
| `theme pull --listing ID [--version X.Y.Z] [DIR]` | Downloads the exact package a version of your listing was published with (default: the newest published version) into a new directory. |
| `theme diff --listing ID [--version X.Y.Z] [DIR]` | Packages the theme and lists the files that are added (`+`), changed (`~`) or removed (`-`) compared with a published version of your listing (default: the newest). |
| `store list` | Lists your organization's development stores and their IDs. |
| `store create --name NAME --country CC --currency CUR` | Creates a development store and waits until it is ready. `--subdomain`, `--timezone` and `--billing-currency` are optional. |
| `theme listings` | Lists your organization's theme listings and their IDs. |
| `theme create --name NAME --slug SLUG [--support-url URL] [--terms-url URL]` | Creates a free theme listing in your organization and prints its ID. `--slug` is its URL name: lowercase letters, numbers and hyphens. |
| `theme categories` | Lists the Theme Store categories, for `theme update --category`. |
| `theme docs --listing ID [--draft] [--oidc] [DIR]` | Publishes the theme's documentation on `themes-support.tringify.com/<slug>/docs` from the `.md` files in DIR (default `./docs`), in the same format as `app docs push`: one file per page, the file name is the page address, front matter gives `title` and `order`. Saves the draft and submits it; Tringify reviews it before it goes live. `--draft` only saves the draft; `theme docs status --listing ID` shows what is published, submitted and drafted. With trusted publishing (`--oidc`) `--listing` is optional. |
| `theme update --listing ID [--oidc] [--name N] [--tagline T] [--description D \| --description-file FILE] [--category SLUG] [--support-url URL] [--terms-url URL] [--screenshot FILE]... [--hero FILE] [--style-hero STYLE=FILE]... [--style-cover STYLE=FILE]...` | Changes a listing's text, category, links, screenshots and style covers; only the parts you pass change. Screenshots and covers are 1280×720 PNG, JPEG or WebP. Passing `--screenshot` replaces all screenshots, in the order given; passing `--style-cover` replaces all covers, where `STYLE` is the style preset name. With trusted publishing (`--oidc`) `--listing` is optional. |
| `theme submit --listing ID` | Submits the listing for Theme Store review. |
| `theme publish --listing ID --version X.Y.Z [--notes TEXT \| --notes-file FILE] [--breaking] [--install-store ID] [--yes] [--oidc] [DIR]` | Packages the theme, shows what changes compared with the newest published version, and publishes it as a new version of the listing once you confirm. Pass `--yes` to skip the question (needed without a terminal and with trusted publishing). `--version` accepts a tag name such as `v1.2.0`. `--notes-file` reads the release notes from a file (`-` for standard input). With trusted publishing (`--oidc`) `--listing` is optional and `--install-store` is not available. |
| `app list` | Lists your organization's apps and their IDs. |
| `app create --name NAME [--handle HANDLE] --type standard\|sales_channel --distribution private\|marketplace [--subcategory ID] [--json]` | Creates an app and prints its app ID, handle, client ID and client secret. The handle is made from the name unless you choose it with `--handle`; it is checked before the app is created and cannot change later. The secret is shown only in this output; to issue a new one, run `app secret rotate`. A sales channel app needs a subcategory, which sets its channel type; its category follows from it. With `--json` the result is JSON, for scripts and piping into a secret store. |
| `app categories [--type standard\|sales_channel] [--json]` | Lists the subcategory IDs, by category, that `app create` and `app listing update` take. Needs no sign-in. |
| `app scopes [--json]` | Lists the Store API permissions an app can ask for, the values of `store_scopes` in `tringify.app.json`, by group. Needs no sign-in. |
| `app events [--event TYPE] [--json]` | Lists what `server_events` in `tringify.app.json` can declare: the event types with their payload fields, consent purposes, page context (`context_fields`), extra identifiers (`envelope_fields`, with the transports each reaches) and traffic surfaces. `--event` describes one events payload fields. |
| `app languages [--json]` | Lists the Store Admin languages an embedded app can support, the values of `supported_languages` in `tringify.app.json`; English is always supported. Needs no sign-in. |
| `app init --app ID [DIR]` | Creates a project from [app-starter](https://github.com/tringify/app-starter) in a new directory (default: the app's handle), writes the app's configuration to `tringify.app.json` and its block sources to `blocks/`, adds an example template block (`blocks/instalments.vasc`: the price split into payments, with the number of payments as a merchant setting), sets the app and client IDs, adds a release workflow (`.github/workflows/release.yml`, see [Publish from GitHub Actions](#publish-from-github-actions)), and creates `.dev.vars` for local development. Add the client secret from `app create` and the signing secret from `app webhook rotate-key` to it. |
| `app config pull [--app ID] [--file PATH] [--yes]` | Writes the app's draft configuration to `tringify.app.json`, each block's source to `blocks/<key>.vasc`, its strings to `blocks/<key>/locales/<lang>.json` and each popup's schema to `embeds/<key>.vasc`. If the files exist and differ, shows the differences and asks first. Lists `.vasc` files in `blocks/` that no block uses any more, and leaves them in place. |
| `app config check [--file PATH] [--oidc]` | Checks the app blocks, then has the Developer API check the file and the block sources it names exactly as a push would, without changing the draft. Prints each problem with the field it concerns, such as `server_events.attribution.cookies`. |
| `app config push [--file PATH] [--yes] [--oidc]` | Runs `app config check` and pushes nothing if it finds a problem, then shows the fields that differ from the draft and, once you confirm (`--yes` skips the question), replaces the draft with the file and the block sources it names. Unknown fields are refused. The saved values are written back to the files when the platform normalizes them, for example sorting scopes. |
| `app block check [--file PATH]` | Checks the app's blocks with the rules the platform applies when the configuration is pushed, and prints each problem as `FILE:LINE: message`. |
| `app block context [--page PAGE] [--theme DIR] [--entity HANDLE]` | Prints the sample data each block that lists the page receives: the page's data cut to the block's `ctx_needs`. Uses the built-in sample catalog, or a theme's demo content with `--theme`. |
| `app block preview [--theme DIR] [--page PAGE] [--after TYPE] [--port 9292]` | Serves a local preview of the theme (default: [Canvas](https://github.com/tringify/canvas), the default theme, downloaded as `theme init` does) with the app's blocks that list the page in its app block slot, after the theme block of type `--after` (default `price`). Blocks render as on a store: their mode's data only, the app markup policy, the page's app block budget and the `tf-ab-*` styles. Rebuilds when `tringify.app.json`, a block source or the theme changes. |
| `app install-link --store DOMAIN [--draft] [--expires CHOICE]` | Prints a link that installs the app once on one store, named by its domain (`--store` is required). The merchant opens it signed in to Tringify. A private app installs its current draft; a marketplace app installs its published version, or with `--draft` its draft (development and transfer stores of your organization only). The expiry choices and the default come from the Developer API, the same as in the Developer Portal; an unknown `--expires` lists the choices. |
| `app connect-link [--redirect-uri URI] [--state VALUE]` | Prints the link your own site sends merchants to, to connect a store. The merchant signs in, picks a store and approves, installing the app if the store doesn't have it, and comes back to the redirect URI (default: the app's first) with a one-time code and the state. Your site makes a new random state for each merchant; without `--state` the link gets a random one, for a test. |
| `app release [--bump patch\|minor\|major \| --version X.Y.Z] [--notes TEXT \| --notes-file FILE] [--yes] [--oidc]` | Releases the draft. A marketplace app submits it as a new version (`--bump`), or as exactly the version named in `--version` (a tag name such as `v1.2.0` works), which must be the next patch, minor or major version after the newest one: the listing needs an icon, at least one screenshot, a support email, and the app needs a published privacy policy and terms of service (`app listing show` lists what is missing); the submit also sends a signed `app.test` to the webhook URL and needs a 2xx answer; and a version identical to the published one is refused, since a version is only for configuration or listing changes (code changes go live when you deploy your own server). A private app releases it to every installed store that does not have it yet, after asking (`--yes` skips the question); the output says how many stores got it and whether any could not be updated. Refuses while `tringify.app.json` or a block source differs from the draft, or the draft's blocks fail `app block check`. |
| `app versions` | Lists the app's versions and their review status, or for a private app, the updates sent with their release notes and how many stores accepted each, have it waiting, or got a later version instead. |
| `app publish VERSION [--oidc]` | Publishes an approved version so stores can install it or update to it. `VERSION` may be a tag name such as `v1.2.0`. |
| `app unlist` | Takes a published app out of the App Store. Stores that have it keep it and get its updates; publishing a new version doesn't list it again. |
| `app relist` | Lists an unlisted app again, with its published version and without a new review. |
| `app listing show [--app ID]` | Shows the app's App Store listing and lists what it still needs before a marketplace submit, in the platform's words, with the command that fixes each (for example `app privacy push --submit`). |
| `app listing update [--app ID] [--name NAME] [--icon FILE] [--screenshot FILE]... [--tagline T] [--short-description D] [--description D \| --description-file FILE] [--support-email EMAIL] [--subcategory ID]` | Changes the listing; only the parts you pass change. `--name` renames the app. The icon is a 512×512 PNG, JPEG or WebP; passing `--screenshot` replaces all screenshots, in the order given. The change reaches the App Store with the next `app release` and `app publish`. |
| `app privacy push [--file privacy.md] [--submit]` | Saves the markdown file as the draft of the app's privacy policy on its Tringify support site. With `--submit` it is also submitted for review; once approved it is published as a new version and stores that installed the app are notified. |
| `app terms push [--file terms.md] [--submit]` | The same for the app's terms of service. |
| `app docs push [--dir docs] [--submit] [--oidc]` | Saves every `.md` file directly in the folder as one page of the app's documentation, ordered by the `order` in its front matter, then by file name. `app docs push` and `app docs status` also work with trusted publishing. |
| `app api push [--dir api] [--submit]` | The same for the app's API reference, served at `/api`. |
| `app privacy status`, `app terms status`, `app docs status`, `app api status` | Shows the public URL, the published version with its date, URL and whether the support site has it yet, the submission in review, the draft, and the last review decision with its note. |
| `app webhook test` | Sends a signed `app.test` webhook to the app's webhook URL and reports what your endpoint answered. |
| `app webhook rotate-key [--pipe-to COMMAND \| --json]` | Issues a new webhook signing secret and prints it once. For 72 hours, requests also carry a second signature made with the previous secret (`X-Tringify-Signature: t=…,v1=<new>,v1=<previous>`), so your app keeps verifying while you deploy the new one; the output says exactly when signatures made with the previous secret stop. Rotating again during those 72 hours stops signatures made with the oldest secret at once. `--pipe-to` stores it without printing it, as for `app secret rotate`; `--json` includes `previous_key_expires_at` (`null` when the app had no secret before). |
| `app webhook finish-rotation [--app ID] [--yes]` | Stops signing requests with the previous webhook signing secret now instead of when its 72 hours end. Run it once the new secret is deployed everywhere you verify signatures. Asks first; `--yes` skips the question. |
| `app secret rotate [--pipe-to COMMAND \| --json]` | Issues a new client secret and prints it once. For 72 hours the previous secret keeps working too, so your app keeps exchanging codes while you deploy the new one; the output says exactly when the previous secret stops working. Rotating again during those 72 hours stops the oldest secret at once. `--pipe-to` hands the new secret to your host's secret command on its standard input and never prints it, for example `--pipe-to "npx wrangler secret put TRINGIFY_CLIENT_SECRET"` or `--pipe-to "gcloud secrets versions add tringify-client-secret --data-file=-"`. Without it the secret is printed once; `--json` prints it as JSON with `previous_secret_expires_at` (`null` when the app had no secret before). |
| `app secret finish-rotation [--yes]` | Stops accepting the previous client secret now instead of when its 72 hours end. Run it once the new secret is deployed everywhere, or right away if the previous secret was exposed. |
| `app webhook send-again --store STORE_ID --from TIME` | Sends the app one store's data events again, from a time in the last 7 days (RFC 3339): every event the app takes from then on goes out again, in new deliveries, with its original `event_id`. |
| `app deliveries [--data] [--status STATUS] [--event-type TYPE] [--store STORE] [--delivery ID] [--event ID] [--cursor CURSOR] [--limit N]` | Lists webhook deliveries to the app, newest first (lifecycle, or with `--data` store data deliveries), with their status, store, attempts and your endpoint's last answer. A data delivery is one request carrying up to 100 events: it shows its first event type and how many more it carried; `--event` finds the delivery that carried that event. `--store` takes a store ID, domain or part of its name; `--event` (data deliveries only) an event ID; `--limit` is at most 100. Prints the `--cursor` for the next page; if some stores can't be reached, a note on stderr says their deliveries are missing. |
| `app retire [--app ID] [--json]` | Shows whether the app can be retired and why, then opens the app's Danger Zone in the Developer Portal, where you confirm with your email code or passkey. A retired app leaves the App Store and accepts no new installs or versions; stores that installed it keep using it until they uninstall. Retiring cannot be undone. Any app that was ever used is retired, not deleted. |
| `app delete [--app ID] [--json]` | Shows whether the app can be deleted and why, then opens the Danger Zone to confirm with your email code or passkey. Only an app that was never used by any store can be deleted; for any other app it lists the reasons and points to `app retire`. |
| `oauth-app list [--json]` | Lists your organization's OAuth apps, which add Sign in with Tringify to your own website or service: ID, name, status (`draft`, `active` or `disabled`) and client ID. |
| `oauth-app show --app ID [--json]` | Shows an OAuth app's status, client ID, redirect URIs, the issuer and discovery URL to sign in against, and whether a previous client secret still works. |
| `oauth-app create --name NAME [--redirect-uri URI]... [--pipe-to COMMAND \| --json]` | Creates an OAuth app as a draft and prints its client ID and client secret once. Each redirect URI must use HTTPS (`http://localhost` is allowed while you develop) and is matched exactly; repeat `--redirect-uri` or separate several with commas. `--pipe-to` stores the secret without printing it, as for `app secret rotate`; `--json` adds `issuer` and `discovery_url`. Add an icon in the Developer Portal. |
| `oauth-app rename --app ID --name NAME` | Changes the name people see when they sign in. |
| `oauth-app redirect-uris --app ID [--add URI]... [--remove URI]...` | Lists the redirect URIs, or adds and removes some (repeat a flag or separate several with commas). An active OAuth app keeps at least one. |
| `oauth-app activate --app ID`, `oauth-app disable --app ID` | Activating lets people sign in with it and needs at least one redirect URI. Disabling stops new sign-ins at once; people already signed in to your service stay signed in there until your own session ends. |
| `oauth-app secret rotate --app ID [--code CODE] [--pipe-to COMMAND \| --json]` | Issues a new client secret and prints it once; the previous secret keeps working for 72 hours. Asks for a code from your authenticator app, or press Enter to get one by email. |
| `oauth-app secret finish-rotation --app ID [--yes]` | Stops accepting the previous client secret now instead of when its 72 hours end. |
| `oauth-app delete --app ID [--code CODE] [--yes]` | Deletes an OAuth app permanently after you confirm and enter a verification code. Everyone's connection to it ends at once, so it leaves their Tringify account's Connected Apps; the deletion is recorded in your organization's Activity. |
| `support cases list [--status STATUS] [--app ID \| --theme ID] [--assignee me\|unassigned\|ID] [--store ID] [--search TEXT] [--json]` | Lists support cases from merchants who use your apps and themes, most recently updated first, with the counts that need a reply, wait for the merchant or are with Tringify. `--status` defaults to `needs_reply`; also `waiting_for_merchant`, `with_tringify`, `solved`, `closed`, `active` or `all`. |
| `support cases get CASE [--json]` | Shows a case (`C-20418` or its ID): the app or theme, store, what the merchant shared, every message and your team's internal notes. |
| `support cases reply CASE --message TEXT [--solve]` | Replies to the merchant, signed with your name and your organization's. `--message-file PATH` (or `-` for standard input) reads the text from a file; `--solve` marks the case solved with the reply. |
| `support cases note CASE --message TEXT` | Adds an internal note only your team and Tringify support see. |
| `support cases solve CASE`, `support cases reopen CASE` | Marks a case solved, or opens a case solved in the last 7 days again. |
| `support cases assign CASE --to ACCOUNT_ID\|me\|none` | Assigns the case to a member with Support access, to yourself, or to no one. |
| `support settings get [--json]` | Shows your organization's support settings: response target, support hours, auto-reply, and whether cases can start inside your app or from AI assistants. |
| `version` | Prints the CLI version. |

Commands that act on one app take `--app ID`, or read `app_id` from `tringify.app.json` (another file with `--file`, or `--config` for `app privacy`, `app terms`, `app docs` and `app api`). Run `tringify <command> --help` for every flag. The full reference, with guides for themes and apps, is at [dev-docs.tringify.com/cli](https://dev-docs.tringify.com/cli/).

`app retire` and `app delete` print the platform's answer: the app's state, a summary, each reason the action is not available, whether some stores could not be checked, and the last delete request. They exit with an error when the action you asked for is not available. The CLI cannot confirm either action itself: both need your email code or passkey, which only the Developer Portal asks for. Set `TRINGIFY_NO_BROWSER=1` to only print the Danger Zone link; `--json` prints the answer as JSON and opens nothing.

Theme downloads use a short-lived signed HTTPS link. The CLI downloads immediately, limits ZIP packages to 256 MiB, checks their size, and verifies the digest for listing versions. If a link expires, run the command again to request a fresh one. Downloads send no account credentials to the object store. The directory defaults to the ZIP filename without its extension; pass `DIR` to choose another new directory.

Edit sections in `src/sections/<name>/` as `body.html`, `style.css` and `schema.json`, with shared styles in `src/_shared.css`, or write `sections/*.vasc` files directly. Keep `src/.generated-sections.json` in version control: it records which section files the build generated, so removing a section's source also removes its compiled file safely, and a compiled file you edited by hand is never deleted.

`theme publish` only runs from a clean git work tree. The command prints the commit the version was built from. With `--install-store`, the new version is also installed, unpublished, into one of your organization's development stores.

## Signing in and access

`tringify login` opens the Tringify sign-in page in your browser. You choose the developer organization (or, with `--store`, the store) and approve the access the CLI asks for:

| Login | Access requested |
| --- | --- |
| Developer organization | View and edit your organization's themes and apps (including creating free theme listings and editing app and theme listings), release apps (submit, publish, private updates, install links), rotate app secrets, check whether an app can be retired or deleted, and list and create its development stores (`organization:themes:read`, `organization:themes:write`, `organization:apps:read`, `organization:apps:write`, `organization:apps:release`, `organization:apps:credentials`, `organization:apps:delete`, `organization:dev_stores:read`, `organization:dev_stores:write`), manage its OAuth apps (`organization:oauth_apps:read`, `organization:oauth_apps:write`), and read and answer support cases from merchants (`organization:support:read`, `organization:support:write`) |
| Store | View and edit the store's storefront themes (`store:online_store.storefronts:read`, `store:online_store.storefronts:write`). With `theme dev --with-demo`, also add products and files (`store:products:write`, `store:files:write`). |

The CLI never receives more access than your own role in that organization or store, and if your role changes, the CLI's access changes with it. Each app action needs the matching permission in your organization: editing needs Edit Apps, releasing needs Release Apps, rotating a secret needs Rotate App Credentials, `app retire` and `app delete` need Delete Apps, `oauth-app` commands need the OAuth Apps permission (View to list and show, Edit for everything else), and `support` commands need the Support permission (View to read cases, Edit to answer them). It cannot change your live theme, delete stores, retire or delete apps (you confirm those in the Developer Portal), create paid listings, change pricing, or read an app's existing client secret. If an `app`, `oauth-app` or `store` command is refused for missing access although your role allows it, run `tringify login` again to grant the CLI that access.

Sign-in uses OAuth with PKCE and a one-time listener on `127.0.0.1`, so your password never passes through the CLI. Access tokens last 15 minutes and are refreshed automatically; refresh tokens rotate on every use. Tokens are kept only in your system keychain: the macOS Keychain, Windows Credential Manager, or the Secret Service on Linux (GNOME Keyring, KWallet). Without one, sign-in stops and says so. Sign-in needs a browser and a keychain, so it is for your own computer. In CI, publish with [trusted publishing from GitHub Actions](#publish-from-github-actions) instead: no login, token or secret is stored. Which store or organization each login belongs to (never the tokens) is kept in `~/.config/tringify` or your system's equivalent; set `TRINGIFY_CONFIG_DIR` to use another directory. If the keychain does not answer (for example a locked Secret Service over SSH, where it cannot show its unlock prompt), the CLI says it is waiting and stops after two minutes.

You can see and disconnect the CLI's access at any time in your Tringify account under **Connected tools**, or run `tringify logout`.

Working over SSH? Set `TRINGIFY_NO_BROWSER=1` and open the printed sign-in URL on your own machine; the browser must be able to reach `127.0.0.1` on the machine running the CLI (for example through SSH port forwarding).

## Use with AI agents

The same theme operations are available to MCP clients on the Tringify developer and store MCP endpoints, with the same access model. See the [Tringify developer documentation](https://dev-docs.tringify.com).

## Contributing

Bug reports and pull requests are welcome. Run `go build ./... && go vet ./...` before sending a change.

## License

[MIT](LICENSE)
