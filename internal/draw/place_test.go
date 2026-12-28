package draw //nolint:testpackage // white-box: reaches draw's unexported state

import (
	"math"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// leaf records a white rectangle at (10, 10) 40 by 20, clipped to clip
// when it has a size, and gives the recording.
func leaf(t *testing.T, clip geom.Rect) *Recording {
	t.Helper()
	var c List
	if clip.W > 0 {
		c.PushClip(clip)
		defer c.PopClip()
	}
	m := c.Mark()
	c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
	var r Recording
	require.True(t, c.Record(m, &r))

	return &r
}

func TestAPlacedReplayIsDrawnMovedAndCut(t *testing.T) {
	r := leaf(t, geom.Rect{})
	var c List
	placement := Placement{Offset: geom.V2(0, -15), Clip: geom.Rect{W: 100, H: 10}, Clipped: true}

	require.True(t, c.ReplayAt(r, placement))
	flat := c.Flat()

	require.Len(t, flat.Vertices, 4)
	assert.Equal(t, geom.V2(10, -5), flat.Vertices[0].Pos, "moved up by the offset")
	require.Len(t, flat.Batches, 1)
	assert.True(t, flat.Batches[0].Clipped)
	assert.Equal(t, geom.Rect{W: 100, H: 10}, flat.Batches[0].Clip, "cut to the placement")
	extent, ok := c.Extent()
	require.True(t, ok)
	assert.Equal(t, geom.Rect{X: 10, Y: -5, W: 40, H: 20}, extent, "the extent moves with it")
}

func TestAPlacedReplayKeepsItsOwnClipMovedWithIt(t *testing.T) {
	clip := geom.Rect{X: 0, Y: 12, W: 60, H: 30}
	r := leaf(t, clip)
	var c List
	c.PushClip(clip)

	require.True(t, c.ReplayAt(r, Placement{Offset: geom.V2(5, 5), Clip: geom.Rect{W: 30, H: 100}, Clipped: true}))
	flat := c.Flat()

	require.Len(t, flat.Batches, 1)
	assert.Equal(t, geom.Rect{X: 5, Y: 17, W: 25, H: 30}, flat.Batches[0].Clip,
		"the recorded clip moved, within the placement's")
}

func TestAPlacedReplayIsAWholeDrawingAtItsPlace(t *testing.T) {
	r := leaf(t, geom.Rect{})
	var c List
	m := c.Mark()
	placement := Placement{Offset: geom.V2(0, -15), Clip: geom.Rect{W: 100, H: 10}, Clipped: true}
	require.True(t, c.ReplayAt(r, placement))

	at := c.Mark()
	c.PushClip(geom.Rect{W: 100, H: 10})
	c.Rect(geom.Rect{X: 10, Y: -5, W: 40, H: 20}, color.White)
	c.PopClip()

	what, same := c.SameDrawing(m, at, c.Mark(), 0)

	assert.True(t, same, what)
}

func TestARecordingTakesAPlacedReplayWhereItLands(t *testing.T) {
	r := leaf(t, geom.Rect{})
	var c List
	m := c.Mark()
	require.True(t, c.ReplayAt(r, Placement{Offset: geom.V2(100, 0)}))
	var outer Recording

	require.True(t, c.Record(m, &outer))
	vertices, _, _ := outer.Data()

	require.Len(t, vertices, 4)
	assert.Equal(t, geom.V2(110, 10), vertices[0].Pos, "copied where it was placed")
}

func TestAPlacementMovesTheMapsOfABatch(t *testing.T) {
	at := geom.V2(3, 7)
	toLocal := geom.Transform2D{X: geom.V2(0, 1), Y: geom.V2(-1, 0), Origin: geom.V2(10, 20)}
	b := Batch{Round: Rounded{Rect: geom.Rect{X: 1, Y: 2, W: 8, H: 8}, ToLocal: toLocal, Scale: 1}}
	placement := Placement{Offset: geom.V2(5, -4)}

	placed := placement.Place(b)

	assert.Equal(t, geom.Rect{X: 1, Y: 2, W: 8, H: 8}, placed.Round.Rect, "the rect is in the clip's own space, unmoved")
	assert.Equal(t, toLocal.Xform(at), placed.Round.ToLocal.Xform(at.Add(placement.Offset)),
		"a moved point maps where the point did")
}

// inRound reports whether the surface point s is inside the rounded clip
// r, pushed under a transform.
func inRound(r Rounded, s geom.Vec2) bool {
	l := r.ToLocal.Xform(s)

	return l.X >= r.Rect.X && l.X <= r.Rect.X+r.Rect.W && l.Y >= r.Rect.Y && l.Y <= r.Rect.Y+r.Rect.H
}

func TestATurnedClipPlacedCutsWhereAFreshOneDoes(t *testing.T) {
	sin, cos := float32(math.Sin(20*math.Pi/180)), float32(math.Cos(20*math.Pi/180))
	turn := geom.Transform2D{X: geom.V2(cos, sin), Y: geom.V2(-sin, cos), Origin: geom.V2(50, 60)}
	clip := geom.Rect{X: 0, Y: 80, W: 165, H: 100}
	content := geom.Rect{X: 10, Y: 90, W: 50, H: 50}
	d := geom.V2(0, 37)
	roundOf := func(c *List) Rounded {
		for _, b := range c.Batches {
			if b.Round.Local() {
				return b.Round
			}
		}
		t.Fatal("no clip in its own space")
		return Rounded{}
	}

	var rec List
	rec.SetTransform(turn)
	m := rec.Mark()
	rec.PushClip(clip)
	rec.Rect(content, color.White)
	rec.PopClip()
	kept := &Recording{}
	require.True(t, rec.Record(m, kept))
	var placed List
	placed.SetTransform(turn)
	require.True(t, placed.ReplayAt(kept, Placement{Offset: d}))

	moved := turn
	moved.Origin = moved.Origin.Add(d)
	var fresh List
	fresh.SetTransform(moved)
	fresh.PushClip(clip)
	fresh.Rect(content, color.White)
	fresh.PopClip()

	got, want := roundOf(placed.Flat()), roundOf(&fresh)
	for y := float32(0); y < 400; y += 7 {
		for x := float32(0); x < 400; x += 7 {
			s := geom.V2(x, y)
			assert.Equal(t, inRound(want, s), inRound(got, s), "the point %v is cut as a fresh clip at the place cuts it", s)
		}
	}
}

func TestCutSinceCutsWhatWasDrawnSinceAMarkAlone(t *testing.T) {
	var c List
	c.Rect(geom.Rect{W: 10, H: 10}, color.White)
	m := c.Mark()
	c.Rect(geom.Rect{X: 20, W: 10, H: 10}, color.White)
	r := leaf(t, geom.Rect{})
	require.True(t, c.ReplayAt(r, Placement{Offset: geom.V2(0, 5)}))

	c.CutSince(m, geom.Rect{W: 25, H: 25})

	require.Len(t, c.Batches, 2, "the batch open at the mark is split there")
	assert.False(t, c.Batches[0].Clipped, "what was drawn before stays")
	assert.Equal(t, 6, c.Batches[0].Count)
	assert.Equal(t, geom.Rect{W: 25, H: 25}, c.Batches[1].Clip)
	assert.Equal(t, 6, c.Batches[1].Count)
	assert.Equal(t, 2, c.Refs[0].Batch, "the reference is drawn after both batches still")
	assert.Equal(t, geom.Rect{W: 25, H: 25}, c.Refs[0].Placement.Clip, "and is cut too")
	flat := c.Flat()
	assert.Equal(t, geom.V2(10, 15), flat.Vertices[8].Pos, "the reference still lands where it was placed")
}
