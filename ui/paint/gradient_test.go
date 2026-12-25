package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	imagecolor "image/color"
	"math"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/draw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stops(cs ...any) []computed.Stop {
	var out []computed.Stop
	for _, c := range cs {
		switch v := c.(type) {
		case color.Color:
			out = append(out, computed.Stop{Color: v})
		case computed.Length:
			out[len(out)-1].At, out[len(out)-1].Placed = v, true
		}
	}
	return out
}

func color8(r, g, b uint8) imagecolor.RGBA { return imagecolor.RGBA{R: r, G: g, B: b, A: 255} }

func pct(v float32) computed.Length {
	return computed.Length{Kind: computed.Fixed, Percent: v, IsPercent: true}
}
func pxl(v float32) computed.Length { return computed.Length{Kind: computed.Fixed, Px: v} }

func TestStopsArePlacedAsCSSPlacesThem(t *testing.T) {
	at := func(g *computed.Gradient, span float32) []float32 {
		var u []float32
		for _, s := range placedStops(g, span) {
			u = append(u, s.at)
		}
		return u
	}
	g := &computed.Gradient{Stops: stops(red, blue, white)}
	assert.Equal(t, []float32{0, 100, 200}, at(g, 200),
		"the first at the start, the last at the end, the middle one halfway")

	g = &computed.Gradient{Stops: stops(red, pct(50), blue, pxl(40), white)}
	assert.Equal(t, []float32{100, 100, 200}, at(g, 200), "a stop placed before another stands with it")

	g = &computed.Gradient{Stops: stops(red, pct(25), blue)}
	assert.Equal(t, []float32{50, 200}, at(g, 200), "a percentage is of the line")

	g = &computed.Gradient{Stops: stops(red, pxl(20), blue, white, black, pxl(80))}
	assert.Equal(t, []float32{20, 40, 60, 80}, at(g, 200), "unplaced stops share the room between placed ones")
}

// The ramp holds the gradient's colours from the start of its line to its
// end, a texel a pixel, blended in encoded sRGB as Chrome blends them.
func TestARampBlendsInEncodedSRGBAsChromeDoes(t *testing.T) {
	g := &computed.Gradient{Stops: stops(black, white)}
	ramp := drawRamp(placedStops(g, 120), 120, 121)
	img := ramp.Image
	assert.Equal(t, 121, img.Bounds().Dx())
	assert.True(t, ramp.Encoded(), "filtered as stored, in encoded sRGB")
	r, _, _, a := img.At(60, 0).RGBA()
	assert.InDelta(t, 128, r>>8, 1, "half way is encoded 0.5, as Chrome's, not linear light's 0.735")
	assert.Equal(t, uint32(0xffff), a)
	r, _, _, _ = img.At(0, 0).RGBA()
	assert.Equal(t, uint32(0), r, "the first texel is the start")
	r, _, _, _ = img.At(120, 0).RGBA()
	assert.Equal(t, uint32(0xffff), r, "the last the end")
}

// A hard stop turns from one texel to the next; a stop's alpha is
// premultiplied in the ramp.
func TestARampTurnsAtAHardStopWithinOneTexel(t *testing.T) {
	g := &computed.Gradient{Stops: stops(blue, pct(50), red, pct(50))}
	img := drawRamp(placedStops(g, 100), 100, 101).Image
	_, _, b, _ := img.At(49, 0).RGBA()
	assert.Equal(t, uint32(0xffff), b, "blue up to the stop")
	r, _, _, _ := img.At(51, 0).RGBA()
	assert.Equal(t, uint32(0xffff), r, "red past it")
	assert.Equal(t, 2, img.Bounds().Dy(), "a second row for the hard stops")
	assert.Equal(t, imagecolor.RGBA{A: 0xff}, img.At(50, 1), "the stop marked at the texel it stands on")
	assert.Equal(t, imagecolor.RGBA{}, img.At(49, 1), "and nowhere else")

	g = &computed.Gradient{Stops: stops(blue, pxl(20.5), red, pxl(20.5))}
	img = drawRamp(placedStops(g, 100), 100, 101).Image
	assert.Equal(t, imagecolor.RGBA{R: 0x80, A: 0xff}, img.At(20, 1), "half way to the next texel")
	assert.Equal(t, color8(0, 0, 255), img.At(20, 0))
	assert.Equal(t, color8(255, 0, 0), img.At(21, 0))

	g = &computed.Gradient{Stops: stops(blue, pct(20), red, pct(40), red, pct(40), blue, pct(100), red, pct(100))}
	img = drawRamp(placedStops(g, 100), 100, 101).Image
	assert.Equal(t, 1, img.Bounds().Dy(), "no turn, smooth, one colour twice or at the end: the colours alone")

	gone := color.Color{R: 1, A: 0}
	g = &computed.Gradient{Stops: stops(red, gone)}
	img = drawRamp(placedStops(g, 100), 100, 101).Image
	r, _, _, a := img.At(50, 0).RGBA()
	assert.InDelta(t, 128, a>>8, 1)
	assert.InDelta(t, 128, r>>8, 1, "red at half alpha, premultiplied")
}

