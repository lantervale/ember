package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// aliasFile holds the functions ui/css passes on to the engine for programs.
const aliasFile = "engine.go"

// What ui/css still names of the engine for programs is public until the cut, so
// decision 0301 lists it: a new one joins the record first.
func TestTheEnginesNamesLeftInUICSSAreTheRecords(t *testing.T) {
	t.Parallel()
	records, err := filepath.Glob(filepath.FromSlash("../../docs/99-decisions/0301-*.md"))
	require.NoError(t, err)
	require.Len(t, records, 1, "decision 0301, the contract's record")
	text, err := os.ReadFile(records[0])
	require.NoError(t, err)

	listed := regexp.MustCompile(`(?m)^\*\*Until the cut, .*$`).FindString(string(text))
	require.NotEmpty(t, listed, "the record's paragraph on the names left in ui/css")
	_, listed, _ = strings.Cut(listed, ":** ")
	listed, _, _ = strings.Cut(listed, ". ")
	var want []string
	for _, name := range regexp.MustCompile("`([A-Za-z]+)`").FindAllStringSubmatch(listed, -1) {
		want = append(want, name[1])
	}

	assert.ElementsMatch(t, want, namesPassedOn(t))
}

// namesPassedOn are the exported names of ui/css that are the engine's own under the
// same package's name: a type or a value that is one of its, anywhere, and the
// functions of aliasFile.
func namesPassedOn(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.FromSlash("../../" + folder + "/*.go"))
	require.NoError(t, err)

	var names []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, wrong := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		require.NoError(t, wrong)
		for _, d := range f.Decls {
			names = append(names, passedOnBy(d, filepath.Base(name) == aliasFile)...)
		}
	}

	return names
}

// passedOnBy are the names of the engine d gives again, its functions too in the file
// that holds them.
func passedOnBy(d ast.Decl, holdsFunctions bool) []string {
	if f, isFunc := d.(*ast.FuncDecl); isFunc {
		if holdsFunctions && f.Name.IsExported() {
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
