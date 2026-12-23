package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
)

func TestACSSWideKeywordIsWrittenAloneInASpecifiedValue(t *testing.T) {
	cases := map[string]string{
		"flex: initial":             "initial",
		"flex: INHERIT":             "inherit",
		"grid-template: unset":      "unset",
		"font-family: revert":       "revert",
		"place-items: revert-layer": "revert-layer",
		"color: initial":            "initial",
	}
	for declaration, want := range cases {
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)
		assert.Equal(t, want, css.SpecifiedOf(decls[0]), declaration)
	}
}
