package paint

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// texel is an opaque colour as a ramp holds it.
func texel(r, g, b float32) [4]float32 { return [4]float32{r, g, b, 1} }

// A repeating gradient's ramp is one period of its stops from the start
// of its line: stops from 0, the period as written, nothing to come
// round.
func TestAPeriodStartingAtTheLinesStartIsTheStopsThemselves(t *testing.T) {
	window := periodWindow([]placed{{at: 0, rgba: texel(1, 0, 0)}, {at: 20, rgba: texel(0, 0, 1)}})

	assert.Equal(t, []placed{{at: 0, rgba: texel(1, 0, 0)}, {at: 20, rgba: texel(0, 0, 1)}}, window)
}

// Stops starting past the line's start come round: the last colour meets
// the first at the seam, a hard stop, and the window's two edges hold
// the colour the cut blend has there, so the colour at any place of the
// window is the repeating gradient's own.
func TestAPeriodStartingLaterComesRoundAtItsSeam(t *testing.T) {
	line := []placed{{at: 10, rgba: texel(1, 0, 0)}, {at: 30, rgba: texel(0, 0, 1)}}
	window := periodWindow(line)

	middle := mix(texel(1, 0, 0), texel(0, 0, 1), 0.5)
	require.Equal(t, []placed{
		{at: 0, rgba: middle},
		{at: 10, rgba: texel(0, 0, 1)},
		{at: 10, rgba: texel(1, 0, 0)},
		{at: 20, rgba: middle},
	}, window)
	assert.Equal(t, colourAt(line, 15), colourAt(window, 15), "within the first period")
	assert.Equal(t, colourAt(line, 25), colourAt(window, 5), "the next period, come round")
	past := colourAt(window, 10.01)
	assert.InDeltaSlice(t, []float32{1, 0, 0, 1}, past[:], 0.001, "past the seam, the first colour again")
	before := colourAt(window, 9.99)
	assert.InDeltaSlice(t, []float32{0, 0, 1, 1}, before[:], 0.001, "just before it, the last")
}

// A stop past the window's end comes round to its start, keeping its
// place in the period; a hard stop of the gradient stays one.
func TestStopsPastTheWindowComeRoundInOrder(t *testing.T) {
	line := []placed{
		{at: 5, rgba: texel(1, 0, 0)},
		{at: 15, rgba: texel(1, 0, 0)},
		{at: 15, rgba: texel(0, 0, 1)},
		{at: 25, rgba: texel(0, 1, 0)},
	}
	window := periodWindow(line)

	assert.Equal(t, []placed{
		{at: 0, rgba: colourAt(line, 20)},
		{at: 5, rgba: texel(0, 1, 0)},
		{at: 5, rgba: texel(1, 0, 0)},
		{at: 15, rgba: texel(1, 0, 0)},
		{at: 15, rgba: texel(0, 0, 1)},
		{at: 20, rgba: colourAt(line, 20)},
	}, window)
	for _, u := range []float32{0, 2.5, 5.01, 7, 14.9, 15.01, 17, 19.9} {
		onLine := 5 + float32(math.Mod(float64(u)+15, 20))
		want, got := colourAt(line, onLine), colourAt(window, u)
		assert.InDeltaSlice(t, want[:], got[:], 0.001, "at %v", u)
	}
}

// A transition hint stays with its two stops when they come round
// together; one whose stops the cut parts is left out.
func TestAHintCutByTheWindowIsLeftOut(t *testing.T) {
	kept := periodWindow([]placed{{at: 0, rgba: texel(1, 0, 0)}, {at: 5, hint: true}, {at: 20, rgba: texel(0, 0, 1)}})
	assert.Equal(t, []placed{{at: 0, rgba: texel(1, 0, 0)}, {at: 5, hint: true}, {at: 20, rgba: texel(0, 0, 1)}}, kept)

	cut := periodWindow([]placed{{at: 10, rgba: texel(1, 0, 0)}, {at: 25, hint: true}, {at: 30, rgba: texel(0, 0, 1)}})
	for _, s := range cut {
		assert.False(t, s.hint, "the hint between 10 and 30 straddles the cut at 20")
	}
}

// A cut falling on a hard stop takes the colour past it: offset stripes
// stay stripes, white where white stands (css-values, #1391).
func TestACutOnAHardStopTakesTheColourPastIt(t *testing.T) {
	line := []placed{
		{at: 20, rgba: texel(0, 0, 0)},
		{at: 40, rgba: texel(0, 0, 0)},
		{at: 40, rgba: texel(1, 1, 1)},
		{at: 60, rgba: texel(1, 1, 1)},
	}
	window := periodWindow(line)

	assert.Equal(t, []placed{
		{at: 0, rgba: texel(1, 1, 1)},
		{at: 20, rgba: texel(1, 1, 1)},
		{at: 20, rgba: texel(0, 0, 0)},
		{at: 40, rgba: texel(0, 0, 0)},
		{at: 40, rgba: texel(1, 1, 1)},
	}, window)
	for _, u := range []float32{1, 10, 19.9} {
		assert.Equal(t, texel(1, 1, 1), colourAt(window, u), "white before the seam at %v", u)
	}
	for _, u := range []float32{20.1, 30, 39.9} {
		assert.Equal(t, texel(0, 0, 0), colourAt(window, u), "black past it at %v", u)
	}
}

// Stops at one place repeat nothing: the window is the last one's
// colour, as Chrome 158 fills it (the specification says the mean).
func TestAPeriodOfNothingIsTheLastColour(t *testing.T) {
	window := periodWindow([]placed{{at: 10, rgba: texel(1, 0, 0)}, {at: 10, rgba: texel(0, 0, 1)}})

	assert.Equal(t, []placed{{at: 0, rgba: texel(0, 0, 1)}}, window)
}
