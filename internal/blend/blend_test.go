package blend_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/blend"
)

func TestAnOpaqueColourOverAnotherTakesItsModesMix(t *testing.T) {
	red := [4]float32{1, 0, 0, 1}
	grey := [4]float32{0.5, 0.5, 0.5, 1}
	cases := []struct {
		mode blend.Mode
		want [4]float32
	}{
		{blend.Normal, [4]float32{1, 0, 0, 1}},
		{blend.Multiply, [4]float32{0.5, 0, 0, 1}},
		{blend.Screen, [4]float32{1, 0.5, 0.5, 1}},
		{blend.Difference, [4]float32{0.5, 0.5, 0.5, 1}},
	}
	for _, c := range cases {
		got := blend.Pixel(red, grey, c.mode)

		assert.InDeltaSlice(t, c.want[:], got[:], 1e-6, "mode %d", c.mode)
	}
}

func TestTheNonSeparableModesKeepAnOpaqueColourOpaque(t *testing.T) {
	red := [4]float32{1, 0, 0, 1}
	grey := [4]float32{0.5, 0.5, 0.5, 1}
	for _, mode := range []blend.Mode{blend.Hue, blend.Saturation, blend.Color, blend.Luminosity} {
		got := blend.Pixel(red, grey, mode)

		assert.InDelta(t, 1, got[3], 1e-6, "mode %d", mode)
	}
}

func TestPlusLighterAddsUpToWhite(t *testing.T) {
	half := [4]float32{0.5, 0.5, 0.5, 1}
	got := blend.Pixel(half, [4]float32{0.75, 0, 0.25, 1}, blend.PlusLighter)

	assert.Equal(t, [4]float32{1, 0.5, 0.75, 1}, got)
}
