package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
)

func TestAColourPastItsRangeIsMixedOnWhole(t *testing.T) {
	faint := color.RGB(0, 0.4, 0)
	faint.A = 0.5

	sum := mixedColor(faint, color.RGB(0, 0.2, 0), 1, 1)
	half := heldColor(mixedColor(sum, color.Color{}, 0.5, 0.5))

	assert.InDelta(t, 1.5, sum.A, 1e-5)
	assert.InDelta(t, 0.75, half.A, 1e-5)
}

func TestAColourIsHeldToItsRange(t *testing.T) {
	bright := mixedColor(color.White, color.RGB(1, 0, 0), 1, 1)
	past := mixedColor(color.White, color.Black, 1.5, -0.5)
	gone := mixedColor(color.White, color.White, -1, 0.5)

	for _, c := range []color.Color{bright, past} {
		held := heldColor(c)

		assert.InDeltaSlice(t, []float32{1, 1, 1, 1}, []float32{held.R, held.G, held.B, held.A}, 1e-5)
	}
	assert.Equal(t, color.Color{}, heldColor(gone))
}
