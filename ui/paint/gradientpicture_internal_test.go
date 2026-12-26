package paint

import (
	"image"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/twod"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stopsOf(cs ...color.Color) []computed.Stop {
	stops := make([]computed.Stop, len(cs))
	for i, c := range cs {
		stops[i] = computed.Stop{Color: c}
	}

	return stops
}

// A gradient drawn as a picture holds, at each pixel's centre, the colour
// the GPU reads of its ramp there, encoded: a linear one along its line,
// a radial one out from its centre, a conic one round it, a repeating
// one period after period.
func TestAGradientPictureHoldsTheColoursAlongItsLine(t *testing.T) {
	right := &computed.Gradient{Kind: computed.LinearGradient, Angle: 90, Stops: stopsOf(color.Black, color.White)}
	tex := gradientPicture(right, geom.V2(100, 10), 1)
	require.Equal(t, geom.V2(100, 10), tex.Size())
	assert.InDelta(t, 65, redAt(tex, 25, 5), 1, "a quarter along at the pixel's centre, encoded")
	assert.InDelta(t, 193, redAt(tex, 75, 5), 1, "three quarters")
	assert.InDelta(t, 1, redAt(tex, 0, 5), 1, "the first pixel's centre, half a pixel in")

	twice := gradientPicture(right, geom.V2(100, 10), 2)
	assert.Equal(t, geom.V2(200, 20), twice.Size(), "at two pixels a point")
	assert.InDelta(t, 64, redAt(twice, 50, 10), 1)

	middle := computed.BackgroundPosition{X: percent(50), Y: percent(50)}
	disc := &computed.Gradient{Kind: computed.RadialGradient, Circle: true, Size: computed.ClosestSide, At: middle,
		Stops: stopsOf(color.White, color.Black)}
	tex = gradientPicture(disc, geom.V2(100, 100), 1)
	assert.InDelta(t, 252, redAt(tex, 50, 50), 3, "the centre")
	assert.InDelta(t, 128, redAt(tex, 50, 25), 3, "half a radius up")
	assert.InDelta(t, 8, redAt(tex, 50, 1), 2, "a pixel and a half from the edge")

	sweep := &computed.Gradient{Kind: computed.ConicGradient, At: middle, Stops: stopsOf(color.Black, color.White)}
	tex = gradientPicture(sweep, geom.V2(100, 100), 1)
	assert.InDelta(t, 64, redAt(tex, 75, 50), 2, "a quarter turn")
	assert.InDelta(t, 128, redAt(tex, 50, 75), 2, "half a turn")
	assert.InDelta(t, 191, redAt(tex, 25, 50), 2, "three quarters")

	stripes := &computed.Gradient{Kind: computed.LinearGradient, Repeating: true, Angle: 90, Stops: []computed.Stop{
		{Color: color.Black, At: px(0), Placed: true},
		{Color: color.Black, At: px(10), Placed: true},
		{Color: color.White, At: px(10), Placed: true},
		{Color: color.White, At: px(20), Placed: true},
	}}
	tex = gradientPicture(stripes, geom.V2(100, 10), 1)
	for x, want := range map[int]uint8{5: 0, 15: 255, 25: 0, 35: 255, 95: 255} {
		assert.Equal(t, want, redAt(tex, x, 5), "at %d", x)
	}
}

// The same gradient at the same size is one picture, drawn once; another
// size or another gradient is another.
func TestAGradientPictureIsDrawnOnceASize(t *testing.T) {
	gradientPictures.Empty()
	g := &computed.Gradient{Kind: computed.LinearGradient, Angle: 180, Stops: stopsOf(color.Black, color.White)}

	a := gradientPicture(g, geom.V2(40, 20), 1)
	b := gradientPicture(g, geom.V2(40, 20), 1)
	c := gradientPicture(g, geom.V2(40, 21), 1)
	other := &computed.Gradient{Kind: computed.LinearGradient, Angle: 180, Stops: stopsOf(color.White, color.Black)}
	d := gradientPicture(other, geom.V2(40, 20), 1)

	assert.Same(t, a, b)
	assert.NotSame(t, a, c)
	assert.NotSame(t, a, d)
	stats := gradientPictures.Stats()
	assert.Equal(t, 3, stats.Entries)
	assert.Equal(t, uint64(1), stats.Hits)
}

// redAt is the red of tex's pixel at x, y, as its picture holds it.
func redAt(tex *twod.Texture, x, y int) uint8 {
	rgba, ok := tex.Image.(*image.RGBA)
	if !ok {
		panic("not a picture of RGBA pixels")
	}

	return rgba.RGBAAt(x, y).R
}

func percent(v float32) computed.Length {
	return computed.Length{Kind: computed.Fixed, Percent: v, IsPercent: true}
}

func px(v float32) computed.Length { return computed.Length{Kind: computed.Fixed, Px: v} }
