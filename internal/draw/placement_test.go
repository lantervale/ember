package draw //nolint:testpackage // white-box: reaches draw's unexported state

import (
	"math"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/fontfile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

// quads are the glyph quads drawn on c: each one's rectangle and atlas
// UVs, in drawing order.
func quads(c *List) ([]geom.Rect, []geom.Vec4) {
	var rects []geom.Rect
	var uvs []geom.Vec4
	for i := 0; i+3 < len(c.Vertices); i += 4 {
		v := c.Vertices[i : i+4]
		if Kind(v[0].Shape.X) != KindText {
			continue
		}
		rects = append(
			rects,
			geom.Rect{X: v[0].Pos.X, Y: v[0].Pos.Y, W: v[2].Pos.X - v[0].Pos.X, H: v[2].Pos.Y - v[0].Pos.Y},
		)
		uvs = append(uvs, geom.Vec4{X: v[0].UV.X, Y: v[0].UV.Y, Z: v[2].UV.X, W: v[2].UV.Y})
	}
	return rects, uvs
}

// unrounded is the advance of r at px points as the font has it, with no
// rounding: what layout measures with.
func unrounded(t *testing.T, r rune, px float64) float32 {
	f, err := fontfile.Parse(goregular.TTF)
	require.NoError(t, err)
	face, err := opentype.NewFace(f.Font, &opentype.FaceOptions{Size: px * 64, DPI: 72, Hinting: font.HintingNone})
	require.NoError(t, err)
	adv, ok := face.GlyphAdvance(r)
	require.True(t, ok)
	return float32(adv) / 64 / 64
}

func TestAdvancesAreTheFontsUnrounded(t *testing.T) {
	a := unrounded(t, 'i', 13)
	require.NotEqual(t, float32(math.Round(float64(a*2))/2), a, "a width that rounding to half points would change")
	assert.InDelta(t, a, Regular.Size(13).Measure("i").X, 1e-3)
	assert.InDelta(t, 10*a, Regular.Size(13).Measure("iiiiiiiiii").X, 1e-3, "so a run never drifts")
}

func TestGlyphQuadsSitOnWholeDevicePixels(t *testing.T) {
	var c List
	c.Text(geom.V2(0.3, 0.1), "Handgloves", Style{Size: 13})
	rects, _ := quads(&c)
	require.NotEmpty(t, rects)
	for _, r := range rects {
		assert.InDelta(
			t,
			math.Round(float64(r.X*oversample)),
			r.X*oversample,
			1e-3,
			"drawn 1:1, never blurred across pixels",
		)
		assert.InDelta(t, math.Round(float64(r.Y*oversample)), r.Y*oversample, 1e-3)
	}
}

func TestASubpixelOriginRastersTheGlyphAtThatPhase(t *testing.T) {
	at := func(x float32) (geom.Rect, geom.Vec4) {
		var c List
		c.Text(geom.V2(x, 0), "l", Style{Size: 16})
		r, uv := quads(&c)
		require.Len(t, r, 1)
		return r[0], uv[0]
	}
	r0, uv0 := at(0)
	rq, uvq := at(0.25)
	r1, uv1 := at(0.5)
	assert.NotEqual(t, uv0, uvq, "half a device pixel along: its own raster")
	assert.Equal(t, uv0, uv1, "a whole device pixel along: the same raster")
	assert.InDelta(t, r0.X+0.5, r1.X, 1e-4, "moved by that pixel")
	assert.True(t, rq.X == r0.X || rq.X == r1.X, "the phase is in the raster, the quad stays on the grid")
}

// Chrome 158 draws a letter anew each time it passes the middle between two quarters of a
// screen's pixel: moved by a 128th of a point at a time, a letter changes at these steps.
func TestAGlyphStandsAtTheNearestQuarterOfAScreensPixelAsInChrome(t *testing.T) {
	const steps = 128
	drawn := func(step int, density float32) (geom.Rect, geom.Vec4) {
		var c List
		at := geom.V2(10+float32(step)/steps, 20)
		c.Text(at, "l", Style{Size: 16, Baseline: true, Density: density})
		rects, uvs := quads(&c)

		return rects[0], uvs[0]
	}

	for density, want := range map[float32][]int{
		1: {16, 48, 80, 112},
		2: {8, 24, 40, 56, 72, 88, 104, 120},
	} {
		var changes []int
		rect, uv := drawn(0, density)
		for step := 1; step <= steps; step++ {
			nextRect, nextUV := drawn(step, density)
			if nextRect != rect || nextUV != uv {
				changes = append(changes, step)
			}
			rect, uv = nextRect, nextUV
		}

		assert.Equal(t, want, changes, "%v pixels a point", density)
	}
}

func TestABaselineStyleTakesTheOriginAsTheBaseline(t *testing.T) {
	var c List
	c.Text(geom.V2(0, 20), "x", Style{Size: 16, Baseline: true})
	r, _ := quads(&c)
	require.Len(t, r, 1)
	assert.InDelta(t, 20, r[0].Y+r[0].H, 0.5, "x stands on the baseline")

	var top List
	top.Text(geom.V2(0, 20), "x", Style{Size: 16})
	rt, _ := quads(&top)
	assert.InDelta(t, r[0].Y+Regular.Size(16).Ascent(), rt[0].Y, 0.5, "without it, the origin is the line's top")
}

func TestTheBaselineSnapsToTheDeviceGrid(t *testing.T) {
	var c, d List
	c.Text(geom.V2(0, 20.2), "x", Style{Size: 16, Baseline: true})
	d.Text(geom.V2(0, 20), "x", Style{Size: 16, Baseline: true})
	rc, _ := quads(&c)
	rd, _ := quads(&d)
	assert.Equal(t, rd[0].Y, rc[0].Y, "20.2 rounds to the nearest device pixel, 20")
}

func TestAFontWithoutLayoutTablesIsNotShaped(t *testing.T) {
	f := Regular.Size(16)
	assert.Empty(t, f.shapedRuns, "Go has no kern, GSUB or GPOS: nothing to shape")
	assert.InDelta(t, f.Measure("A").X+f.Measure("V").X, f.Measure("AV").X, 1e-4)
}

func TestTextOfAFractionalSizeKeepsItsOwnAdvances(t *testing.T) {
	const text = "A demonstration of what can be accomplished through"
	for _, size := range []float32{13.44, 13.5, 10.5625} {
		want := unrounded(t, 'i', float64(size))
		assert.InDelta(t, 10*want, Style{Size: size}.Measure("iiiiiiiiii").X, 1e-2, "%v points measured", size)
		var whole, c List
		whole.Text(geom.Vec2{}, text+" i", Style{Size: float32(math.Round(float64(size)))})
		c.Text(geom.Vec2{}, text+" i", Style{Size: size})
		rw, _ := quads(&whole)
		rects, _ := quads(&c)
		require.Len(t, rects, len(rw))
		last, lastWhole := rects[len(rects)-1], rw[len(rw)-1]
		ratio := size / float32(math.Round(float64(size)))
		assert.InDelta(t, lastWhole.X*ratio, last.X, 0.5, "%v points: the last letter where its own size puts it", size)
		assert.InDelta(t, lastWhole.H*ratio, last.H, 1.0/oversample, "and as tall as its size, to an atlas pixel")
	}
}

func TestTextOfAFractionalSizeIsDrawnAtItsSizeUnderAScale(t *testing.T) {
	var c List
	c.SetTransform(geom.Transform2D{X: geom.V2(2, 0), Y: geom.V2(0, 2)})
	c.Text(geom.Vec2{}, "iiiiiiiiiii", Style{Size: 13.44})
	rects, _ := quads(&c)
	require.Len(t, rects, 11)
	assert.InDelta(t, 2*10*unrounded(t, 'i', 13.44), rects[10].X-rects[0].X, 0.51, "ten advances of 13.44 points")
	assert.Equal(t, float32(26.875), c.Batches[len(c.Batches)-1].Atlas.size,
		"rasterized at the size a face keeps nearest what the screen shows, 26.88")
}

func TestTextOfAFractionalSizeIsRasterizedAtItsOwnSize(t *testing.T) {
	for _, size := range []float32{13.44, 13.333333, 10.5625} {
		var c List
		c.Text(geom.V2(0.3, 0.1), "Handgloves", Style{Size: size})
		atlas := c.Batches[len(c.Batches)-1].Atlas
		assert.InDelta(t, size, atlas.size, 0.5/sizeSteps, "%v points: glyphs of that size, not %v's scaled", size,
			math.Round(float64(size)))
		rects, _ := quads(&c)
		require.NotEmpty(t, rects)
		g := atlas.glyph('H')
		assert.InDelta(t, g.size.Y*size/atlas.size, rects[0].H, 1e-4)
		assert.InDelta(t, g.size.Y, rects[0].H, 0.02, "drawn within a hair of 1:1")
	}
	assert.Same(t, Regular.Size(13.44), Regular.Size(13.45), "sizes a sixteenth of a point apart share a font")
}

func TestASpaceTheFaceLacksTakesTheRoomChromeGivesIt(t *testing.T) {
	f := Regular.Size(16)
	x := f.Measure("x").X
	assert.InDelta(t, 2*x+16, f.Measure("x x").X, 1e-3, "an em space, an em")
	assert.InDelta(t, 2*x+3.2, f.Measure("x x").X, 1e-3, "a thin space, a fifth of one")
	assert.InDelta(t, 2*x+f.Measure(" ").X/2, f.Measure("x x").X, 1e-3, "a narrow one, half a space")
	var c List
	c.Text(geom.Vec2{}, "  ", Style{Size: 16})
	rects, _ := quads(&c)
	assert.Empty(t, rects, "and draws nothing, where a '?' stood")
}

func TestAFormatCharacterTheFaceLacksDrawsAsNothingInNoRoom(t *testing.T) {
	f := Regular.Size(16)
	x := f.Measure("ab").X
	for _, r := range []rune{0x202e, 0x202c, 0x2067, 0x2069, 0x200e, 0x2060} {
		assert.InDelta(t, x, f.Measure("a"+string(r)+"b").X, 1e-3, "U+%04X takes no room", r)
		var c List
		c.Text(geom.Vec2{}, string(r), Style{Size: 16})
		rects, _ := quads(&c)
		assert.Empty(t, rects, "U+%04X draws nothing, where a '?' stood", r)
	}
}

// turnedQuad is the one glyph quad of "l" drawn on a line turned a
// quarter clockwise, as a vertical-rl line is, its frame's origin at
// origin on the page: the quad's left and right edges on the page, and
// its atlas UVs.
func turnedQuad(t *testing.T, origin geom.Vec2) (float32, float32, geom.Vec4) {
	t.Helper()
	var c List
	c.SetTransform(geom.Transform2D{X: geom.V2(0, 1), Y: geom.V2(-1, 0), Origin: origin})
	c.Text(geom.V2(0, 0), "l", Style{Size: 16, Baseline: true})
	require.Len(t, c.Vertices, 4)

	left, right := c.Vertices[0].Pos.X, c.Vertices[0].Pos.X
	for _, v := range c.Vertices[1:] {
		left = min(left, v.Pos.X)
		right = max(right, v.Pos.X)
	}
	_, uvs := quads(&c)

	return left, right, uvs[0]
}

func TestATurnedGlyphSitsOnTheDeviceGridAcrossItsLine(t *testing.T) {
	for _, x := range []float32{100, 100.3, 100.125, 217.4} {
		left, right, _ := turnedQuad(t, geom.V2(x, 20))

		assert.InDelta(t, math.Round(float64(left*oversample)), left*oversample, 1e-3, "left at %v", x)
		assert.InDelta(t, math.Round(float64(right*oversample)), right*oversample, 1e-3, "right at %v", x)
	}
}

func TestATurnedGlyphIsRasterizedAtThePhaseAcrossItsLine(t *testing.T) {
	left0, _, uv0 := turnedQuad(t, geom.V2(100, 20))
	leftq, _, uvq := turnedQuad(t, geom.V2(100.125, 20))
	left1, _, uv1 := turnedQuad(t, geom.V2(100.5, 20))

	assert.NotEqual(t, uv0, uvq, "a quarter of an atlas pixel across: its own raster")
	assert.Equal(t, uv0, uv1, "a whole device pixel across: the same raster")
	assert.InDelta(t, left0+0.5, left1, 1e-4, "moved by that pixel")
	assert.True(t, leftq == left0 || leftq == left1, "the phase is in the raster, the quad stays on the grid")
}

// onGrid holds v, a position in the window's points (the vertices' space,
// c's transform applied), to the glyphs' grid of oversample cells a point.
func onGrid(t *testing.T, v float32, what string) {
	t.Helper()
	cells := float64(v) * oversample
	assert.InDelta(t, math.Round(cells), cells, 1e-3, what)
}

func TestGlyphsDrawnOneToOneUnderAScaleSitOnTheWindowsGrid(t *testing.T) {
	// 13 points at 1.5 is 19.5, a size the face keeps: the font is drawn 1:1
	var c List
	c.SetTransform(geom.Transform2D{X: geom.V2(1.5, 0), Y: geom.V2(0, 1.5)})
	c.Text(geom.V2(10.3, 20.1), "Handgloves", Style{Size: 13})
	rects, _ := quads(&c)
	require.NotEmpty(t, rects)
	for _, r := range rects {
		onGrid(t, r.X, "the quad's left, in the window")
		onGrid(t, r.Y, "and its top")
	}
}

func TestGlyphsUnderATranslationSitOnTheWindowsGrid(t *testing.T) {
	var c List
	c.SetTransform(geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: geom.V2(0.3, 0.1)})
	c.Text(geom.V2(10, 20), "Handgloves", Style{Size: 13})
	rects, _ := quads(&c)
	require.NotEmpty(t, rects)
	for _, r := range rects {
		onGrid(t, r.X, "the quad's left, in the window, whatever the frame's origin")
		onGrid(t, r.Y, "and its top")
	}
}

