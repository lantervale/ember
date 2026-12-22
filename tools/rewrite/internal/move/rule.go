// Package move moves names of a Go package to another, or a whole package
// to another folder: it rewrites every reference to them in a module, and
// the imports that go with them.
package move

import (
	"fmt"
	"path"
	"strings"
)

// Rule moves names from one package to another, or the whole package, with
// those under it, when it names none.
type Rule struct {
	// Name is what the rule is called on the command line, and About what
	// it does, in a line.
	Name, About string
	// From and To are the import paths of the package that has the names
	// and of the one that gets them.
	From, To string
	// Names are the names moved, each with what it is called in To. A method
	// is written Type.Method, and becomes a function given its receiver
	// first. A rule without names moves the folder.
	Names map[string]string
}

// Same are names that keep their spelling where they go.
func Same(names ...string) map[string]string {
	same := make(map[string]string, len(names))
	for _, name := range names {
		same[name] = name
	}

	return same
}

// Report is what a run did, or would do.
type Report struct {
	Changed []Change
	Left    []Left
}

// Change is a file rewritten, and how many references moved in it.
type Change struct {
	File       string
	References int
}

// Left is a reference a rule names and could not rewrite.
type Left struct {
	File         string
	Line, Column int
	Name, Why    string
	// Expected marks a name used inside the package that has it, which
	// ends with the last use elsewhere: it is no failure of the run.
	Expected bool
}

func (l Left) String() string {
	return fmt.Sprintf("%s:%d:%d: %s: %s", l.File, l.Line, l.Column, l.Name, l.Why)
}

// short is an import path as a person says it: its repository and folder.
func short(importPath string) string {
	parts := strings.SplitN(importPath, "/", 3)

	return parts[len(parts)-1]
}

// symbol is a name of a package.
type symbol struct{ path, name string }

// moves are where each symbol goes, and each folder, of all the rules of a
// run.
type moves struct {
	symbols map[symbol]symbol
	folders []Rule
	// left are the packages names leave.
	left map[string]bool
}

func movesOf(rules []Rule) moves {
	all := moves{
		symbols: map[symbol]symbol{},
		left:    map[string]bool{},
	}
	for _, r := range rules {
		if r.wholeFolder() {
			all.folders = append(all.folders, r)
		}
		for from, to := range r.Names {
			all.left[r.From] = true
			all.symbols[symbol{r.From, from}] = symbol{r.To, to}
		}
	}

	return all
}

// methods are the names of the methods the rule moves, without their type.
func (r Rule) methods() map[string]string {
	methods := map[string]string{}
	for from, to := range r.Names {
		if _, method, ok := strings.Cut(from, "."); ok {
			methods[method] = to
		}
	}

	return methods
}

func (r Rule) wholeFolder() bool { return len(r.Names) == 0 }

// folder is where the package at importPath goes with its folder, or the
// folder it is under.
func (m moves) folder(importPath string) (string, bool) {
	for _, r := range m.folders {
		rest, under := strings.CutPrefix(importPath, r.From)
		if under && (rest == "" || rest[0] == '/') {
			return r.To + rest, true
		}
	}

	return "", false
}

// packageName is the name of the package at importPath, which ember's are
// all named after their folder.
func packageName(importPath string) string { return path.Base(importPath) }
