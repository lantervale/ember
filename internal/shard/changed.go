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

const (
	// engine is the folder of what ui is built on: the cascade, the values, the drawing.
	engine = "internal/"
	layout = "ui/layout"
)

// chromeTag finds the chrome tag in a test file's build constraint.
var chromeTag = regexp.MustCompile(`(?m)^//go:build .*\bchrome\b`)

// plainPath is a package's folder that a shell takes as it stands.
var plainPath = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_/-]*$`)

// Changed is the packages, as "./ui/layout", whose Chrome tests check one of files, among
// those under roots. files are paths in module, as git names them; one that is no longer
// there counts for the folder it was in.
func Changed(module fs.FS, files, roots []string) []string {
	var packages []string
	for _, file := range files {
		if path.Ext(file) == ".md" {
			continue
		}

		for _, folder := range checkedBy(module, file) {
			if under(folder, roots) && plainPath.MatchString(folder) {
				packages = append(packages, "./"+folder)
			}
		}
	}
	slices.Sort(packages)

	return slices.Compact(packages)
}

// checkedBy is the packages whose Chrome tests check file: the nearest folder above it that
// has some, so ui's pixel pages check ui/paint. A page is ui's, which draws it. The layout's
// code is ui's too, whose pages it lays out, and the engine is the layout's, ui's and css's.
func checkedBy(module fs.FS, file string) []string {
	if page, isPage := strings.CutPrefix(file, pages); isPage && strings.Contains(page, "/") {
		return []string{"ui"}
	}
	if strings.HasPrefix(file, engine) {
		return []string{"css", "ui", layout}
	}
	if isLayoutCode(file) {
		return []string{"ui", layout}
	}

	for folder := path.Dir(file); folder != "."; folder = path.Dir(folder) {
		fixture := slices.Contains(strings.Split(folder, "/"), "testdata")
		if !fixture && hasChromeTests(module, folder) {
			return []string{folder}
		}
	}

	return nil
}

func isLayoutCode(file string) bool {
	return strings.HasPrefix(file, layout+"/") &&
		strings.HasSuffix(file, ".go") &&
		!strings.HasSuffix(file, "_test.go") &&
		!strings.Contains(file, "/testdata/")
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
