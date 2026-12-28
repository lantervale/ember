// Command package makes a program written with ember into one to give to
// others: on macOS, an app that holds the graphics library it loads, or
// with -web, on any system, a page for the browser. Run it in the program's
// folder:
//
//	go run github.com/lantervale/ember/tools/package
//	go run github.com/lantervale/ember/tools/package -web
//
// The first writes dist/<name>-darwin-<arch>/<name>.app, the second
// dist/<name>-web, a folder to put on a web server. A folder after the
// options names the program's main package, "." without one. The options say
// the rest:
//
//	-name     the program's name; without it, that of its folder
//	-into     the folder it is written in, dist without it
//	-web      make a page for the browser, not an app
//
// and, for an app alone:
//
//	-id       its identifier, such as com.example.notes
//	-version  its version, 0.0.0 without it
//	-arch     arm64 or amd64; without it, this Mac's
//
// The app is signed for this machine only: one downloaded elsewhere needs a
// Developer ID and Apple's notarization before it opens without a warning.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/wgpufetch"
	"github.com/lantervale/ember/internal/wgpulib"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, os.Stdout, runtime.GOOS, os.Args[1:]); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "package:", err)
		}
		stop()
		os.Exit(1) //nolint:gocritic // stop has run
	}
}

func run(ctx context.Context, out io.Writer, goos string, args []string) error {
	o, err := asked(args)
	if err != nil {
		return err
	}
	if o.web {
		return runWeb(ctx, out, o)
	}
	return runApp(ctx, out, goos, o)
}

func runWeb(ctx context.Context, out io.Writer, o order) error {
	p := page{
		program: o.program,
		name:    o.name,
	}

	_, _ = fmt.Fprintf(out, "building %s for the browser…\n", p.name)
	made, err := p.make(ctx, o.into)
	if err != nil {
		return err
	}

	port := freePort(ctx)
	_, err = fmt.Fprintf(out, `%s is ready: %s
Put the folder on a web server, over https. To try it here:
	python3 -m http.server -d %q %d
then open http://localhost:%d
`, p.name, made, made, port, port)
	return err
}

func runApp(ctx context.Context, out io.Writer, goos string, o order) error {
	a := app{
		program: o.program,
		name:    o.name,
		id:      o.id,
		version: o.version,
		arch:    o.arch,
	}
	if a.id == "" {
		a.id = "dev.ember." + identifier(a.name)
	}
	if err := a.check(); err != nil {
		return err
	}
	if goos != "darwin" {
		return fmt.Errorf(
			"it makes macOS apps on a Mac only, and pages for the browser anywhere, with -web; "+
				"on %s, give the program with %s beside it: %s fetches it",
			goos,
			wgpulib.Name(goos),
			wgpulib.Command,
		)
	}

	var err error
	a.library, err = library(ctx, out, a.arch)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "building %s…\n", a.name)
	made, err := a.make(ctx, o.into)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s is ready:\n\topen %q\n", a.name, made)
	return err
}

// order is what the arguments ask for.
type order struct {
	program string
	name    string
	into    string
	web     bool
	// id, version and arch are an app's alone.
	id      string
	version string
	arch    string
}

func asked(args []string) (order, error) {
	o := order{program: "."}
	flags := flag.NewFlagSet("package", flag.ContinueOnError)
	flags.StringVar(&o.name, "name", "", "the program's name; without it, that of its folder")
	flags.StringVar(&o.into, "into", "dist", "the folder it is written in")
	flags.BoolVar(&o.web, "web", false, "make a page for the browser, not an app")
	flags.StringVar(&o.id, "id", "", "the app's identifier, such as com.example.notes")
	flags.StringVar(&o.version, "version", "0.0.0", "the app's version")
	flags.StringVar(&o.arch, "arch", runtime.GOARCH, "the app's Mac, arm64 or amd64")
	if err := flags.Parse(args); err != nil {
		return order{}, err
	}

	switch flags.NArg() {
	case 0:
	case 1:
		o.program = flags.Arg(0)
	default:
		return order{}, fmt.Errorf("one program at a time, not %q; options go before it", flags.Args())
	}

	if o.name == "" {
		folder, err := filepath.Abs(o.program)
		if err != nil {
			return order{}, err
		}
		o.name = filepath.Base(folder)
	}
	if o.name == "." || strings.ContainsAny(o.name, `/\:`) {
		return order{}, fmt.Errorf("%q is no name for a program: give one with -name", o.name)
	}

	return o, appOnly(flags, o.web)
}

// appOnly is an error for an option of an app given for the browser.
func appOnly(flags *flag.FlagSet, web bool) error {
	var err error
	flags.Visit(func(given *flag.Flag) {
		if web && slices.Contains([]string{"id", "version", "arch"}, given.Name) {
			err = fmt.Errorf("-%s is for an app: leave it out with -web", given.Name)
		}
	})
	return err
}

// library is the graphics library for a Mac of arch, fetched into the user's caches the
// first time.
func library(ctx context.Context, out io.Writer, arch string) (string, error) {
	file, err := wgpulib.Path(systemOfApps, arch)
	if err != nil {
		return "", err
	}
	_, err = os.Stat(file)
	if err == nil {
		return file, nil
	}

	r := wgpufetch.Pinned()
	_, _ = fmt.Fprintf(out, "fetching wgpu-native %s…\n", r.Version)
	return file, r.Fetch(ctx, file, systemOfApps, arch)
}
