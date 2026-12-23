package main

import (
	"go/types"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/packages"

	"github.com/lantervale/ember/tools/rewrite/internal/move"
)

// typesOf are the types of the package of ember at importPath.
func typesOf(t *testing.T, importPath string) *types.Package {
	t.Helper()
	config := &packages.Config{
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedImports | packages.NeedDeps,
	}
	loaded, err := packages.Load(config, importPath)
	require.NoError(t, err)
	require.Len(t, loaded, 1)
	require.Empty(t, loaded[0].Errors)

	return loaded[0].Types
}

// has reports whether pkg has name, a method written Type.Method.
func has(pkg *types.Package, name string) bool {
	owner, method, isMethod := strings.Cut(name, ".")
	object := pkg.Scope().Lookup(owner)
	if object == nil || !isMethod {
		return object != nil
	}
	found, _, _ := types.LookupFieldOrMethod(object.Type(), true, pkg, method)
	_, ok := found.(*types.Func)

	return ok
}

func named(t *testing.T, name string) move.Rule {
	t.Helper()
	at := slices.IndexFunc(rules(), func(r move.Rule) bool { return r.Name == name })
	require.GreaterOrEqual(t, at, 0, name)

	return rules()[at]
}

func TestARuleNamesWhatItsPackageHas(t *testing.T) {
	ui := typesOf(t, ember+"ui")

	for _, rule := range []move.Rule{named(t, "text"), named(t, "elements")} {
		for name := range rule.Names {
			assert.True(t, has(ui, name), "%s: ui has no %s", rule.Name, name)
		}
	}
}

// A function or method of ui whose signature holds a type of ui/css keeps
// ui on the language for as long as it is there.
func TestTheTextRuleNamesWhatHoldsATypeOfCSS(t *testing.T) {
	ui := typesOf(t, ember+"ui")
	text := named(t, "text")

	for _, name := range []string{
		"Document.ComputedStyle",
		"Document.MatchedRules",
		"Document.RegisterProperty",
		"Document.RegisteredProperties",
	} {
		require.True(t, has(ui, name), name)
		assert.Contains(t, text.Names, name)
	}
}

func TestTheTextRuleTakesASheetReadAhead(t *testing.T) {
	text := named(t, "text")

	assert.Equal(t, "PrepareSheet", text.Names["PrepareSheet"])
	assert.Equal(t, "AddPrepared", text.Names["Document.AddPrepared"])
	assert.Equal(t, "FetchSheets", text.Names["FetchSheets"])
	assert.Equal(t, "KeepParsedSheets", text.Names["KeepParsedSheets"])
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
	language := typesOf(t, ember+"ui/css")
	ui := typesOf(t, ember+"ui")
	taken := map[string]string{}

	for from, to := range named(t, "text").Names {
		assert.Empty(t, taken[to], "%s and %s are both css.%s", from, taken[to], to)
		taken[to] = from

		there := language.Scope().Lookup(to)
		if there == nil {
			continue
		}
		here := ui.Scope().Lookup(from)
		same := here != nil && types.Unalias(here.Type()).String() == there.Type().String()
		assert.True(t, same, "%s: ui/css has another %s", from, to)
	}
}
