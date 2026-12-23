package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
)

func TestAWidthTakesCalcSize(t *testing.T) {
	for _, declaration := range []string{
		"width: calc-size(auto, size * 2)",
		"width: calc-size(fit-content, size + 20px)",
		"width: calc-size(any, 10px)",
	} {
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)
		assert.Equal(t, declaration[len("width: "):], css.SpecifiedOf(decls[0]), declaration)
	}
}
