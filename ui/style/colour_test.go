package style_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

func TestAnAlphaIsHeldBetweenClearAndOpaque(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.RGB(1, 2, 3), style.RGBA(1, 2, 3, 7))
	assert.Equal(t, style.RGBA(1, 2, 3, 0), style.RGBA(1, 2, 3, -1))
	assert.Equal(t, style.RGBA(1, 2, 3, 0), style.RGBA(1, 2, 3, math.NaN()))
	assert.Equal(t, style.Transparent.Plain, style.RGBA(0, 0, 0, 0).Plain)
	assert.Equal(t, style.Transparent.Kind, style.RGBA(0, 0, 0, 0).Kind)
}

func TestAHexThatIsNoColourPanics(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.RGB(255, 204, 119), style.Hex("#fc7"))
	assert.Panics(t, func() { style.Hex("ffce76") }, "with no #")
	assert.Panics(t, func() { style.Hex("#ffce7") })
	assert.Panics(t, func() { style.Hex("#red") })
}
