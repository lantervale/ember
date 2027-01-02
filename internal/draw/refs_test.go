package draw //nolint:testpackage // white-box: reaches draw's unexported state

import (
	"image"
	"math"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recorded is a recording of page drawn alone in a list, with img.
func recorded(t *testing.T, img *render.Texture) *Recording {
	t.Helper()
	var c List
	m := c.Mark()
	page(&c, img)
	r := &Recording{}
	require.True(t, c.Record(m, r))

	return r
}

func TestADrawingAfterAReplayStartsItsOwnBatch(t *testing.T) {
	r := recorded(t, picture())
	var c List
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)
	require.True(t, c.Replay(r))
	c.Rect(geom.Rect{X: 8, W: 4, H: 4}, color.White)

	require.Len(t, c.Batches, 2, "the rect after the replay never joins the one before it")
	assert.Equal(t, 1, c.Refs[0].Batch, "the replay is drawn between them")
	c.Rect(geom.Rect{X: 16, W: 4, H: 4}, color.White)
	assert.Len(t, c.Batches, 2, "what follows joins the batch after the replay")
}

func TestARecordingOfARangeThatReplayedCopiesTheReplay(t *testing.T) {
	inner := recorded(t, picture())
	var c List
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)
	m := c.Mark()
	c.Rect(geom.Rect{X: 8, W: 4, H: 4}, color.White)
	require.True(t, c.Replay(inner))
	c.Rect(geom.Rect{X: 16, W: 4, H: 4}, color.White)
	var outer Recording
	require.True(t, c.Record(m, &outer))

	var want List
	want.Rect(geom.Rect{X: 8, W: 4, H: 4}, color.White)
	page(&want, picture())
	want.Rect(geom.Rect{X: 16, W: 4, H: 4}, color.White)
	var got List
	require.True(t, got.Replay(&outer))
	got.Inline()
	assert.Equal(t, want.Unindexed(), got.Unindexed(), "the inner recording is part of the outer, in its place")
}

func TestTruncateTakesBackReferencesAndTrimsTheOpenBatch(t *testing.T) {
	r := recorded(t, picture())
	var c List
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)
	m := c.Mark()
	c.Rect(geom.Rect{X: 8, W: 4, H: 4}, color.White)
	require.True(t, c.Replay(r))
	c.Rect(geom.Rect{X: 16, W: 4, H: 4}, color.White)

	c.Truncate(m)

	assert.Empty(t, c.Refs)
	assert.Len(t, c.Vertices, 4)
	require.Len(t, c.Batches, 1)
	assert.Equal(t, 6, c.Batches[0].Count, "the batch that grew past the mark is cut back")
	c.Rect(geom.Rect{X: 24, W: 4, H: 4}, color.White)
	assert.Len(t, c.Batches, 1, "and takes what is drawn next")
}

func TestExtentCountsTheRecordingsReferredTo(t *testing.T) {
	r := recorded(t, picture())
	var c List
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)
	require.True(t, c.Replay(r))

	var whole List
	whole.Rect(geom.Rect{W: 4, H: 4}, color.White)
	page(&whole, picture())
	want, _ := whole.Extent()

	e, ok := c.Extent()

	require.True(t, ok)
	assert.Equal(t, want, e, "the page's reach, from the rect's corner")
}

func TestShiftInlinesTheReferences(t *testing.T) {
	r := recorded(t, picture())
	var c List
	require.True(t, c.Replay(r))

	before, _ := c.Extent()

	c.Shift(geom.V2(100, 0))

	assert.Empty(t, c.Refs)
	e, _ := c.Extent()
	before.X += 100
	assert.Equal(t, before, e)
}

func TestSameDrawingHoldsAReplayToAWholeDrawing(t *testing.T) {
	img := picture()
	r := recorded(t, img)
	var c List
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)
	a := c.Mark()
	require.True(t, c.Replay(r))
	b := c.Mark()
	page(&c, img)

	what, same := c.SameDrawing(a, b, c.Mark(), 0)

	assert.True(t, same, what)
	c.Truncate(b)
	page(&c, img)
	c.Rect(geom.Rect{X: 8, W: 4, H: 4}, color.White)
	what, same = c.SameDrawing(a, b, c.Mark(), 0)
	assert.False(t, same)
	assert.Contains(t, what, "triangles")
}

func TestUnindexedIncludesTheReferences(t *testing.T) {
	r := recorded(t, picture())
	var c List
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)
	require.True(t, c.Replay(r))
	var want List
	want.Rect(geom.Rect{W: 4, H: 4}, color.White)
	page(&want, picture())

	assert.Equal(t, want.Unindexed(), c.Unindexed())
	assert.Len(t, c.Refs, 1, "the list itself is left as it was")
}

