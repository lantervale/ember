package shard

import (
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

// pages are the folders of the pages ui's Chrome tests draw: programs with no test of
// their own.
const pages = "ui/internal/pages/"

// chromeTag finds the chrome tag in a test file's build constraint.
var chromeTag = regexp.MustCompile(`(?m)^//go:build .*\bchrome\b`)

// plainPath is a package's folder that a shell takes as it stands.
var plainPath = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_/-]*$`)

// Changed is the packages, as "./ui/layout", that hold one of files and have Chrome tests,
// among those under roots. files are paths in module, as git names them; one that is no
// longer there counts for the folder it was in.
func Changed(module fs.FS, files, roots []string) []string {
	var packages []string
	for _, file := range files {
		if path.Ext(file) == ".md" {
			continue
		}

		folder := packageOf(module, file)
		if !under(folder, roots) || !plainPath.MatchString(folder) || !hasChromeTests(module, folder) {
			continue
		}
		packages = append(packages, "./"+folder)
	}
	slices.Sort(packages)

	return slices.Compact(packages)
}

// packageOf is the package file belongs to: the nearest folder above it with Go code, so a
// fixture is its test's. A page belongs to ui, which draws it.
func packageOf(module fs.FS, file string) string {
	if strings.HasPrefix(file, pages) && strings.Contains(strings.TrimPrefix(file, pages), "/") {
		return "ui"
	}

	folder := path.Dir(file)
	for folder != "." {
		inTestdata := slices.Contains(strings.Split(folder, "/"), "testdata")
		code, _ := fs.Glob(module, folder+"/*.go")
		if len(code) > 0 && !inTestdata {
			return folder
		}
		folder = path.Dir(folder)
	}

	return folder
}

func under(folder string, roots []string) bool {
	return slices.ContainsFunc(roots, func(root string) bool {
		return folder == root || strings.HasPrefix(folder, root+"/")
	})
}

func hasChromeTests(module fs.FS, folder string) bool {
	tests, _ := fs.Glob(module, folder+"/*_test.go")

	return slices.ContainsFunc(tests, func(name string) bool {
		source, err := fs.ReadFile(module, name)

		return err == nil && chromeTag.Match(source)
	})
}
