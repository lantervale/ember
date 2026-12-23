package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
)

func TestAFamilyNameIsQuotedOnlyWhereItWouldReadOtherwise(t *testing.T) {
	cases := map[string]string{
		"font-family: Twisty Tie":          `"Twisty Tie"`,
		"font-family: 'Twisty Tie'":        `"Twisty Tie"`,
		"font-family: Times  New Roman":    `"Times New Roman"`,
		"font-family: 'Veronica'":          "Veronica",
		"font-family: '34J'":               `"34J"`,
		`font-family: "serif"`:             `"serif"`,
		`font-family: "sans-serif", serif`: `"sans-serif", serif`,
		`font-family: "initial"`:           `"initial"`,
		`font-family: "default"`:           `"default"`,
		`font-family: "revert-layer"`:      `"revert-layer"`,
	}
	for declaration, want := range cases {
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)
		assert.Equal(t, want, css.SpecifiedOf(decls[0]), declaration)
	}
}
