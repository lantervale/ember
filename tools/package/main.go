// Command package makes a program written with ember into one to give to
// others: on macOS, an app that holds the graphics library it loads. Run it
// in the program's folder:
//
//	go run github.com/lantervale/ember/tools/package
//
// It writes dist/<name>-darwin-<arch>/<name>.app. A folder after it names the
// program's main package, "." without one. The options say the rest:
//
//	-name     the app's name; without it, that of the program's folder
//	-id       the app's identifier, such as com.example.notes
//	-version  the app's version, 0.0.0 without it
//	-arch     arm64 or amd64; without it, this Mac's
//	-into     the folder it is written in, dist without it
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
	a, into, err := asked(args)
	if err != nil {
		return err
	}
	if goos != "darwin" {
		return fmt.Errorf("it makes macOS apps only, on a Mac; on %s, give the program with %s beside it: %s fetches it",
			goos, wgpulib.Name(goos), wgpulib.Command)
	}

	a.library, err = library(ctx, out, a.arch)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "building %s…\n", a.name)
	made, err := a.make(ctx, into)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s is ready:\n\topen %q\n", a.name, made)
	return err
}

// asked is the app the arguments ask for, and the folder it goes in.
func asked(args []string) (app, string, error) {
	a := app{program: "."}
	flags := flag.NewFlagSet("package", flag.ContinueOnError)
	flags.StringVar(&a.name, "name", "", "the app's name; without it, that of the program's folder")
	flags.StringVar(&a.id, "id", "", "the app's identifier, such as com.example.notes")
	flags.StringVar(&a.version, "version", "0.0.0", "the app's version")
	flags.StringVar(&a.arch, "arch", runtime.GOARCH, "arm64 or amd64")
	into := flags.String("into", "dist", "the folder it is written in")
	if err := flags.Parse(args); err != nil {
		return app{}, "", err
	}

	switch flags.NArg() {
	case 0:
	case 1:
		a.program = flags.Arg(0)
	default:
		return app{}, "", fmt.Errorf("one program at a time, not %q; options go before it", flags.Args())
	}

	if a.name == "" {
		folder, err := filepath.Abs(a.program)
		if err != nil {
			return app{}, "", err
		}
		a.name = filepath.Base(folder)
	}
	if a.id == "" {
		a.id = "dev.ember." + identifier(a.name)
	}
	return a, *into, a.check()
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
