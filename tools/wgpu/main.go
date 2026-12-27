// Command wgpu fetches wgpu-native, the graphics library a windowed ember
// program loads as it starts, into the user's caches, where every program
// run with go run or go build finds it. Run it once, in the folder of a
// program that uses ember:
//
//	go run github.com/lantervale/ember/tools/wgpu
//
// The library is the one the program's version of ember is written for, so
// run it again when a new version of ember asks for it. A program given to
// others ships the library beside its executable instead.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"

	"github.com/lantervale/ember/internal/wgpufetch"
	"github.com/lantervale/ember/internal/wgpulib"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	file, err := wgpulib.Path(runtime.GOOS, runtime.GOARCH)
	if err == nil {
		err = fetch(ctx, os.Stdout, wgpufetch.Pinned(), file)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "wgpu:", err)
		stop()
		os.Exit(1) //nolint:gocritic // stop has run
	}
}

// fetch puts r's library at file and says so, or says that it is there already.
func fetch(ctx context.Context, out io.Writer, r wgpufetch.Release, file string) error {
	if _, err := os.Stat(file); err == nil {
		_, err = fmt.Fprintf(out, "wgpu-native %s is already there: %s\n", r.Version, file)
		return err
	}

	_, _ = fmt.Fprintf(out, "fetching wgpu-native %s…\n", r.Version)
	if err := r.Fetch(ctx, file, runtime.GOOS, runtime.GOARCH); err != nil {
		return err
	}

	_, err := fmt.Fprintf(out, "wgpu-native %s is ready: %s\n", r.Version, file)
	return err
}
