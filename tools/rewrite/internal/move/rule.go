// Package move moves names of a Go package to another, or a whole package
// to another folder: it rewrites every reference to them in a module, and
// the imports that go with them.
package move

import (
	"fmt"
	"maps"
	"path"
	"slices"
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
	// first. A rule without names, nor OnArgument or OnBeside, moves the folder.
	Names map[string]string
	// Common are the methods whose name others have too. In a page, which
	// is read without types, one is only taken for the rule's when it is
	// called on something named after its type: sheet.Text().
	Common []string
	// OnArgument are the methods, each written Type.Method, that took one value and are
	// now called on it: parent.Remove(child) is child.Remove(). They stay in From, and the
	// rule names no To.
	OnArgument []string
	// OnBeside are the methods, each written Type.Method, that are now one of another type
	// of From, which takes what they were called on: n.Box() is doc.BorderBox(n), for the
	// one Document that a variable, or a field of one, is where the call stands. They stay
	// in From, and the rule names no To.
	OnBeside map[string]string
	// Respelled are the methods written another way on the same value, each written
	// Type.Method: n.SetID(id) is n.SetAttr("id", id).
	Respelled map[string]Spelling
	// ByHand are the methods a person turns, each with what to write in its place. The rule
	// lists their uses.
	ByHand map[string]string
	// Merge is set for a folder that goes into a package that exists.
	Merge *Merge
}

// Spelling is another way to write a call of a method.
type Spelling struct {
	Method string
	// First is an argument, as written in Go, that goes before the others.
	First string
	// Without is a method called on what the old one gave, and that the new one makes
	// needless: n.Tag().String() is n.TagName().
	Without string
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
	// onArgument are the methods now called on what they took.
	onArgument map[symbol]bool
	// onBeside are the methods now called on what is beside them, each with the method of
	// that type.
	onBeside map[symbol]symbol
	// respelled are the methods written another way, and byHand those a person turns.
	respelled map[symbol]Spelling
	byHand    map[symbol]string
	// left are the packages names leave.
	left map[string]bool
}

func movesOf(rules []Rule) moves {
	all := moves{
		symbols:    map[symbol]symbol{},
		onArgument: map[symbol]bool{},
		onBeside:   map[symbol]symbol{},
		respelled:  map[symbol]Spelling{},
		byHand:     map[symbol]string{},
		left:       map[string]bool{},
	}
	for _, r := range rules {
		if r.wholeFolder() {
			all.folders = append(all.folders, r)
		}
		for _, method := range r.OnArgument {
			all.onArgument[symbol{r.From, method}] = true
		}
		for method, to := range r.OnBeside {
			all.onBeside[symbol{r.From, method}] = symbol{r.From, to}
		}
		for method, spelling := range r.Respelled {
			all.respelled[symbol{r.From, method}] = spelling
		}
		for method, instead := range r.ByHand {
			all.byHand[symbol{r.From, method}] = instead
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

// others reports a method called on receiver, in a page, that is probably
// another type's.
func (r Rule) others(receiver, method string) bool {
	if !slices.Contains(r.Common, method) {
		return false
	}
	for from := range r.Names {
		kind, name, _ := strings.Cut(from, ".")
		if name == method && strings.EqualFold(kind, receiver) {
			return false
		}
	}

	return true
}

// method reports whether a rule moves a method called name.
func (m moves) method(name string) bool {
	for from := range m.symbols {
		if _, method, ok := strings.Cut(from.name, "."); ok && method == name {
			return true
		}
	}

	return false
}

func (r Rule) wholeFolder() bool {
	return len(r.Names) == 0 && len(r.calls()) == 0
}

// calls are the methods whose calls the rule turns or lists, and that stay in From.
func (r Rule) calls() []string {
	calls := slices.Clone(r.OnArgument)
	calls = slices.AppendSeq(calls, maps.Keys(r.OnBeside))
	calls = slices.AppendSeq(calls, maps.Keys(r.Respelled))

	return slices.AppendSeq(calls, maps.Keys(r.ByHand))
}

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
