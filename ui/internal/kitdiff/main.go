// Command kitdiff computes the style of every part of the kit, with every option and in every
// container (the page kitstyles), at a base revision and in the working tree, and reports each
// property that changed. emberdiff compares pictures of parts that stand alone; this one
// finds what two parts do to each other.
//
//	go run ./ui/internal/kitdiff -base main
package main

import (
	"context"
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

// compare is the exit code: 1 when a property changed.
func compare() int {
	ctx := context.Background()
	base := flag.String("base", "main", "the revision to compare the working tree with")
	flag.Parse()

	temp, err := os.MkdirTemp("", "kitdiff")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(temp)

	tree := filepath.Join(temp, "base")
	run(ctx, "git", "worktree", "add", "--detach", tree, *base)
	defer func() { _ = exec.CommandContext(ctx, "git", "worktree", "remove", "--force", tree).Run() }()

	was := styles(ctx, tree, filepath.Join(temp, "was"))
	is := styles(ctx, ".", filepath.Join(temp, "is"))
	found, err := differences(was, is)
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

// styles is what the program of this tree writes when built with the kit of the module at
// dir, which may have no such program, or an older one.
func styles(ctx context.Context, dir, bin string) io.Reader {
	into := filepath.Join(dir, stylesFolder)
	if dir != "." {
		if err := os.RemoveAll(into); err != nil {
			log.Fatal(err)
		}
		if err := os.CopyFS(into, os.DirFS(stylesFolder)); err != nil {
			log.Fatal(err)
		}
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "./"+stylesFolder)
	build.Dir = dir
	if said, err := build.CombinedOutput(); err != nil {
		log.Fatalf("building the styles of %s, which may lack a function they call: %v\n%s", dir, err, said)
	}

	program := exec.CommandContext(ctx, bin)
	program.Stderr = os.Stderr
	written, err := program.StdoutPipe()
	if err != nil {
		log.Fatal(err)
	}
	if err = program.Start(); err != nil {
		log.Fatal(err)
	}

	return written
}

func run(ctx context.Context, name string, args ...string) {
	if said, err := exec.CommandContext(ctx, name, args...).CombinedOutput(); err != nil {
		log.Fatalf("%s: %v\n%s", name, err, said)
	}
}