func TestARecordingsVersionMovesWhenItIsWritten(t *testing.T) {
	var c List
	m := c.Mark()
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)
	var r Recording
	v0 := r.Version()
	require.True(t, c.Record(m, &r))
	v1 := r.Version()
	assert.NotEqual(t, v0, v1)
	c.SetModulate(color.RGBA(1, 1, 1, 0.5))
	assert.False(t, c.Record(m, &r))
	assert.NotEqual(t, v1, r.Version(), "emptied is a change too")
	vs, is, bs := r.Data()
	assert.Empty(t, vs)
	assert.Empty(t, is)
	assert.Empty(t, bs)
}

func TestFlatIsTheWholeDrawingAndLeavesTheListAsItIs(t *testing.T) {
	img := picture()
	r := recorded(t, img)
	var c List
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)
	require.True(t, c.Replay(r))
	var want List
	want.Rect(geom.Rect{W: 4, H: 4}, color.White)
	page(&want, img)

	flat := c.Flat()

	assert.Equal(t, want.Vertices, flat.Vertices)
	assert.Equal(t, want.Indices, flat.Indices)
	assert.Len(t, c.Refs, 1)
	assert.Len(t, c.Vertices, 4)
}

func TestFlatLeavesTheReferencesStanding(t *testing.T) {
	r := recorded(t, picture())
	var c List
	require.True(t, c.Replay(r))

	c.Flat()
	c.Unindexed()

	require.Len(t, c.Refs, 1)
	assert.Same(t, r, c.Refs[0].Rec, "the list still refers to its recording")
}

func TestFlatSharesNothingWithItsList(t *testing.T) {
	var c List
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)

	flat := c.Flat()
	c.Vertices[0].Pos = geom.V2(99, 99)

	assert.Equal(t, geom.V2(0, 0), flat.Vertices[0].Pos, "a later change of the list leaves the copy")
}

func TestSameDrawingHoldsVerticesWithinATolerance(t *testing.T) {
	img := picture()
	r := recorded(t, img)
	var c List
	a := c.Mark()
	require.True(t, c.ReplayAt(r, Placement{Offset: geom.V2(0.001, 0)}))
	b := c.Mark()
	page(&c, img)

	_, same := c.SameDrawing(a, b, c.Mark(), 0)
	assert.False(t, same, "a thousandth of a point apart, exact")
	what, same := c.SameDrawing(a, b, c.Mark(), 1.0/256)
	assert.True(t, same, what)
}

func TestSameDrawingInsideHoldsWhatShowsInARect(t *testing.T) {
	var c List
	a := c.Mark()
	c.PushClip(geom.Rect{X: -100, Y: -100, W: 400, H: 400})
	c.Rect(geom.Rect{W: 10, H: 10}, color.White)
	c.Rect(geom.Rect{X: 300, W: 10, H: 10}, color.White)
	c.PopClip()
	b := c.Mark()
	c.PushClip(geom.Rect{W: 200, H: 200})
	c.Rect(geom.Rect{W: 10, H: 10}, color.White)
	c.Rect(geom.Rect{X: 150, W: 10, H: 10}, color.White)
	c.PopClip()

	_, same := c.SameDrawing(a, b, c.Mark(), 0)
	assert.False(t, same, "the clips and the far rectangles differ")
	what, same := c.SameDrawingInside(a, b, c.Mark(), 0, geom.Rect{W: 100, H: 100}, nil)
	assert.True(t, same, what)
	_, same = c.SameDrawingInside(a, b, c.Mark(), 0, geom.Rect{W: 200, H: 200}, nil)
	assert.False(t, same, "the second rectangle shows in a wider rect")
}

func TestSameDrawingInsideCutsWhatReachesPastTheRect(t *testing.T) {
	var c List
	a := c.Mark()
	c.Rect(geom.Rect{X: -100, Y: -300, W: 400, H: 800}, color.White)
	b := c.Mark()
	c.Rect(geom.Rect{X: -300, Y: -100, W: 800, H: 400}, color.White)

	what, same := c.SameDrawingInside(a, b, c.Mark(), 0, geom.Rect{W: 100, H: 100}, nil)
	assert.True(t, same, what)
}

func TestSameDrawingHoldsAShapesMeasuresWithinTheTolerance(t *testing.T) {
	var c List
	a := c.Mark()
	c.Border(geom.Rect{X: 10, Y: 10, W: 100, H: 20}, 4, 2, color.White)
	b := c.Mark()
	c.Border(geom.Rect{X: 10, Y: 10, W: 100, H: 20.00001}, 4, 2, color.White)

	_, same := c.SameDrawing(a, b, c.Mark(), 0)
	assert.False(t, same, "a hair taller, exact")
	what, same := c.SameDrawing(a, b, c.Mark(), 1.0/256)
	assert.True(t, same, what)
}

