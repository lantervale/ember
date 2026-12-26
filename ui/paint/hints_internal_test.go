package paint

import (
	imagecolor "image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// A transition hint bends the blend between the two stops round it: at the
// hint the colour is halfway, and the hint is no stop of the ramp's hard
// stops and tells its ramp from the one without it.
func TestAHintBendsTheRampBetweenTwoStops(t *testing.T) {
	plain := []computed.Stop{
		{Color: red, At: pct(0), Placed: true},
		{Color: blue, At: pct(100), Placed: true},
	}
	hinted := []computed.Stop{
		{Color: red, At: pct(0), Placed: true},
		{At: pct(25), Placed: true, Hint: true},
		{Color: blue, At: pct(100), Placed: true},
	}
	even := placedStops(&computed.Gradient{Stops: plain}, 100)
	bent := placedStops(&computed.Gradient{Stops: hinted}, 100)

	assert.Equal(t, mix(even[0].rgba, even[1].rgba, 0.5), colourAt(even, 50), "no hint, even")
	assert.InDelta(t, mix(even[0].rgba, even[1].rgba, 0.5)[0], colourAt(bent, 25)[0], 1e-5, "halfway at the hint")
	assert.InDelta(t, mix(even[0].rgba, even[1].rgba, 0.5)[2], colourAt(bent, 25)[2], 1e-5)
	assert.Greater(t, colourAt(bent, 50)[2], colourAt(even, 50)[2], "past an early hint the second colour leads")
	assert.Equal(t, even[0].rgba, colourAt(bent, 0), "the first colour at the start")
	assert.Equal(t, even[1].rgba, colourAt(bent, 100), "the second at the end")

	assert.Empty(t, hardStops(colourStops(bent), 200), "a hint is no hard stop")
	assert.NotEqual(t, rampKeyOf(even, 100, 200), rampKeyOf(bent, 100, 200), "the hinted ramp is another ramp")

	ramp := drawRamp(bent, 100, 200)
	img := ramp.Image
	middle, isRGBA := img.At(50, 0).(imagecolor.RGBA)
	require.True(t, isRGBA)
	assert.Equal(t, uint8(255), middle.A, "the ramp is opaque at the hint: it is no colour of its own")
	assert.Greater(t, middle.B, middle.R, "past an early hint the ramp is mostly the second colour")
	assert.Equal(t, 1, img.Bounds().Dy(), "no hard stops row")
}
