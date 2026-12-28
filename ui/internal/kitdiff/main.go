// Command kitdiff computes the style of every part of the kit, with every option and in every
// container (the page kitstyles), at a base revision and in the working tree, and reports each
// property that changed. emberdiff compares pictures of parts that stand alone; this one
// finds what two parts do to each other.
//
//	go run ./ui/internal/kitdiff -base main
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

// stylesFolder is the program that writes the styles, in the module.
const stylesFolder = "ui/internal/pages/kitstyles"

func main() { os.Exit(compare()) }

// compare is the exit code: 1 when a property changed, or when nothing says that none did.
func compare() int {
	base := flag.String("base", "main", "the revision to compare the working tree with")
	flag.Parse()

	found, err := sinceBase(context.Background(), *base)
	if err != nil {
		log.Print(err)
		return 1
	}

	for _, line := range found.lines() {
		fmt.Fprintln(os.Stdout, line)
	}
	fmt.Fprintf(os.Stdout, "%d elements, %d changes\n", found.elements, len(found.changes))
	if found.elements == 0 || len(found.changes) > 0 {
		return 1
	}

	return 0
}

// sinceBase is what differs between the kit at base and that of the working tree. It leaves
// no worktree, whatever fails.
func sinceBase(ctx context.Context, base string) (report, error) {
	temp, err := os.MkdirTemp("", "kitdiff")
	if err != nil {
		return report{}, err
	}
	defer os.RemoveAll(temp)

	tree := filepath.Join(temp, "base")
	added := exec.CommandContext(ctx, "git", "worktree", "add", "--detach", tree, base)
	if said, addErr := added.CombinedOutput(); addErr != nil {
		return report{}, fmt.Errorf("the worktree of %s: %w\n%s", base, addErr, said)
	}
	defer func() { _ = exec.CommandContext(ctx, "git", "worktree", "remove", "--force", tree).Run() }()

	into := filepath.Join(tree, stylesFolder)
	if err = os.RemoveAll(into); err != nil {
		return report{}, err
	}
	if err = os.CopyFS(into, os.DirFS(stylesFolder)); err != nil {
		return report{}, err
	}
	was, err := built(ctx, tree, filepath.Join(temp, "was"))
	if err != nil {
		return report{}, err
	}
	is, err := built(ctx, ".", filepath.Join(temp, "is"))
	if err != nil {
		return report{}, err
	}

	return between(was, is)
}

// built is the program of the styles, built with the kit of the module at dir. A GOWORK of
// the caller's would have it take another.
func built(ctx context.Context, dir, bin string) (*exec.Cmd, error) {
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "./"+stylesFolder)
	build.Dir = dir
	build.Env = append(os.Environ(), "GOWORK=off")
	if said, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("building the styles of %s, whose kit may lack a function they call: %w\n%s", dir, err, said)
	}

	return exec.CommandContext(ctx, bin), nil
}

// between runs both programs and is what they write differently. One that fails is an error,
// however alike what they wrote is: both may have stopped at the same part.
func between(was, is *exec.Cmd) (report, error) {
	before, err := started(was)
	if err != nil {
		return report{}, err
	}
	after, err := started(is)
	if err != nil {
		return report{}, err
	}

	found, err := differences(before, after)

	return found, errors.Join(err, was.Wait(), is.Wait())
}

func started(program *exec.Cmd) (io.Reader, error) {
	program.Stderr = os.Stderr
	written, err := program.StdoutPipe()
	if err != nil {
		return nil, err
	}

	return written, program.Start()
}
