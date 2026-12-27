package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// pageFolder is the package whose folder holds the page a program shows in.
const pageFolder = "github.com/lantervale/ember/platform/web"

// page is a folder to put on a web server, made of a program.
type page struct {
	// program is its main package, as go build takes it.
	program string
	name    string
}

// make builds the program for the browser and writes its page under into, in place of the
// one before it.
func (p page) make(ctx context.Context, into string) (string, error) {
	made := filepath.Join(into, p.name+"-web")

	return made, replace(made, func(draft string) error { return p.fill(ctx, draft) })
}

// fill writes the page's parts in folder. Its files are those of the ember the program is
// built with, and wasm_exec.js that of its Go: one of another version may not run it.
func (p page) fill(ctx context.Context, folder string) error {
	if err := p.build(ctx, filepath.Join(folder, "main.wasm")); err != nil {
		return err
	}

	ember, err := said(ctx, "list", "-find", "-f", "{{.Dir}}", pageFolder)
	if err != nil {
		return fmt.Errorf("the page of ember: %w", err)
	}
	goroot, err := said(ctx, "env", "GOROOT")
	if err != nil {
		return err
	}

	for _, file := range []string{
		filepath.Join(ember, "fs.js"),
		filepath.Join(goroot, "lib", "wasm", "wasm_exec.js"),
	} {
		err = copyFile(filepath.Join(folder, filepath.Base(file)), file)
		if err != nil {
			return err
		}
	}

	return p.writePage(filepath.Join(folder, "index.html"), filepath.Join(ember, "index.html"))
}

func (p page) build(ctx context.Context, wasm string) error {
	if err := isProgram(ctx, p.program); err != nil {
		return err
	}

	path, err := filepath.Abs(wasm)
	if err != nil {
		return err
	}
	build := exec.CommandContext( //nolint:gosec // the program its author asks to build
		ctx,
		"go",
		"build",
		"-trimpath",
		"-ldflags=-s -w",
		"-o", path,
		p.program,
	)
	build.Env = append(
		os.Environ(),
		"CGO_ENABLED=0",
		"GOOS=js",
		"GOARCH=wasm",
	)

	return quietly(build)
}

// writePage writes ember's page at to, the program's name for its title.
func (p page) writePage(to, from string) error {
	text, err := os.ReadFile(from) //nolint:gosec // ember's page, where go list says it is
	if err != nil {
		return err
	}

	title := []byte("<title>" + html.EscapeString(p.name) + "</title>")
	named := bytes.Replace(text, []byte("<title>ember</title>"), title, 1)

	return writeFile(to, named)
}

// said is the one line the go command answers.
func said(ctx context.Context, args ...string) (string, error) {
	line, err := exec.CommandContext(ctx, "go", args...).Output() //nolint:gosec // the arguments are the tool's own
	if exit := new(exec.ExitError); errors.As(err, &exit) {
		return "", fmt.Errorf("go %s: %s", args[0], bytes.TrimSpace(exit.Stderr))
	}

	return strings.TrimSpace(string(line)), err
}
