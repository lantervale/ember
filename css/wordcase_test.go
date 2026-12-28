package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
)

func TestAKeywordComputesToItsLowerCase(t *testing.T) {
	t.Parallel()

	for property, words := range map[string][2]string{
		"hyphens":           {"AUTO", "auto"},
		"display":           {"Block", "block"},
		"text-align":        {"CENTER", "center"},
		"text-wrap-style":   {"BALANCE", "balance"},
		"overflow-x":        {"HIDDEN", "hidden"},
		"flex-direction":    {"Column", "column"},
		"cursor":            {"POINTER", "pointer"},
		"background-repeat": {"NO-REPEAT", "no-repeat"},
		"object-fit":        {"COVER", "cover"},
	} {
		sheet, warnings := css.Parse("t.css", "p { "+property+": "+words[0]+" }")
		require.Empty(t, warnings, property)

		assert.Equal(t, words[1], computedUnder(sheet, property), property)
	}
}

func TestANameKeepsItsCase(t *testing.T) {
	t.Parallel()

	for _, declaration := range [][2]string{
		{"animation-name", "Slide"},
		{"container-name", "Side"},
		{"counter-reset", "Item 0"},
		{"position-anchor", "--Menu"},
		{"position-try-fallbacks", "--Above"},
	} {
		property, name := declaration[0], declaration[1]
		text := property + ": " + name
		sheet, warnings := css.Parse("t.css", "p { "+text+" }")
		require.Empty(t, warnings, text)
		assert.Equal(t, name, computedUnder(sheet, property), text)

		declarations, _ := css.ParseInline(text, css.Browser())
		assert.Equal(t, name, css.SpecifiedOf(declarations[0]), text)
	}
}
