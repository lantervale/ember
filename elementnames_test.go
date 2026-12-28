package ember_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// uiConstructors are the functions of ui that build an element: the one with
// no look. The names of HTML's elements are html's (decision 0299).
func uiConstructors() []string { return []string{"Element"} }

func TestUIBuildsOneNeutralElement(t *testing.T) {
	files, err := filepath.Glob("ui/*.go")
	require.NoError(t, err)

	var found []string
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		found = append(found, constructorsIn(t, path)...)
	}

	assert.Equal(t, uiConstructors(), found, "an element named after a tag is built in html")
}

// The tests of package ui build a few elements of html by functions of their
// own, which the tests beside them see too, and are not to use.
func TestTheTestsOfUITakeTheElementsFromHTML(t *testing.T) {
	ofTheTests := constructorsIn(t, "ui/elements_internal_test.go")
	files, err := filepath.Glob("ui/*_test.go")
	require.NoError(t, err)

	for _, path := range files {
		file := parsed(t, path)
		if file.Name.Name != "ui_test" {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			use, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if from, named := use.X.(*ast.Ident); named && from.Name == "ui" {
				assert.NotContains(t, ofTheTests, use.Sel.Name, "%s: take it from html", path)
			}

			return true
		})
	}
}

// constructorsIn are the exported functions of the file at path that take
// arguments and give a node.
func constructorsIn(t *testing.T, path string) []string {
	t.Helper()
	var names []string
	for _, d := range parsed(t, path).Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Recv != nil || !f.Name.IsExported() || f.Type.Results == nil {
			continue
		}
		result, ok := f.Type.Results.List[0].Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		if node, named := result.X.(*ast.Ident); named && node.Name == "Node" {
			names = append(names, f.Name.Name)
		}
	}

	return names
}

func parsed(t *testing.T, path string) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	require.NoError(t, err)

	return file
}