func TestSameDrawingHoldsAPicturesTexelsExactWithinATolerance(t *testing.T) {
	img := picture()
	var c List
	a := c.Mark()
	c.Image(geom.Rect{W: 8, H: 8}, img, geom.Rect{W: 1, H: 1}, color.White)
	b := c.Mark()
	c.Image(geom.Rect{W: 8, H: 8}, img, geom.Rect{W: 1, H: 1.001}, color.White)

	_, same := c.SameDrawing(a, b, c.Mark(), 1.0/256)
	assert.False(t, same, "the texels read are not a measure in pixels")
}

func TestSameDrawingHoldsAClipsSizeWithinTheTolerance(t *testing.T) {
	var c List
	a := c.Mark()
	c.PushClip(geom.Rect{W: 400, H: 148})
	c.Rect(geom.Rect{W: 10, H: 160}, color.White)
	c.PopClip()
	b := c.Mark()
	c.PushClip(geom.Rect{W: 400, H: 148.0001})
	c.Rect(geom.Rect{W: 10, H: 160}, color.White)
	c.PopClip()

	_, same := c.SameDrawing(a, b, c.Mark(), 0)
	assert.False(t, same, "a hair taller, exact")
	what, same := c.SameDrawing(a, b, c.Mark(), 1.0/256)
	assert.True(t, same, what)
}

func TestSameDrawingHoldsATurnedClipDescribedFromAnotherSpace(t *testing.T) {
	// one clip under a turn, drawn from two spaces 37 points apart: a
	// whole paint after a scroll describes a placed frame's clip so
	sin, cos := float32(math.Sin(20*math.Pi/180)), float32(math.Cos(20*math.Pi/180))
	turn := geom.Transform2D{X: geom.V2(cos, sin), Y: geom.V2(-sin, cos), Origin: geom.V2(50, 60)}
	apart := geom.V2(0, 37)
	from := func(c *List, by geom.Vec2) {
		xf := turn
		xf.Origin = xf.Origin.Add(turn.BasisXform(by))
		c.SetTransform(xf)
		c.PushClip(geom.Rect{X: 0 - by.X, Y: 80 - by.Y, W: 165, H: 100})
		c.Rect(geom.Rect{X: 10 - by.X, Y: 90 - by.Y, W: 50, H: 50}, color.White)
		c.PopClip()
	}
	var c List
	a := c.Mark()
	from(&c, geom.Vec2{})
	b := c.Mark()
	from(&c, apart)

	what, same := c.SameDrawing(a, b, c.Mark(), 1.0/256)
	assert.True(t, same, what)
}

func TestSameDrawingInsideLeavesOutWhatCoversNothing(t *testing.T) {
	const within = 1.0 / 256
	window := geom.Rect{W: 100, H: 100}
	extra := map[string]struct {
		at    geom.Rect
		shows bool
	}{
		"ends at the edge":        {geom.Rect{X: 10, Y: -20, W: 10, H: 20}, false},
		"reaches in by a point":   {geom.Rect{X: 10, Y: -20, W: 10, H: 21}, true},
		"is past its own clip":    {geom.Rect{X: 60, Y: 10, W: 10, H: 10}, false},
		"sticks out of its clip":  {geom.Rect{X: 45, Y: 10, W: 10, H: 10}, true},
		"begins at the far edges": {geom.Rect{X: 10, Y: 100, W: 10, H: 10}, false},
	}
	for name, e := range extra {
		t.Run(name, func(t *testing.T) {
			var c List
			a := c.Mark()
			c.PushClip(geom.Rect{Y: -50, W: 50, H: 200})
			c.Rect(geom.Rect{X: 5, Y: 5, W: 10, H: 10}, color.White)
			c.Rect(e.at, color.White)
			c.PopClip()
			b := c.Mark()
			c.PushClip(geom.Rect{Y: -50, W: 50, H: 200})
			c.Rect(geom.Rect{X: 5, Y: 5, W: 10, H: 10}, color.White)
			c.PopClip()

			_, same := c.SameDrawingInside(a, b, c.Mark(), within, window, nil)

			assert.Equal(t, !e.shows, same)
		})
	}
}

func TestMasksAreTheSameByTheirPixels(t *testing.T) {
	mask := func(alpha uint8) *render.Texture {
		img := image.NewRGBA(image.Rect(0, 0, 2, 2))
		img.Pix[3] = alpha

		return &render.Texture{Image: img}
	}

	assert.True(t, sameMask(mask(200), mask(200)))
	assert.True(t, sameMask(mask(200), mask(201)), "a step, as a mask made for another place rounds")
	assert.False(t, sameMask(mask(200), mask(210)))
	assert.False(t, sameMask(mask(200), nil))
	assert.True(t, sameMask(nil, nil))

	alone := func(covered uint8) *render.Texture {
		return &render.Texture{Image: &image.Alpha{Pix: []uint8{covered}, Stride: 1, Rect: image.Rect(0, 0, 1, 1)}}
	}
	assert.True(t, sameMask(alone(200), alone(201)), "one of a single channel")
	assert.False(t, sameMask(alone(200), alone(210)))
	assert.False(t, sameMask(alone(200), mask(200)), "one of each kind")
}

