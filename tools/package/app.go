package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"github.com/lantervale/ember/internal/wgpu/include"
	"github.com/lantervale/ember/internal/wgpulib"
)

const (
	systemOfApps = "darwin"
	// oldestMacOS is the first macOS an app runs on: Go and wgpu-native need no later one.
	oldestMacOS = "11.0"
)

// app is a macOS app to make of a program.
type app struct {
	// program is its main package, as go build takes it.
	program string
	name    string
	id      string
	version string
	arch    string
	// library is the file of wgpu-native it holds.
	library string
}

var (
	identifiers = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)
	versions    = regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,2}$`)
	unnamed     = regexp.MustCompile(`[^a-z0-9]+`)
)

// identifier is name as a part of an app's identifier: letters, digits and dashes.
func identifier(name string) string {
	return strings.Trim(unnamed.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

// check says what macOS would refuse of a.
func (a app) check() error {
	switch {
	case a.name == "." || a.name == "" || strings.ContainsAny(a.name, `/\:`):
		return fmt.Errorf("%q is no name for an app: give one with -name", a.name)
	case !identifiers.MatchString(a.id):
		return fmt.Errorf("%q is no identifier: give one such as com.example.notes with -id", a.id)
	case !versions.MatchString(a.version):
		return fmt.Errorf("%q is no version: give one such as 1.2.0 with -version", a.version)
	case a.arch != "arm64" && a.arch != "amd64":
		return fmt.Errorf("there is no Mac of %q: -arch is arm64 or amd64", a.arch)
	}
	return nil
}

// make builds the program and writes the app under into, in place of the one before it. The
// app is made beside it first, so a program that does not build leaves the last one whole.
func (a app) make(ctx context.Context, into string) (string, error) {
	folder := filepath.Join(into, a.name+"-"+systemOfApps+"-"+a.arch)
	if err := os.MkdirAll(folder, 0o755); err != nil { //nolint:gosec // an app is read by everyone
		return "", err
	}
	// Remove takes an empty folder alone: one nothing was made in.
	defer func() { _ = os.Remove(folder) }() //nolint:gosec // the folder the user names

	draft, err := os.MkdirTemp(folder, "making-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(draft) }() //nolint:gosec // the folder made above

	bundle := filepath.Join(draft, a.name+".app")
	err = a.fill(ctx, bundle)
	if err != nil {
		return "", err
	}

	made := filepath.Join(folder, a.name+".app")
	err = os.RemoveAll(made) //nolint:gosec // the app made before, in the folder the user names
	if err != nil {
		return "", err
	}
	return made, os.Rename(bundle, made) //nolint:gosec // as above
}

// fill writes the app's parts in bundle, then signs them.
func (a app) fill(ctx context.Context, bundle string) error {
	contents := filepath.Join(bundle, "Contents")
	executable := filepath.Join(contents, "MacOS", a.name)
	library := filepath.Join(contents, "Frameworks", wgpulib.Name(systemOfApps))

	for _, step := range []func() error{
		func() error { return a.build(ctx, executable) },
		func() error { return copyFile(library, a.library) },
		func() error { return writeLicences(filepath.Join(contents, "Resources")) },
		func() error { return a.writeProperties(filepath.Join(contents, "Info.plist")) },
		func() error { return runsOnOldest(executable, library) },
		func() error { return sign(ctx, library) },
		func() error { return sign(ctx, bundle) },
	} {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func (a app) build(ctx context.Context, executable string) error {
	if err := isProgram(ctx, a.program); err != nil {
		return err
	}

	path, err := filepath.Abs(executable)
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
		a.program,
	)
	oldest := "-mmacosx-version-min=" + oldestMacOS
	build.Env = append(
		os.Environ(),
		"CGO_ENABLED=1",
		"GOOS="+systemOfApps,
		"GOARCH="+a.arch,
		"MACOSX_DEPLOYMENT_TARGET="+oldestMacOS,
		"CGO_CFLAGS="+withFlag("CGO_CFLAGS", oldest),
		"CGO_LDFLAGS="+withFlag("CGO_LDFLAGS", oldest),
	)

	return quietly(build)
}

// isProgram is an error for a folder that holds no package main, with what go list says of it.
func isProgram(ctx context.Context, folder string) error {
	list := exec.CommandContext(ctx, "go", "list", "-f", "{{.Name}}", folder)
	said, err := list.Output()
	if exit := new(exec.ExitError); errors.As(err, &exit) {
		return fmt.Errorf("%s: %s", folder, bytes.TrimSpace(exit.Stderr))
	}
	if err != nil {
		return err
	}

	if name := strings.TrimSpace(string(said)); name != "main" {
		return fmt.Errorf("%s holds the package %s, no program: give the folder of a package main", folder, name)
	}
	return nil
}

// withFlag is the C flags the environment gives in name, Go's own without it, and flag.
func withFlag(name, flag string) string {
	given := os.Getenv(name)
	if given == "" {
		given = "-O2 -g"
	}
	return given + " " + flag
}

func copyFile(to, from string) error {
	data, err := os.ReadFile(from) //nolint:gosec // the library, where wgpulib says it is
	if err != nil {
		return err
	}
	return writeFile(to, data)
}

func writeFile(to string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil { //nolint:gosec // an app is read by everyone
		return err
	}
	return os.WriteFile(to, data, 0o644) //nolint:gosec // an app is read by everyone
}

func writeLicences(folder string) error {
	files, err := fs.Glob(include.Licences, "webgpu/*")
	if err != nil {
		return err
	}
	for _, file := range files {
		err = writeLicence(folder, file)
		if err != nil {
			return err
		}
	}
	return nil
}

func writeLicence(folder, file string) error {
	text, err := include.Licences.ReadFile(file)
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(folder, path.Base(file)), text)
}

// properties is the Info.plist of an app, by which macOS knows it.
const properties = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key><string>{{.Name}}</string>
	<key>CFBundleIdentifier</key><string>{{.ID}}</string>
	<key>CFBundleName</key><string>{{.Name}}</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>{{.Version}}</string>
	<key>CFBundleVersion</key><string>{{.Version}}</string>
	<key>LSMinimumSystemVersion</key><string>{{.Oldest}}</string>
	<key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
`

func (a app) writeProperties(to string) error {
	var name bytes.Buffer
	if err := xml.EscapeText(&name, []byte(a.name)); err != nil {
		return err
	}

	file, err := template.New("Info.plist").Parse(properties)
	if err != nil {
		return err
	}
	var text bytes.Buffer
	err = file.Execute(&text, map[string]string{
		"Name":    name.String(),
		"ID":      a.id,
		"Version": a.version,
		"Oldest":  oldestMacOS,
	})
	if err != nil {
		return err
	}
	return writeFile(to, text.Bytes())
}

// sign signs what is at path for this machine, without which an Apple silicon Mac opens no
// program.
func sign(ctx context.Context, path string) error {
	return quietly(exec.CommandContext(ctx, "codesign", "--force", "--sign", "-", path)) //nolint:gosec // a file it made
}

// quietly runs c, whose words are told only if it fails.
func quietly(c *exec.Cmd) error {
	said, err := c.CombinedOutput()
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("there is no %s: xcode-select --install brings Apple's tools", c.Args[0])
	}
	if err != nil {
		return fmt.Errorf("%s: %w\n%s", c.Args[0], err, bytes.TrimSpace(said))
	}
	return nil
}
