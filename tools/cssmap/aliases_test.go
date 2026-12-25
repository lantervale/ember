package main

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

// The engine's names left ui/css at the cut (decision 0301): one passed on again
// would be public once more, under the language's name.
func TestUICSSPassesOnNoneOfTheEnginesNames(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.FromSlash("../../" + folder + "/*.go"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, wrong := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		require.NoError(t, wrong)
		assert.Empty(t, namesPassedOnBy(f), "%s: name internal/cascade instead", name)
	}
}

func TestWhatPassingANameOnIs(t *testing.T) {
	t.Parallel()
	const source = `package css
type Element = cascade.Element
type Reader struct{}
const End, own = cascade.End, 1
func Compute(root *Node) []Warning { return cascade.Compute(root) }
func Parse(text string) *Sheet { return cascade.Prepare(read(text)) }
func compute(root *Node) []Warning { return cascade.Compute(root) }
func (r Reader) Compute(root *Node) []Warning { return cascade.Compute(root) }`
	f, err := parser.ParseFile(token.NewFileSet(), "passed.go", source, 0)
	require.NoError(t, err)

	assert.Equal(t, []string{"Element", "End", "Compute"}, namesPassedOnBy(f))
}

// namesPassedOnBy are the exported names of f that are the engine's own: a type or a
// value that is one of its, and a function that only calls the engine's of its name.
func namesPassedOnBy(f *ast.File) []string {
	var names []string
	for _, d := range f.Decls {
		names = append(names, passedOnBy(d)...)
	}

	return names
}

func passedOnBy(d ast.Decl) []string {
	if f, isFunc := d.(*ast.FuncDecl); isFunc {
		if f.Recv == nil && f.Name.IsExported() && callsItsNamesake(f) {
			return []string{f.Name.Name}
		}

		return nil
	}

	general, isGeneral := d.(*ast.GenDecl)
	if !isGeneral {
		return nil
	}

	var names []string
	for _, spec := range general.Specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			if spec.Name.IsExported() && spec.Assign.IsValid() && isEngines(spec.Type) {
				names = append(names, spec.Name.Name)
			}
		case *ast.ValueSpec:
			for i, value := range spec.Values {
				if spec.Names[i].IsExported() && isEngines(value) {
					names = append(names, spec.Names[i].Name)
				}
			}
		}
	}

	return names
}

// isEngines is whether e is a name of the engine's package.
func isEngines(e ast.Expr) bool {
	selected, isSelector := e.(*ast.SelectorExpr)
	if !isSelector {
		return false
	}
	from, isName := selected.X.(*ast.Ident)

	return isName && from.Name == "cascade"
}

// callsItsNamesake is whether f does nothing but return the engine's function of the
// same name.
func callsItsNamesake(f *ast.FuncDecl) bool {
	if f.Body == nil || len(f.Body.List) != 1 {
		return false
	}
	returned, isReturn := f.Body.List[0].(*ast.ReturnStmt)
	if !isReturn || len(returned.Results) != 1 {
		return false
	}
	call, isCall := returned.Results[0].(*ast.CallExpr)
	if !isCall || !isEngines(call.Fun) {
		return false
	}
	called, isSelector := call.Fun.(*ast.SelectorExpr)

	return isSelector && called.Sel.Name == f.Name.Name
}
