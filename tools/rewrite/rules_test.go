package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/tools/rewrite/internal/move"
)

// declaredIn are the functions, methods and types declared in the folders
// of ember, a method written Type.Method.
func declaredIn(t *testing.T, folders ...string) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	for _, folder := range folders {
		files, err := filepath.Glob(filepath.Join("..", "..", folder, "*.go"))
		require.NoError(t, err)
		require.NotEmpty(t, files, folder)

		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			parsed, unread := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
			require.NoError(t, unread)
			for _, name := range declared(parsed) {
				names[name] = true
			}
		}
	}

	return names
}

func declared(file *ast.File) []string {
	var names []string
	for _, declaration := range file.Decls {
		switch declaration := declaration.(type) {
		case *ast.FuncDecl:
			names = append(names, owner(declaration)+declaration.Name.Name)
		case *ast.GenDecl:
			for _, spec := range declaration.Specs {
				if kind, ok := spec.(*ast.TypeSpec); ok {
					names = append(names, kind.Name.Name)
				}
			}
		}
	}

	return names
}

// owner is "Type." for a method, nothing for a function.
func owner(function *ast.FuncDecl) string {
	if function.Recv == nil {
		return ""
	}
	receiver := function.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}
	kind, ok := receiver.(*ast.Ident)
	if !ok {
		return ""
	}

	return kind.Name + "."
}

func named(t *testing.T, name string) move.Rule {
	t.Helper()
	at := slices.IndexFunc(rules(), func(r move.Rule) bool { return r.Name == name })
	require.GreaterOrEqual(t, at, 0, name)

	return rules()[at]
}

func TestARuleNamesWhatItsPackageHas(t *testing.T) {
	ui := declaredIn(t, "ui", "internal/dom")

	for _, rule := range []move.Rule{named(t, "text"), named(t, "elements")} {
		for name := range rule.Names {
			assert.True(t, ui[name], "%s: ui has no %s", rule.Name, name)
		}
	}
}

func TestTheTextRuleTakesWhatReadsFetchesOrInspectsASheet(t *testing.T) {
	text := named(t, "text")

	for _, name := range []string{
		"PrepareSheet",
		"KeepParsedSheets",
		"FetchSheets",
		"Document.AddPrepared",
		"Document.MatchedRules",
		"Document.RegisterProperty",
		"Document.Animate",
	} {
		assert.Contains(t, text.Names, name)
	}
}

// css.Media is the medium, and css.Keyframe the one of @keyframes.
func TestTheTextRuleRenamesWhatCSSHasUnderThatName(t *testing.T) {
	text := named(t, "text")

	assert.Equal(t, "InMedia", text.Names["Media"])
	assert.Equal(t, "MediaText", text.Names["Sheet.Media"])
	assert.Equal(t, "ScriptKeyframe", text.Names["Keyframe"])
}

// The language keeps its names when ui's join them: none may meet another.
func TestTheTextRuleGivesEachNameAPlaceOfItsOwn(t *testing.T) {
	language := declaredIn(t, "ui/css")
	taken := map[string]string{}

	for from, to := range named(t, "text").Names {
		assert.Empty(t, taken[to], "%s and %s are both css.%s", from, taken[to], to)
		taken[to] = from

		// ui.Keyframe is another name of css.ScriptKeyframe already.
		if from != "Keyframe" {
			assert.False(t, language[to], "%s: ui/css has another %s", from, to)
		}
	}
}

func TestAnEnginePackageGoesToTheEnginesHome(t *testing.T) {
	for _, name := range []string{
		"outline",
		"orient",
		"dom",
		"values",
		"counterstyles",
		"fontfaces",
		"conditions",
		"selectors",
		"rules",
	} {
		rule := named(t, name)

		assert.Equal(t, "github.com/lantervale/ember/ui/internal/"+name, rule.From)
		assert.Equal(t, "github.com/lantervale/ember/internal/"+name, rule.To)
		assert.Empty(t, rule.Names, "%s moves whole", name)
	}
}