// Ramps are shared by their stops, placed on a unit line, and their
// width, so a gradient drawn again reads the texture the GPU holds.
func TestRampsAreSharedByTheirStopsAndWidth(t *testing.T) {
	g := &computed.Gradient{Stops: stops(red, blue)}
	a := ramps.ramp(placedStops(g, 100), 100, 64)
	b := ramps.ramp(placedStops(g, 200), 200, 64)
	require.Same(t, a, b, "the same stops on a line twice as long: the same ramp")
	c := ramps.ramp(placedStops(g, 100), 100, 128)
	assert.NotSame(t, a, c, "another width is another ramp")
	g = &computed.Gradient{Stops: stops(red, pct(50), blue)}
	d := ramps.ramp(placedStops(g, 100), 100, 64)
	assert.NotSame(t, a, d, "other stops too")

	assert.Equal(t, 2, rampWidth(0.5), "two texels at least")
	assert.Equal(t, 600, rampWidth(299.6), "two texels a pixel")
	assert.Equal(t, maxRampWidth, rampWidth(1e6), "up to the cap")
}

func TestACornersLineIsSquareToTheOtherDiagonal(t *testing.T) {
	area := geom.Rect{W: 200, H: 100}
	d := lineDirection(&computed.Gradient{Corner: [2]int8{1, -1}}, area)
	diagonal := geom.V2(200, 100)
	assert.InDelta(t, 0, d.Dot(diagonal), 1e-3, "the 50% line runs through the corners beside")
	assert.Positive(t, d.X)
	assert.Negative(t, d.Y)
	d = lineDirection(&computed.Gradient{Angle: 90}, area)
	assert.InDelta(t, 1, d.X, 1e-6)
}

func TestAGradientFillsItsRoundedPaddingBoxAndNothingOutside(t *testing.T) {
	r := newRecorder()
	p := &painter{s: r, base: geom.Identity2D(), scale: 2}
	area := geom.Rect{X: 10, Y: 20, W: 100, H: 60}
	p.gradient(area, radii{12, 12, 12, 12}, &computed.Gradient{Angle: 90, Stops: stops(red, blue)}, 0.5)
	require.Len(t, r.ops, 3)
	clip := r.ops[0]
	assert.Equal(t, "push-round", clip.Kind, "the box's curve clips the quad, anti-aliased")
	assert.Equal(t, area, clip.Rect)
	assert.Equal(t, [4]float32{12, 12, 12, 12}, clip.Radii)
	assert.Equal(t, "pop", r.ops[2].Kind)
	o := r.ops[1]
	assert.Equal(t, "gradient", o.Kind, "one quad")
	assert.Equal(t, area, o.Rect, "spanning the box")
	assert.Equal(t, draw.KindGradientLinear, o.GradientKind)
	assert.InDelta(t, 0.5, o.Color.A, 1e-6, "faded by the alpha")
	along := func(u, v float32) float32 { return u*o.Shape.X + v*o.Shape.Y }
	assert.InDelta(t, 0, along(o.UVs[0], o.UVs[1]), 1e-6, "the left edge is the start of the line")
	assert.InDelta(t, 1, along(o.UVs[2], o.UVs[3]), 1e-6, "the right edge its end")
	assert.Equal(t, float32(2), o.Extra, "two stops at the ends: two texels, whatever the line")
	require.NotNil(t, o.Tex)
	assert.Equal(t, 2, o.Tex.Image.Bounds().Dx())
}

