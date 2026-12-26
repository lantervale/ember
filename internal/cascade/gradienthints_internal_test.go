package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

func TestAHintBendsTheMixBetweenTwoStops(t *testing.T) {
	t.Parallel()
	red := values.Colour{Space: values.SRGB, Ch: [3]float64{1, 0, 0}, Alpha: 1}
	blue := values.Colour{Space: values.SRGB, Ch: [3]float64{0, 0, 1}, Alpha: 1}
	stops := []computed.Stop{
		{Color: red.Linear(), At: percentLength(0), Placed: true},
		{At: percentLength(25), Placed: true, Hint: true},
		{Color: blue.Linear(), At: percentLength(100), Placed: true},
	}
	written := []values.Colour{red, {}, blue}
	method := &values.Interpolation{Space: values.SpaceOklab}

	mixed := mixedStops(stops, written, method, false)

	require.Greater(t, len(mixed), 3, "the line is cut into mixed stops")
	for _, stop := range mixed {
		assert.False(t, stop.Hint, "the hints are gone once mixed")
	}
	halfway := values.MixPair(red, blue, 0.5, values.Oklab, 0).Linear()
	var atTheHint computed.Stop
	for _, stop := range mixed {
		if stop.At.Percent == 25 {
			atTheHint = stop
		}
	}
	require.True(t, atTheHint.Placed, "a cut falls on the hint")
	assert.InDelta(t, halfway.R, atTheHint.Color.R, 1e-3, "where the hint stands, the blend is halfway")
	assert.InDelta(t, halfway.B, atTheHint.Color.B, 1e-3)

	kept := mixedStops(stops, written, nil, true)
	assert.Equal(t, stops, kept, "legacy colours in sRGB keep their hints for the paint")
}

func TestHintsAreKeptByTheStopTheyFollow(t *testing.T) {
	t.Parallel()
	stops := []computed.Stop{
		{At: percentLength(0), Placed: true},
		{At: percentLength(10), Placed: true, Hint: true},
		{At: percentLength(20), Placed: true, Hint: true},
		{At: percentLength(50), Placed: true},
		{At: percentLength(100), Placed: true},
	}
	written := make([]values.Colour, len(stops))

	colours, _, hints := withoutHints(stops, written)

	assert.Len(t, colours, 3)
	assert.Equal(t, map[int]computed.Length{0: percentLength(20)}, hints, "the last of two hints between the same stops")
	assert.InDelta(t, 0.5, hintedWay(hints, 0, colours[0].At, colours[1].At, 0.4), 1e-6,
		"halfway at the hint, 40% of the way")
	assert.InDelta(t, 0.3, hintedWay(hints, 1, colours[1].At, colours[2].At, 0.3), 1e-6, "no hint, the way as it is")

	inPixels := map[int]computed.Length{0: computed.Px(30)}
	assert.InDelta(t, 0.4, hintedWay(inPixels, 0, colours[0].At, colours[1].At, 0.4), 1e-6,
		"a hint in another unit than its stops bends nothing: where it stands waits for the box")
}