func TestTextMovedByAGridCellIsDrawnTheSameUnderAScale(t *testing.T) {
	for _, scale := range []float32{0.75, 1.3, 1.5} {
		at := func(x float32) ([]geom.Rect, []geom.Vec4) {
			var c List
			c.SetTransform(geom.Transform2D{X: geom.V2(scale, 0), Y: geom.V2(0, scale)})
			c.Text(geom.V2(x, 20.1), "Handgloves", Style{Size: 13})
			return quads(&c)
		}
		// a cell of the window's grid is half a point of it: so much less of the list's at the scale
		const cell = 1.0 / oversample
		r0, uv0 := at(10.3)
		r1, uv1 := at(10.3 + cell/scale)
		require.Len(t, r1, len(r0))
		assert.Equal(t, uv0, uv1, "scale %v: the same rasters, as a frame placed by whole pixels needs", scale)
		for i := range r0 {
			assert.InDelta(t, r0[i].X+cell, r1[i].X, 1e-3, "scale %v: glyph %d moved by the cell", scale, i)
			assert.InDelta(t, r0[i].Y, r1[i].Y, 1e-5, "scale %v: glyph %d on its line", scale, i)
		}
	}
}

func TestAKeptTextPlacedByWholePixelsIsDrawnAsAFreshTextThere(t *testing.T) {
	// a frame whose origin lies off the pixel, as a scrolled page's does, with
	// a baseline on the edge between two cells of the glyphs' grid: the exact
	// case a float's noise decides either way
	frame := geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: geom.V2(0.3, 0.1)}
	style := Style{Size: 13}
	var measure List
	measure.SetTransform(frame)
	on := measure.lineGrid(oversample, geom.Vec2{})
	top := (60.5+float32(on.across))/oversample - style.Font().ascent

	var recording List
	recording.SetTransform(frame)
	m := recording.Mark()
	recording.Text(geom.V2(10, top), "Handgloves", style)
	kept := &Recording{}
	require.True(t, recording.Record(m, kept))

	for scroll := 1; scroll <= 64; scroll++ {
		var placed List
		placed.SetTransform(frame)
		require.True(t, placed.ReplayAt(kept, Placement{Offset: geom.V2(0, -float32(scroll))}))
		got, gotUV := quads(placed.Flat())

		var fresh List
		fresh.SetTransform(frame)
		fresh.Text(geom.V2(10, top-float32(scroll)), "Handgloves", style)
		want, wantUV := quads(&fresh)

		require.Len(t, got, len(want))
		assert.Equal(t, wantUV, gotUV, "scroll %d: the same rasters", scroll)
		for i := range want {
			onGrid(t, want[i].Y, "the fresh glyph's top, on the window's grid")
			assert.InDelta(t, want[i].X, got[i].X, 1e-3, "scroll %d: glyph %d placed where a fresh one is", scroll, i)
			assert.InDelta(t, want[i].Y, got[i].Y, 1e-3, "scroll %d: glyph %d placed on the fresh one's line", scroll, i)
		}
	}
}

