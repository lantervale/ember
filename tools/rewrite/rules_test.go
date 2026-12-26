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

func TestWhatTheElementsRuleMovesIsInHTMLAndHasLeftUI(t *testing.T) {
	ui := declaredIn(t, "ui")
	html := declaredIn(t, "html")

	for from, to := range named(t, "elements").Names {
		assert.True(t, html[to], "html has no %s, for ui's %s", to, from)
		assert.False(t, ui[from], "ui still has %s", from)
	}
}

// What the text rule sends to css has left ui (decision 0299), but for the names
// that hold no CSS text or give typed values, which ui keeps beside css's.
func TestWhatTheTextRuleMovesIsInCSSAndHasLeftUI(t *testing.T) {
	ui := declaredIn(t, "ui", "internal/dom")
	css := declaredIn(t, "css")
	kept := []string{
		"Document.Animate",
		"KeepParsedSheets",
		"KeptSheets",
		"PreparedSheet",
		"SheetFetcher",
	}

	names := named(t, "text").Names
	for _, name := range kept {
		assert.Contains(t, names, name)
	}

	for from, to := range names {
		isKept := slices.Contains(kept, from)

		assert.True(t, css[to], "css has no %s, for ui's %s", to, from)
		assert.Equal(t, isKept, ui[from], "whether ui has %s", from)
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

// css.Media is the medium.
func TestTheTextRuleRenamesWhatCSSHasUnderThatName(t *testing.T) {
	text := named(t, "text")

	assert.Equal(t, "InMedia", text.Names["Media"])
	assert.Equal(t, "MediaText", text.Names["Sheet.Media"])
}

// Each name the text rule gives is the language's own, and no two of ui's land on one.
func TestTheTextRuleGivesEachNameAPlaceOfItsOwn(t *testing.T) {
	language := declaredIn(t, "css")
	taken := map[string]string{}

	for from, to := range named(t, "text").Names {
		assert.Empty(t, taken[to], "%s and %s are both css.%s", from, taken[to], to)
		taken[to] = from
		assert.True(t, language[to], "%s: css has no %s", from, to)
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

func TestATestHelperGoesWhereEveryTestReaches(t *testing.T) {
	for name, to := range map[string]string{
		"shard":     "shard",
		"sheettest": "sheettest",
		"uichrome":  "uichrome",
	} {
		rule := named(t, name)

		from := strings.TrimSuffix(name, "ui")
		if name == "uichrome" {
			from = "chrome"
		}
		assert.Equal(t, "github.com/lantervale/ember/ui/internal/"+from, rule.From)
		assert.Equal(t, "github.com/lantervale/ember/internal/"+to, rule.To)
		assert.Empty(t, rule.Names, "%s moves whole", name)
	}
}

// What landed in either of the language's two folders before the move may meet a name or a file of the
// other: the rule is to be told of it.
func TestTheLanguageMeetsNothingInThePackageItGoesTo(t *testing.T) {
	t.Setenv("GOWORK", "off")

	report, err := move.Run(filepath.Join("..", ".."), []move.Rule{named(t, "css")}, false)

	require.NoError(t, err)
	for _, left := range report.Left {
		assert.NotContains(t, left.Why, "both packages declare it", left.String())
		assert.NotContains(t, left.Why, "the other package", left.String())
		assert.NotContains(t, left.Why, "to be given another", left.String())
	}
}
