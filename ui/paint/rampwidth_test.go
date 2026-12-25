package paint //nolint:testpackage // white-box: sizes a ramp by its stops

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/stretchr/testify/assert"
)

func abs64(v float64) float64 {
	if v < 0 {
		return -v
	}

	return v
}

// A ramp is as wide as its stops need: linear filtering between two
// texels draws the blend between two stops exactly, so a gradient of two
// stops at its ends is a ramp of two texels, whatever its length, and
// one of three evenly placed three; a stop at an odd place needs the
// texels that put it within half a fine texel of a texel's centre, and a
// hard stop the fine ramp of two texels a pixel.
func TestARampIsAsWideAsItsStopsNeed(t *testing.T) {
	fine := rampWidth(2560)
	assert.Equal(t, 5120, fine, "two texels a device pixel")

	two := placedStops(&computed.Gradient{Stops: stops(black, white)}, 1280)
	assert.Equal(t, 2, fittingWidth(two, 1280, fine), "two stops at the ends")

	three := placedStops(&computed.Gradient{Stops: stops(black, pct(50), red, pct(50), white)}, 1280)
	assert.Equal(t, fine, fittingWidth(three, 1280, fine), "a hard stop keeps the fine ramp")

	evenly := placedStops(&computed.Gradient{Stops: stops(black, red, white)}, 1280)
	assert.Equal(t, 3, fittingWidth(evenly, 1280, fine), "three stops evenly placed")

	odd := placedStops(&computed.Gradient{Stops: stops(black, red, pct(37.3), white)}, 1280)
	width := fittingWidth(odd, 1280, fine)
	assert.Equal(t, 127, width, "a stop at 37.3% is within half a fine texel of a texel's centre of 127")
	x := 0.373 * float64(width-1)
	assert.Less(t, abs64(x-47)/float64(width-1), 0.5/float64(fine-1), "placed as the fine ramp would, or better")

	p := &painter{scale: 2}
	tex, texels := p.rampOf(&computed.Gradient{Stops: stops(black, white)}, 1280, 1280, 1280)
	assert.Equal(t, float32(2), texels)
	assert.Equal(t, 2, tex.Image.Bounds().Dx(), "the ramp drawn is two texels")
}
