package ember_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// noInlining is the compiler's word for a function never copied into its callers.
const noInlining = "//go:noinline"

// TestTheStyleConstructorsAreNotCopiedIntoTheirCallers holds the mark on every exported
// function of the packages a look is written with. A look calls hundreds of them, and Go
// copies each small one into every call: that made a program of the kit 1 MB larger.
func TestTheStyleConstructorsAreNotCopiedIntoTheirCallers(t *testing.T) {
	for _, folder := range []string{"ui/style", "ui/selector"} {
		marked := 0
		for _, function := range exportedFunctions(t, folder) {
			if !holdsLine(function.Doc, noInlining) {
				t.Errorf("%s: %s has no %s above it", folder, function.Name.Name, noInlining)
				continue
			}
			marked++
		}
		if marked == 0 {
			t.Errorf("%s: no function marked: the test reads nothing", folder)
		}
	}
}

// exportedFunctions are the exported functions and methods of the package in folder, its
// tests aside.
func exportedFunctions(t *testing.T, folder string) []*ast.FuncDecl {
	t.Helper()
	names, globErr := filepath.Glob(filepath.Join(folder, "*.go"))
	if globErr != nil {
		t.Fatal(globErr)
	}

	var functions []*ast.FuncDecl
	files := token.NewFileSet()
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(files, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, declared := range file.Decls {
			function, ok := declared.(*ast.FuncDecl)
			if ok && function.Name.IsExported() {
				functions = append(functions, function)
			}
		}
	}

	return functions
}

// holdsLine reports whether doc has a line that is text alone.
func holdsLine(doc *ast.CommentGroup, text string) bool {
	if doc == nil {
		return false
	}
	for _, line := range doc.List {
		if line.Text == text {
			return true
		}
	}

	return false
}