func TestTextTurnedByLessThanAQuarterIsTheSameLineWhereverItLies(t *testing.T) {
	// turned 20 degrees and scaled 1.4: a move of 37 points down the page
	// is 103.6 cells of the glyphs' grid, no whole number of them
	sin, cos := float32(math.Sin(20*math.Pi/180)), float32(math.Cos(20*math.Pi/180))
	turn := geom.Transform2D{X: geom.V2(1.4*cos, 1.4*sin), Y: geom.V2(-1.4*sin, 1.4*cos), Origin: geom.V2(50, 60)}
	at := func(y float32) ([]geom.Rect, []geom.Vec4) {
		var c List
		c.SetTransform(turn)
		c.Text(geom.V2(10.3, y), "Handgloves", Style{Size: 13})
		return quads(&c)
	}
	r0, uv0 := at(20.1)
	r1, uv1 := at(20.1 - 37)
	moved := turn.BasisXform(geom.V2(0, -37))

	require.Len(t, r1, len(r0))
	assert.Equal(t, uv0, uv1, "the same rasters")
	for i := range r0 {
		assert.InDelta(t, r0[i].X+moved.X, r1[i].X, 1e-3, "glyph %d moved with its line", i)
		assert.InDelta(t, r0[i].Y+moved.Y, r1[i].Y, 1e-3, "glyph %d moved with its line", i)
	}
}

