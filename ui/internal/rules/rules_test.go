package rules_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/rules"
)

type text string

func (t text) String() string { return string(t) }

func TestADeclarationIsReadBack(t *testing.T) {
	origin := rules.InDirectory("ui")
	d := rules.NewDeclaration(rules.Parts{
		Name:       "width",
		Logical:    "inline-size",
		Flow:       true,
		Important:  true,
		Pos:        rules.Pos{Line: 2, Col: 3},
		Origin:     origin,
		Keyword:    rules.Inherit,
		MayInherit: true,
		Specified:  4,
		Read:       true,
		Source:     text("inherit"),
	})

	specified, read := d.Specified()

	assert.Equal(t, "width", d.Name())
	assert.Equal(t, "inline-size", d.WrittenName())
	assert.True(t, d.Flow())
	assert.True(t, d.Important())
	assert.Equal(t, rules.Pos{Line: 2, Col: 3}, d.Pos())
	assert.Same(t, origin, d.Origin())
	assert.Equal(t, rules.Inherit, d.Keyword())
	assert.True(t, d.MayInherit())
	assert.Equal(t, 4, specified)
	assert.True(t, read)
	assert.Equal(t, text("inherit"), d.Source())
	assert.Equal(t, "inline-size: inherit !important", d.String())
}

func TestAnEmptyDeclarationHoldsNothing(t *testing.T) {
	d := rules.NewDeclaration(rules.Parts{Name: "width"})

	_, read := d.Specified()

	assert.False(t, read)
	assert.Nil(t, d.Source())
	assert.Equal(t, "width", d.WrittenName())
	assert.Equal(t, "width: ", d.String())
}

func TestAKeywordGoesByItsName(t *testing.T) {
	names := map[rules.Keyword]string{
		rules.NoKeyword:   "",
		rules.Inherit:     "inherit",
		rules.Initial:     "initial",
		rules.Unset:       "unset",
		rules.Revert:      "revert",
		rules.RevertLayer: "revert-layer",
	}
	for keyword, name := range names {
		assert.Equal(t, name, keyword.String())
		assert.Equal(t, keyword, rules.KeywordNamed(name))
	}

	assert.Equal(t, rules.NoKeyword, rules.KeywordNamed("red"))
	assert.Empty(t, rules.Keyword(200).String())
}

func TestOnlyTheRevertsRollBack(t *testing.T) {
	assert.True(t, rules.Revert.RollsBack())
	assert.True(t, rules.RevertLayer.RollsBack())
	for _, keyword := range []rules.Keyword{rules.NoKeyword, rules.Inherit, rules.Initial, rules.Unset} {
		assert.False(t, keyword.RollsBack(), keyword.String())
	}
}

func TestAURLIsReadFromWhereItsSheetIs(t *testing.T) {
	address, err := url.Parse("https://example.com/css/site.css")
	require.NoError(t, err)
	var nowhere *rules.Origin
	beside := rules.InDirectory("ui/theme")
	fetched := rules.AtAddress(address)

	assert.Equal(t, "ui/theme/a.png", beside.Resolve("a.png"))
	assert.Equal(t, "https://example.com/img/a.png", fetched.Resolve("../img/a.png"))
	assert.Equal(t, "%zz", fetched.Resolve("%zz"), "an address that reads as none is kept")
	assert.Equal(t, "a.png", nowhere.Resolve("a.png"))
	assert.Equal(t, "a.png", rules.InDirectory("").Resolve("a.png"))
	for _, origin := range []*rules.Origin{nowhere, beside, fetched} {
		assert.Equal(t, "data:x", origin.Resolve("data:x"))
		assert.Empty(t, origin.Resolve(""))
	}

	assert.Equal(t, "https://example.com/css/site.css", fetched.Address())
	assert.Empty(t, beside.Address())
	assert.Empty(t, nowhere.Address())
}
