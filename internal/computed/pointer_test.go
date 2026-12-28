package computed_test

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	modulePath   = "github.com/lantervale/ember"
	uiPath       = modulePath + "/ui"
	cssPath      = modulePath + "/css"
	kitPath      = modulePath + "/kit"
	internalPath = modulePath + "/internal/"
	computedPath = internalPath + "computed"
)

// listed is what go list says of a package: its files, its export data
// and, for a test variant, the package it tests.
type listed struct {
	ImportPath   string   `json:"ImportPath"`
	Dir          string   `json:"Dir"`
	Export       string   `json:"Export"`
	ForTest      string   `json:"ForTest"`
	GoFiles      []string `json:"GoFiles"`
	TestGoFiles  []string `json:"TestGoFiles"`
	XTestGoFiles []string `json:"XTestGoFiles"`
}

// A computed style is held behind a pointer everywhere outside its
// package (decision 0285): its groups are pointers that styles share,
// so a copy of the struct would share them too, and a write through the
// copy would reach every style sharing them. No variable, field,
// parameter, result, element or expression of ui or of the engine's
// packages holds a Computed by value, and no assignment gives a style
// another's group: the values are copied, *s.Text = *o.Text.
func TestAComputedStyleIsAlwaysBehindAPointer(t *testing.T) {
	root := moduleRoot(t)
	packages := uiPackages(t, root)
	exports := exportsOf(packages)

	var found []string
	for _, p := range packages {
		if p.ForTest != "" || strings.HasSuffix(p.ImportPath, ".test") {
			continue
		}
		if !mayHoldAStyle(p.ImportPath) {
			continue
		}
		own := append(slices.Clone(p.GoFiles), p.TestGoFiles...)
		found = append(found, valueUses(t, p, own, exports.plain)...)
		found = append(found, valueUses(t, p, p.XTestGoFiles, exports.forTests(p.ImportPath))...)
	}

	slices.Sort(found)
	if len(found) > 0 {
		t.Errorf("%d places hold a style.Computed by value or share a group (decision 0285):\n%s",
			len(found), strings.Join(found, "\n"))
	}
}

// mayHoldAStyle reports whether the package at path is ui's, the language, the kit
// or the engine's, other than the one that declares Computed.
func mayHoldAStyle(path string) bool {
	if path == computedPath {
		return false
	}
	if path == cssPath || path == kitPath {
		return true
	}

	return strings.HasPrefix(path, uiPath) || strings.HasPrefix(path, internalPath)
}

func TestTheGuardReadsTheEngineWhereverItLives(t *testing.T) {
	for path, want := range map[string]bool{
		uiPath:                    true,
		uiPath + "/internal/box":  true,
		cssPath:                   true,
		kitPath:                   true,
		internalPath + "dom":      true,
		computedPath:              false,
		modulePath + "/platform":  false,
		"golang.org/x/text/width": false,
	} {
		if got := mayHoldAStyle(path); got != want {
			t.Errorf("%s: %v, want %v", path, got, want)
		}
	}
}

// moduleRoot is the folder of this module's go.mod.
func moduleRoot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		t.Fatalf("go env GOMOD: %v", err)
	}

	return filepath.Dir(strings.TrimSpace(string(out)))
}

// uiPackages are the packages of ui and of ember/internal, their tests and
// everything they import, their export data built.
func uiPackages(t *testing.T, root string) []listed {
	t.Helper()
	cmd := exec.Command(
		"go",
		"list",
		"-tags", "chrome",
		"-export",
		"-deps",
		"-test",
		"-json",
		"./ui/...",
		"./css",
		"./kit",
		"./internal/...",
	)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -export ./ui/... ./css ./kit ./internal/...: %v\n%s", err, stderr.String())
	}

	var packages []listed
	decoder := json.NewDecoder(bytes.NewReader(out))
	for {
		var p listed
		decodeErr := decoder.Decode(&p)
		if decodeErr == io.EOF {
			break
		}
		if decodeErr != nil {
			t.Fatalf("reading go list: %v", decodeErr)
		}
		packages = append(packages, p)
	}

	return packages
}

// exportData maps import paths to export files: plain for the packages
// as built, tests for their variants built with their own test files.
type exportData struct {
	plain map[string]string
	tests map[string]string
}

func exportsOf(packages []listed) exportData {
	e := exportData{plain: map[string]string{}, tests: map[string]string{}}
	for _, p := range packages {
		if p.Export == "" {
			continue
		}
		if p.ForTest == "" {
			e.plain[p.ImportPath] = p.Export
			continue
		}
		if strings.HasPrefix(p.ImportPath, p.ForTest+" [") {
			e.tests[p.ForTest] = p.Export
		}
	}

	return e
}

