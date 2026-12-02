package svg //nolint:testpackage // white-box: svg's own copy of the blend maths

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnOpaqueColourOverAnotherTakesItsModesMix(t *testing.T) {
	red := [4]float32{1, 0, 0, 1}
	grey := [4]float32{0.5, 0.5, 0.5, 1}
	cases := []struct {
		mode BlendMode
		want [4]float32
	}{
		{BlendNormal, [4]float32{1, 0, 0, 1}},
		{BlendMultiply, [4]float32{0.5, 0, 0, 1}},
		{BlendScreen, [4]float32{1, 0.5, 0.5, 1}},
		{BlendDifference, [4]float32{0.5, 0.5, 0.5, 1}},
	}
	for _, c := range cases {
		got := blendPixel(red, grey, c.mode)

		assert.InDeltaSlice(t, c.want[:], got[:], 1e-6, "mode %d", c.mode)
	}
}

func TestPlusLighterAddsUpToWhite(t *testing.T) {
	half := [4]float32{0.5, 0.5, 0.5, 1}
	got := blendPixel(half, [4]float32{0.75, 0, 0.25, 1}, BlendPlusLighter)

	assert.Equal(t, [4]float32{1, 0.5, 0.75, 1}, got)
}