// A radial gradient is one quad round its centre, its line the
// horizontal radius out to the farthest corner; a conic one a quad round
// its centre turning from its angle.
func TestRadialAndConicGradientsAreOneQuadRoundTheirCentre(t *testing.T) {
	r := newRecorder()
	p := &painter{s: r, base: geom.Identity2D(), scale: 1}
	area := geom.Rect{X: 10, Y: 20, W: 100, H: 60}
	centre := computed.BackgroundPosition{X: pct(50), Y: pct(50)}
	p.gradient(area, radii{}, &computed.Gradient{Kind: computed.RadialGradient, At: centre, Circle: true,
		Size: computed.ClosestSide, Stops: stops(red, blue)}, 1)
	require.Len(t, r.ops, 3)
	assert.Equal(t, "push", r.ops[0].Kind, "the box clips the quad")
	o := r.ops[1]
	assert.Equal(t, "gradient", o.Kind)
	assert.Equal(t, draw.KindGradientRadial, o.GradientKind)
	assert.Equal(t, grow(area, 1), o.Rect, "a point past the box, for a turned clip to smooth its edges")
	assert.Equal(t, [4]float32{-51, -31, 51, 31}, o.UVs, "the corners round the centre")
	assert.InDelta(t, 1.0/30, o.Shape.X, 1e-6, "the circle's radius is the closest side")
	assert.InDelta(t, 1.0/30, o.Shape.Y, 1e-6)
	reach := float32(math.Hypot(50, 30)) / 30
	assert.InDelta(t, 1/reach, o.Shape.Z, 1e-6, "the ramp reaches the farthest corner")
	assert.Equal(t, float32(28), o.Extra,
		"the last stop, at the radius of the reach, within half a fine texel of a texel's centre of 28")

	r = newRecorder()
	p = &painter{s: r, base: geom.Identity2D(), scale: 1}
	p.gradient(area, radii{}, &computed.Gradient{Kind: computed.ConicGradient, At: centre, Angle: 90,
		Stops: stops(red, blue)}, 1)
	require.Len(t, r.ops, 3)
	o = r.ops[1]
	assert.Equal(t, draw.KindGradientConic, o.GradientKind)
	assert.Equal(t, [4]float32{-51, -31, 51, 31}, o.UVs)
	assert.InDelta(t, math.Pi/2, o.Shape.X, 1e-6, "the from angle in radians")
	assert.Equal(t, float32(2), o.Extra, "two stops at the ends of the turn: two texels")
}

func TestATurnedGradientReachesPastItsBoxForItsClipToCut(t *testing.T) {
	turn := geom.Transform2DFrom(geom.V2(50, 50), 0.5, 0, geom.V2(1, 1))
	area := geom.Rect{X: 10, Y: 20, W: 100, H: 60}
	past := geom.Rect{X: 9, Y: 19, W: 102, H: 62}
	g := &computed.Gradient{Angle: 90, Stops: stops(red, blue)}

	r := newRecorder()
	r.xf = turn
	(&painter{s: r, base: geom.Identity2D()}).gradient(area, radii{}, g, 1)
	require.Len(t, r.ops, 3)
	assert.Equal(t, "push", r.ops[0].Kind, "its box clips it, turned with it")
	assert.Equal(t, area, r.ops[0].Rect)
	assert.Equal(t, past, r.ops[1].Rect, "the quad reaches a point past the box")
	assert.Equal(t, area, r.ops[1].Clip)
	assert.Equal(t, "gradient", r.ops[1].Kind)

	r = newRecorder()
	r.xf = turn
	(&painter{s: r, base: geom.Identity2D()}).gradient(area, radii{8, 8, 8, 8}, g, 1)
	assert.Equal(t, "push-round", r.ops[0].Kind, "rounded, its curve clips it alone")
	assert.Equal(t, past, r.ops[1].Rect)

	r = newRecorder()
	(&painter{s: r, base: geom.Identity2D()}).gradient(area, radii{}, g, 1)
	require.Len(t, r.ops, 1, "upright, it needs no clip")
	assert.Equal(t, area, r.ops[0].Rect, "and spans its box alone")
}

func TestTurnedGradientTilesMeetEdgeToEdgeAndReachPastTheirViewsClip(t *testing.T) {
	r := newRecorder()
	r.xf = geom.Transform2DFrom(geom.Vec2{}, 0.5, 0, geom.V2(1, 1))
	area := geom.Rect{W: 40, H: 20}
	l := computed.BackgroundLayer{
		Image: computed.Image{Gradient: &computed.Gradient{Angle: 90, Stops: stops(red, blue)}},
		Size:  sized(computed.Px(20), computed.Px(20)),
	}
	st := computed.Initial()
	(&painter{s: r, base: geom.Identity2D()}).backgroundImage(area, area, radii{}, &l, st, 1)
	tiles := r.of("gradient")
	require.Len(t, tiles, 12, "a row and a column of tiles past each side, for the clip to smooth its edges")
	assert.Equal(t, geom.Rect{X: -20, Y: -20, W: 20, H: 20}, tiles[0].Rect, "each tile spans itself alone")
	assert.Equal(t, geom.Rect{W: 20, H: 20}, tiles[5].Rect)
	assert.Equal(t, geom.Rect{X: 20, W: 20, H: 20}, tiles[6].Rect)
	for _, tile := range tiles {
		assert.Equal(t, area, tile.Clip, "cut by the view's clip")
	}

	r = newRecorder()
	(&painter{s: r, base: geom.Identity2D()}).backgroundImage(area, area, radii{}, &l, st, 1)
	assert.Len(t, r.of("gradient"), 2, "upright, the tiles cover the view alone")
}
