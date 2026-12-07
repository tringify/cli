// Command tringify is the Tringify command-line tool.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/tringify/cli/internal/mcp"
	"github.com/tringify/cli/internal/themebinaries"
	"github.com/tringify/cli/internal/trustedpublishing"
)

// version is set at build time.
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app := newApp(os.Stdout, os.Stderr)
	if err := app.run(ctx, os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "Error:", app.friendlyError(err))
		os.Exit(1)
	}
}

func friendly(err error) string {
	switch {
	case errors.Is(err, mcp.ErrUnauthorized):
		return "your sign-in has expired or was revoked. Run `tringify login` again."
	case errors.Is(err, mcp.ErrInsufficientScope):
		return err.Error()
	}
	return err.Error()
}

type app struct {
	stdin          io.Reader
	stdout, stderr io.Writer
	apiBase        string
	devAPIBase     string
	portalBase     string // the Developer Portal, where dangerous actions are confirmed
	resolver       *themebinaries.Resolver
	uploadHTTP     *http.Client // signed-URL uploads; nil means a 2-minute default
	command        string       // the command being run, such as "theme publish"
	oidc           bool         // --oidc: use trusted publishing
	want           trustedpublishing.Resource
	publisher      *trustedpublishing.Source // trusted publishing, once used
}

func newApp(stdout, stderr io.Writer) *app {
	a := &app{stdin: os.Stdin, stdout: stdout, stderr: stderr, apiBase: "https://api.tringify.com", devAPIBase: "https://api-dev.tringify.com", portalBase: "https://dev.tringify.com"}
	if v := os.Getenv("TRINGIFY_API_BASE"); v != "" {
		a.apiBase = strings.TrimRight(v, "/")
	}
	if v := os.Getenv("TRINGIFY_DEVELOPER_API_BASE"); v != "" {
		a.devAPIBase = strings.TrimRight(v, "/")
	}
	if v := os.Getenv("TRINGIFY_DEVELOPER_PORTAL_BASE"); v != "" {
		a.portalBase = strings.TrimRight(v, "/")
	}
	return a
}

func (a *app) printf(format string, args ...any) { fmt.Fprintf(a.stdout, format, args...) }
func (a *app) println(s string)                  { fmt.Fprintln(a.stdout, s) }

func (a *app) run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		fmt.Fprint(a.stdout, usage)
		return nil
	}
	args, oidc, err := takeOIDCFlag(args)
	if err != nil {
		return err
	}
	a.oidc = oidc
	a.command = commandName(args)
	if len(args) == 0 {
		return fmt.Errorf("--oidc (trusted publishing) works only with %s", publishingCommandList)
	}
	if a.oidc && !publishingCommands[a.command] {
		return fmt.Errorf("--oidc (trusted publishing) works only with %s, not with `tringify %s`", publishingCommandList, a.command)
	}
	switch args[0] {
	case "login":
		return a.login(ctx, args[1:])
	case "logout":
		return a.logout(ctx, args[1:])
	case "whoami":
		return a.whoami(ctx, args[1:])
	case "theme":
		return a.theme(ctx, args[1:])
	case "store":
		return a.store(ctx, args[1:])
	case "app":
		return a.appCommand(ctx, args[1:])
	case "oauth-app":
		return a.oauthAppCommand(ctx, args[1:])
	case "support":
		return a.support(ctx, args[1:])
	case "commands":
		return a.commands(args[1:])
	case "version", "--version", "-v":
		a.println("tringify " + version)
		return nil
	case "help", "--help", "-h":
		fmt.Fprint(a.stdout, usage)
		return nil
	}
	return fmt.Errorf("unknown command %q. Run `tringify help`", args[0])
}

func (a *app) theme(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(a.stdout, usage)
		return nil
	}
	switch args[0] {
	case "init":
		return a.themeInit(ctx, args[1:])
	case "build":
		return a.themeBuild(ctx, args[1:])
	case "check":
		return a.themeCheck(ctx, args[1:])
	case "preview":
		return a.themePreview(ctx, args[1:])
	case "context":
		return a.themeContext(ctx, args[1:])
	case "contract":
		return a.themeContract(ctx, args[1:])
	case "package":
		return a.themePackage(ctx, args[1:])
	case "push":
		return a.themePush(ctx, args[1:])
	case "dev":
		return a.themeDev(ctx, args[1:])
	case "pull":
		return a.themePull(ctx, args[1:])
	case "diff":
		return a.themeDiff(ctx, args[1:])
	case "listings":
		return a.themeListings(ctx, args[1:])
	case "publish":
		return a.themePublish(ctx, args[1:])
	case "create":
		return a.themeCreate(ctx, args[1:])
	case "update":
		return a.themeUpdate(ctx, args[1:])
	case "submit":
		return a.themeSubmit(ctx, args[1:])
	case "categories":
		return a.themeCategories(ctx, args[1:])
	case "docs":
		return a.themeDocs(ctx, args[1:])
	case "components":
		return a.themeComponents(ctx, args[1:])
	case "reference":
		return a.themeReference(ctx, args[1:])
	}
	return fmt.Errorf("unknown theme command %q", args[0])
}

func newFlags(name, summary string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.Usage = func() {
		if os.Getenv("TRINGIFY_DESCRIBE") == "json" {
			describeFlags(fs.Output(), name, summary, fs)
			return
		}
		fmt.Fprintf(fs.Output(), "Usage: tringify %s\n\n%s\n", name, summary)
		hasFlags := false
		fs.VisitAll(func(*flag.Flag) { hasFlags = true })
		if hasFlags {
			fmt.Fprintln(fs.Output(), "\nFlags:")
			fs.PrintDefaults()
		}
	}
	return fs
}

// parse accepts flags before or after positional arguments.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}
