package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/values"
)

func TestAColourIsDecodedToLinearLightWithItsAlpha(t *testing.T) {
	t.Parallel()

	red := values.Colour{Space: values.SRGB, Ch: [3]float64{1, 0, 0}, Alpha: 1}
	assert.Equal(t, color.Color{R: 1, A: 1}, red.Linear())

	halfGrey := values.Colour{Space: values.SRGB, Ch: [3]float64{0.5, 0.5, 0.5}, Alpha: 0.25}
	got := halfGrey.Linear()
	assert.InDelta(t, color.SRGBToLinear(0.5), got.R, 1e-6)
	assert.InDelta(t, got.R, got.G, 1e-9)
	assert.InDelta(t, 0.25, got.A, 1e-6)

	inOklch := values.Colour{Space: values.Oklch, Ch: [3]float64{0.5, 0, 0}, Alpha: 1}
	assert.InDelta(t, inOklch.SRGB().R, float64(color.LinearToSRGB(inOklch.Linear().R)), 1e-4)
}
