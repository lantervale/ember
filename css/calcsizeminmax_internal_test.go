package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMinAndMaxSizesTakeCalcSize(t *testing.T) {
	for _, name := range []string{"min-width", "min-height", "max-width", "max-height"} {
		decls, warns := ParseInline(name+": calc-size(min-content, size * 2)", Browser())
		require.Empty(t, warns, name)
		assert.Len(t, decls, 1, name)
	}
}

func TestAMinOrMaxSizeIsWrittenFromItsStyleMovingOrStill(t *testing.T) {
	for _, name := range []string{"min-width", "min-height", "max-width", "max-height"} {
		assert.True(t, writtenFromStyle[name], name)
	}
}
