package move

import (
	"bytes"
	"fmt"
	"go/build"
	"go/build/constraint"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// configuration is one way of building: a system and tags. A file no
// system and tags build, such as a generator tagged ignore, is loaded by
// itself.
type configuration struct {
	system, arch string
	tags         []string
	alone        string
}

// platforms are the systems ember, the game and light are built for, this
// machine's first: most files need no other.
func platforms() []configuration {
	const pc = "amd64"

	return []configuration{
		{system: runtime.GOOS, arch: runtime.GOARCH},
		{system: "darwin", arch: "arm64"},
		{system: "linux", arch: pc},
		{system: "windows", arch: pc},
		{system: "js", arch: "wasm"},
	}
}

// candidates are the module's Go files that may name what rules move: a
// file that imports the package has its path written in it, the package's
// own files are in its folder, and one that only calls a method names it.
func candidates(dir string, rules []Rule) ([]string, error) {
	sources, err := goFiles(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, path := range sources {
		text, unread := os.ReadFile(path)
		if unread != nil {
			return nil, unread
		}
		if mayName(path, text, rules) {
			files = append(files, path)
		}
	}

	return files, nil
}

// goFiles are the Go files of the module in dir.
func goFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return enter(dir, path, d.Name())
		}
		if filepath.Ext(path) == ".go" {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

// enter skips the folders go build skips, and the modules inside this one.
func enter(root, path, name string) error {
	if path == root {
		return nil
	}
	_, err := os.Stat(filepath.Join(path, "go.mod"))
	nested := err == nil
	hidden := strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
	if nested || hidden || name == "testdata" || name == "vendor" {
		return filepath.SkipDir
	}

	return nil
}

func mayName(path string, text []byte, rules []Rule) bool {
	folder := filepath.ToSlash(filepath.Dir(path))

	return slices.ContainsFunc(rules, func(r Rule) bool {
		if r.Merge != nil && strings.HasSuffix(folder, "/"+packageName(r.To)) {
			return true
		}
		if strings.HasSuffix(folder, "/"+packageName(r.From)) || bytes.Contains(text, []byte(r.From)) {
			return true
		}
		calls := slices.AppendSeq(slices.Clone(r.OnArgument), maps.Keys(r.OnBeside))
		for _, name := range calls {
			if _, method, _ := strings.Cut(name, "."); bytes.Contains(text, []byte("."+method+"(")) {
				return true
			}
		}
		for method := range r.methods() {
			if bytes.Contains(text, []byte(method)) {
				return true
			}
		}

		return false
	})
}

// configurations are ways of building that together build every one of
// files.
func configurations(files []string) ([]configuration, error) {
	var chosen []configuration
	for _, file := range files {
		if slices.ContainsFunc(chosen, func(c configuration) bool { return c.builds(file) }) {
			continue
		}
		c, err := configurationOf(file)
		if err != nil {
			return nil, err
		}
		chosen = append(chosen, c)
	}

	return chosen, nil
}

func configurationOf(file string) (configuration, error) {
	tags, err := tagsOf(file)
	if err != nil {
		return configuration{}, err
	}
	if slices.Contains(tags, "ignore") {
		return configuration{system: runtime.GOOS, arch: runtime.GOARCH, alone: file}, nil
	}
	for _, c := range platforms() {
		for set := range 1 << len(tags) {
			c.tags = subset(tags, set)
			if c.builds(file) {
				return c, nil
			}
		}
	}

	return configuration{}, fmt.Errorf("%s: no system and tags build it", file)
}

// subset is the tags whose bit is set in set.
func subset(tags []string, set int) []string {
	var chosen []string
	for i, tag := range tags {
		if set&(1<<i) != 0 {
			chosen = append(chosen, tag)
		}
	}

	return chosen
}

func (c configuration) builds(file string) bool {
	if c.alone != "" {
		return c.alone == file
	}
	context := build.Default
	context.GOOS = c.system
	context.GOARCH = c.arch
	context.CgoEnabled = true
	context.BuildTags = c.tags
	dir, name := filepath.Split(file)
	match, err := context.MatchFile(dir, name)

	return err == nil && match
}

// tagsOf are the tags of file's constraint a build is asked for by name:
// not a system, an architecture or what the toolchain sets.
func tagsOf(file string) ([]string, error) {
	text, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var tags []string
	for line := range strings.Lines(string(text)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package ") {
			break
		}
		if !constraint.IsGoBuild(line) {
			continue
		}
		expr, wrong := constraint.Parse(line)
		if wrong != nil {
			return nil, fmt.Errorf("%s: %w", file, wrong)
		}
		expr.Eval(func(tag string) bool {
			if !setByTheToolchain(tag) && !slices.Contains(tags, tag) {
				tags = append(tags, tag)
			}

			return true
		})
	}

	return tags, nil
}

func setByTheToolchain(tag string) bool {
	known := []string{
		"aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js", "linux", "netbsd",
		"openbsd", "plan9", "solaris", "wasip1", "windows", "unix",
		"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le", "mipsle", "ppc64",
		"ppc64le", "riscv64", "s390x", "wasm",
		"cgo", "gc", "gccgo", "race", "msan", "asan",
	}

	return slices.Contains(known, tag) || strings.HasPrefix(tag, "go1")
}