// forTests is the plain export data, with path's own test variant in
// place of it: an external test package sees the package with its test
// files.
func (e exportData) forTests(path string) map[string]string {
	variant, ok := e.tests[path]
	if !ok {
		return e.plain
	}
	m := make(map[string]string, len(e.plain))
	for k, v := range e.plain {
		m[k] = v
	}
	m[path] = variant

	return m
}

// valueUses type-checks files of p against exports and lists where a
// Computed is held by value.
func valueUses(t *testing.T, p listed, files []string, exports map[string]string) []string {
	t.Helper()
	if len(files) == 0 {
		return nil
	}
	fset := token.NewFileSet()
	var parsed []*ast.File
	for _, name := range files {
		f, err := parser.ParseFile(fset, filepath.Join(p.Dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parsing %s: %v", name, err)
		}
		parsed = append(parsed, f)
	}

	lookup := func(path string) (io.ReadCloser, error) {
		file, ok := exports[path]
		if !ok {
			return nil, os.ErrNotExist
		}
		return os.Open(file)
	}
	config := types.Config{
		Importer: importer.ForCompiler(fset, "gc", lookup),
		Error:    func(error) {},
	}
	info := types.Info{
		Defs:  map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	_, err := config.Check(p.ImportPath, fset, parsed, &info)
	if err != nil {
		t.Logf("%s: %v (checked as far as it went)", p.ImportPath, err)
	}

	seen := map[string]bool{}
	var found []string
	note := func(pos token.Pos, what string) {
		where := fset.Position(pos).String()
		if seen[where] {
			return
		}
		seen[where] = true
		found = append(found, where+": "+what)
	}
	for ident, obj := range info.Defs {
		v, ok := obj.(*types.Var)
		if ok && holdsComputed(v.Type()) {
			note(ident.Pos(), ident.Name+" "+types.TypeString(v.Type(), nil))
		}
	}
	for expr, tv := range info.Types {
		if tv.IsValue() && madeValue(expr) && holdsComputed(tv.Type) {
			note(expr.Pos(), "a value of "+types.TypeString(tv.Type, nil))
		}
	}
	for _, f := range parsed {
		ast.Inspect(f, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for _, lhs := range assign.Lhs {
				if sharesGroup(lhs, info) {
					note(lhs.Pos(), "a group given to a style")
				}
			}
			return true
		})
	}

	return found
}

// groupNames are the fields of Computed that are groups.
//
//nolint:gochecknoglobals // a fixed list
var groupNames = []string{"Box", "Flex", "Grid", "Text", "Look", "Rare"}

// sharesGroup reports whether lhs is a group field of a style, which an
// assignment would make another style's.
func sharesGroup(lhs ast.Expr, info types.Info) bool {
	sel, ok := lhs.(*ast.SelectorExpr)
	if !ok || !slices.Contains(groupNames, sel.Sel.Name) {
		return false
	}
	tv, ok := info.Types[sel.X]
	if !ok {
		return false
	}
	t := tv.Type
	if p, isPointer := t.(*types.Pointer); isPointer {
		t = p.Elem()
	}

	return holdsComputed(t)
}

// madeValue reports whether expr makes a value rather than naming one
// whose declaration is judged on its own: a copy out of a pointer, a
// literal, a call's result or a conversion.
func madeValue(expr ast.Expr) bool {
	switch expr.(type) {
	case *ast.StarExpr, *ast.CompositeLit, *ast.CallExpr:
		return true
	default:
		return false
	}
}

// holdsComputed reports whether a value of type t holds a Computed by
// value: the type itself, or an array, slice, map, channel, struct or
// function of one. A pointer to one is fine, and another named type is
// judged where it is defined.
func holdsComputed(t types.Type) bool {
	switch t := t.(type) {
	case *types.Named:
		obj := t.Obj()
		return obj.Pkg() != nil && obj.Pkg().Path() == computedPath && obj.Name() == "Computed"
	case *types.Array:
		return holdsComputed(t.Elem())
	case *types.Slice:
		return holdsComputed(t.Elem())
	case *types.Map:
		return holdsComputed(t.Key()) || holdsComputed(t.Elem())
	case *types.Chan:
		return holdsComputed(t.Elem())
	case *types.Struct:
		for i := range t.NumFields() {
			if holdsComputed(t.Field(i).Type()) {
				return true
			}
		}
		return false
	case *types.Signature:
		return holdsComputed(t.Params()) || holdsComputed(t.Results())
	case *types.Tuple:
		for i := range t.Len() {
			if holdsComputed(t.At(i).Type()) {
				return true
			}
		}
		return false
	default:
		return false
	}
}