func TestTextUnderAnUnevenScaleMovesWithItsFrameByWholePixels(t *testing.T) {
	stretches := []geom.Vec2{geom.V2(1.25, 0.6), geom.V2(1, 0.5), geom.V2(0.6, 1), geom.V2(0.7, 1.4)}
	for _, stretch := range stretches {
		at := func(moved geom.Vec2) ([]geom.Rect, []geom.Vec4) {
			var c List
			c.SetTransform(geom.Transform2D{
				X:      geom.V2(stretch.X, 0),
				Y:      geom.V2(0, stretch.Y),
				Origin: geom.V2(20.3, 40.1).Add(moved),
			})
			c.Text(geom.V2(3.7, 5.2), "Handgloves", Style{Size: 13, Density: 1})

			return quads(&c)
		}
		moved := geom.V2(7, -13)
		stood, rasters := at(geom.Vec2{})
		now, others := at(moved)

		require.Len(t, now, len(stood))
		assert.Equal(t, rasters, others, "%v: the same rasters", stretch)
		for i, was := range stood {
			assert.InDelta(t, was.X+moved.X, now[i].X, 1e-3, "%v: glyph %d", stretch, i)
			assert.InDelta(t, was.Y+moved.Y, now[i].Y, 1e-3, "%v: glyph %d", stretch, i)
		}
	}
}