func TestACutIsTheSameWhereItsMaskStandsInOnePlace(t *testing.T) {
	mask := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 2, 2))}
	over := func(r geom.Rect) Cut {
		toMask := geom.Transform2D{
			X:      geom.V2(1/r.W, 0),
			Y:      geom.V2(0, 1/r.H),
			Origin: geom.V2(-r.X/r.W, -r.Y/r.H),
		}

		return Cut{Mask: mask, ToMask: toMask}
	}
	const tol = 0.01
	cut := over(geom.Rect{X: 5, Y: 200, W: 150, H: 30})
	inverted := cut
	inverted.Inverted = true

	assert.True(t, sameCut(cut, over(geom.Rect{X: 5, Y: 200, W: 150, H: 30.00001}), tol), "the noise of floats")
	assert.False(t, sameCut(cut, over(geom.Rect{X: 5, Y: 200.1, W: 150, H: 30}), tol))
	assert.False(t, sameCut(cut, over(geom.Rect{X: 5, Y: 200, W: 150.1, H: 30}), tol))
	assert.False(t, sameCut(cut, inverted, tol))
	assert.False(t, sameCut(cut, Cut{}, tol))
	assert.True(t, sameCut(Cut{}, Cut{}, tol))
}

func TestAClipThatCutsNothingIsNoDifference(t *testing.T) {
	under := func(clip geom.Rect) triangle {
		drawn := triangle{b: Batch{Clipped: true, Clip: clip}}
		for i, at := range []geom.Vec2{geom.V2(10, 10), geom.V2(30, 10), geom.V2(30, 25)} {
			drawn.v[i].Pos = at
		}

		return drawn
	}
	const tol = 0.01
	round := under(geom.Rect{W: 100, H: 100})

	assert.True(t, round.within(under(geom.Rect{X: 1, Y: 5, W: 100, H: 100}), tol), "neither cuts it")
	assert.False(t, round.within(under(geom.Rect{X: 1, Y: 5, W: 100, H: 15}), tol), "one cuts its foot")
	assert.False(t, under(geom.Rect{W: 20, H: 100}).within(under(geom.Rect{W: 21, H: 100}), tol), "both cut it")
	assert.False(t, round.within(triangle{v: round.v}, tol), "one has no clip")
}

func TestWhatAClipHidesWhollyIsNoDifference(t *testing.T) {
	drawn := func(clip geom.Rect, uv float32) []triangle {
		hidden := triangle{b: Batch{Clipped: true, Clip: clip}}
		for i, at := range []geom.Vec2{geom.V2(10, 10), geom.V2(30, 10), geom.V2(30, 25)} {
			hidden.v[i].Pos = at
			hidden.v[i].UV = geom.V2(uv, 0)
		}

		return []triangle{hidden}
	}
	const tol = 0.01
	shut, open := geom.Rect{Y: 12, W: 100}, geom.Rect{W: 100, H: 100}

	_, same := sameTriangles(drawn(shut, 1), drawn(shut, 2), tol)
	assert.True(t, same)
	_, same = sameTriangles(drawn(shut, 1), nil, tol)
	assert.True(t, same, "drawn or not")
	_, same = sameTriangles(drawn(open, 1), drawn(open, 2), tol)
	assert.False(t, same)
	_, same = sameTriangles(drawn(open, 1), nil, tol)
	assert.False(t, same)
}

func TestAHairlineThatNoClipCutsShows(t *testing.T) {
	line := triangle{b: Batch{Clipped: true, Clip: geom.Rect{W: 100, H: 100}}}
	for i, at := range []geom.Vec2{geom.V2(10, 10), geom.V2(30, 10), geom.V2(30, 10.5)} {
		line.v[i].Pos = at
	}
	const tol = 0.504

	_, same := sameTriangles([]triangle{line}, nil, tol)
	assert.False(t, same, "thinner than the tolerance, and there")
}

func TestWhatOnlyTouchesTheWindowIsNoDifference(t *testing.T) {
	const tol = 1.0 / 256
	window := geom.Rect{W: 100, H: 100}
	touching := triangle{b: Batch{Clipped: true, Clip: geom.Rect{W: 100, H: 300}}}
	for i, at := range []geom.Vec2{geom.V2(10, 99.999), geom.V2(30, 99.999), geom.V2(30, 120)} {
		touching.v[i].Pos = at
	}

	assert.Empty(t, cutTo([]triangle{touching}, window, tol))
}
