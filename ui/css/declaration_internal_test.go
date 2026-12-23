package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/rules"
)

// A keyword of the cascade is read alone, whatever the whitespace round it and
// its case, and nothing of a value of several words.
func TestAKeywordOfTheCascadeIsReadAlone(t *testing.T) {
	cases := map[string]rules.Keyword{
		"revert":           rules.Revert,
		"  revert-layer  ": rules.RevertLayer,
		"Revert":           rules.Revert,
		"INHERIT":          rules.Inherit,
		"initial":          rules.Initial,
		"unset":            rules.Unset,
		"revert revert":    rules.NoKeyword,
		"1px revert":       rules.NoKeyword,
		"\"inherit\"":      rules.NoKeyword,
		"default":          rules.NoKeyword,
		"":                 rules.NoKeyword,
		"   ":              rules.NoKeyword,
	}
	for text, want := range cases {
		assert.Equal(t, want, keywordOf(componentsOf(text)), "%q", text)
	}
}

func TestADeclarationSaysWhetherItMayInherit(t *testing.T) {
	cases := map[string]bool{
		"width: inherit":              true,
		"margin: Inherit !important":  true,
		"width: var(--empty) inherit": true,
		"width: 1px":                  false,
		"width: unset":                false,
		"width: var(--w)":             false,
	}
	for text, want := range cases {
		d := declaration(t, text)
		assert.Equal(t, want, d.MayInherit(), text)
	}
}

func TestADeclarationIsNamedAsWrittenAndAsItStands(t *testing.T) {
	logical := declaration(t, "margin-inline-start: 2px !important")
	assert.Equal(t, "margin-left", logical.Name())
	assert.Equal(t, "margin-inline-start", logical.WrittenName())
	assert.True(t, logical.Flow())
	assert.Equal(t, "margin-inline-start: 2px !important", declarationText(&logical))

	sides := declaration(t, "margin-inline: 2px")
	assert.Equal(t, "margin-inline", sides.Name())
	assert.True(t, sides.Flow())

	physical := declaration(t, "MARGIN-LEFT: 2px")
	assert.Equal(t, "margin-left", physical.WrittenName())
	assert.False(t, physical.Flow())
}

func TestImportantIsReadOffTheEndOfAValue(t *testing.T) {
	cases := map[string]struct {
		value     string
		important bool
	}{
		"red!important":          {"red", true},
		"red ! IMPORTANT":        {"red", true},
		"red important":          {"red important", false},
		"important":              {"important", false},
		"red !important !nearly": {"red !important !nearly", false},
	}
	for text, want := range cases {
		value, important := withoutImportant(trim(componentsOf(text)))
		assert.Equal(t, want.important, important, text)
		assert.Equal(t, want.value, join(value), text)
	}
}
