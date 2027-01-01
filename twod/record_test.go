package twod //nolint:testpackage // white-box: shares twod's test helpers, reaches unexported state

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestACanvasReplaysWhatItRecorded(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	start := len(c.list.Indices)
	m := c.Mark()
	c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
	c.Text(geom.V2(12, 25), "Save", FontSize(15), Baseline())
	drawn := slices.Clone(c.list.Unindexed()[start:])
	var r Recording
	require.True(t, c.Keep(m, &r))
	require.True(t, c.Replay(&r))
	got := c.list.Unindexed()
	assert.Equal(t, drawn, got[len(got)-len(drawn):], "drawn again, by reference")

	c.SetTransform(c.Transform().Mul(geom.Transform2D{X: geom.V2(2, 0), Y: geom.V2(0, 2)}))
	assert.False(t, c.Replay(&r), "not under another transform")
}

func TestACanvasReplaysAroundTheGapsItLeft(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	start := len(c.list.Indices)
	m := c.Mark()
	c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
	from := c.Mark()
	c.Rect(geom.Rect{X: 20, Y: 20, W: 8, H: 8}, color.RGB(1, 0, 0))
	gap := Gap{From: from, To: c.Mark()}
	c.Text(geom.V2(12, 25), "Save", FontSize(15), Baseline())
	drawn := slices.Clone(c.list.Unindexed()[start:])
	var r Recording
	require.True(t, c.KeepAround(m, []Gap{gap}, &r))
	assert.False(t, c.Replay(&r), "a recording with gaps replays only around them")

	require.True(t, c.ReplayAround(&r, func(i int) {
		assert.Equal(t, 0, i)
		c.Rect(geom.Rect{X: 20, Y: 20, W: 8, H: 8}, color.RGB(1, 0, 0))
	}))
	got := c.list.Unindexed()
	assert.Equal(t, drawn, got[len(got)-len(drawn):])

	require.True(t, c.Keep(m, &r))
	assert.False(t, c.ReplayAround(&r, func(int) {}), "nor one without them around")
}

func TestACanvasHoldsAReplayToAWholePaint(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	page := func() {
		c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
		c.Text(geom.V2(12, 25), "Save", FontSize(15), Baseline())
	}
	m := c.Mark()
	page()
	var r Recording
	require.True(t, c.Keep(m, &r))
	c.list.Truncate(m.m)
	require.True(t, c.Replay(&r))
	drawn := len(c.list.Vertices)

	what, same := c.SameDrawing(m, page)

	assert.True(t, same, what)
	assert.Len(t, c.list.Vertices, drawn, "the whole paint is taken back")
	what, same = c.SameDrawing(m, func() {
		page()
		c.Rect(geom.Rect{X: 60, Y: 10, W: 4, H: 4}, color.White)
	})
	assert.False(t, same)
	assert.Contains(t, what, "triangles")
	assert.Len(t, c.list.Vertices, drawn)
}

func TestACanvasDropsThePicturesAHeldPaintOpened(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	m := c.Mark()
	c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
	var r Recording
	require.True(t, c.Keep(m, &r))
	c.list.Truncate(m.m)
	require.True(t, c.Replay(&r))
	ended := len(c.ended)

	_, same := c.SameDrawing(m, func() {
		c.BeginPicture()
		c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
		c.DrawPicture(c.EndPicture(0))
	})

	assert.False(t, same, "a picture in place of a rectangle")
	assert.Len(t, c.ended, ended, "the picture the held paint opened is dropped with it")
	assert.Zero(t, c.keptUsed, "and its kept pass is given back")
}

func TestACanvasReplaysThePicturesItRecordedOnlyWhereTheyStandAsThen(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	m := c.Mark()
	c.BeginPicture()
	c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
	c.DrawPicture(c.EndPicture(0))
	ended := slices.Clone(c.ended)
	var r Recording
	require.True(t, c.Keep(m, &r), "a drawing showing its own picture is kept")

	c.resetPictures()
	require.True(t, c.Replay(&r))
	assert.Equal(t, ended, c.ended, "its pass is handed to the GPU again")
	assert.Equal(t, 1, c.keptUsed, "and its kept pass is taken")

	c.resetPictures()
	c.BeginPicture()
	c.DrawPicture(c.EndPicture(0))
	assert.False(t, c.Replay(&r), "not once another drawing took its kept pass")
}

// Two drawings that show as many pictures take the same kept passes and effects, as two pages shown by
// turns in one window do: the first is not to be replayed with the pictures of the second in them.
func TestACanvasDoesNotReplayPicturesDrawnOverSince(t *testing.T) {
	for name, effect := range map[string]bool{"a kept pass": false, "a kept effect": true} {
		t.Run(name, func(t *testing.T) {
			w, _, _ := app()
			w.RunFrames(1)
			c := CanvasFor(w, nil)
			page := func() {
				c.BeginPicture()
				c.Rect(geom.Rect{W: 40, H: 20}, color.White)
				picture := c.EndPicture(0)
				if effect {
					c.DrawPicture(picture, c.Effect("blur"))
					return
				}
				c.DrawPicture(picture)
			}
			m := c.Mark()
			page()
			var first Recording
			require.True(t, c.Keep(m, &first))

			c.resetPictures()
			require.True(t, c.Replay(&first), "nothing was drawn since")
			c.resetPictures()
			if effect {
				c.Effect("blur")
			} else {
				page()
			}

			c.resetPictures()
			assert.False(t, c.Replay(&first))
		})
	}
}

// A recording in parts is refused too when a picture of a later part was drawn over.
func TestACanvasDoesNotReplayAroundAGapAPictureDrawnOverSince(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	picture := func() {
		c.BeginPicture()
		c.Rect(geom.Rect{W: 40, H: 20}, color.White)
		c.DrawPicture(c.EndPicture(0))
	}
	m := c.Mark()
	picture()
	from := c.Mark()
	c.Rect(geom.Rect{W: 5, H: 5}, color.White)
	gap := Gap{From: from, To: c.Mark()}
	picture()
	var r Recording
	require.True(t, c.KeepAround(m, []Gap{gap}, &r))
	fill := func(int) { c.Rect(geom.Rect{W: 5, H: 5}, color.White) }

	c.resetPictures()
	require.True(t, c.ReplayAround(&r, fill), "nothing was drawn since")
	c.resetPictures()
	picture()
	picture()

	c.resetPictures()
	assert.False(t, c.ReplayAround(&r, fill))
	assert.Zero(t, c.keptUsed, "and what the first part took is given back")
}

func TestACanvasReplaysARecordingPlaced(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	m := c.Mark()
	c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
	var r Recording
	require.True(t, c.Keep(m, &r))
	c.list.Truncate(m.m)

	require.True(t, c.ReplayAt(&r, Placing{Offset: geom.V2(0, -15), Clip: geom.Rect{W: 100, H: 10}, Clipped: true}))
	drawn := c.list.Unindexed()

	require.Len(t, drawn, 6)
	assert.Equal(t, geom.V2(10, -5), drawn[0].Pos, "moved up by the placement")
	assert.Equal(t, geom.Rect{W: 100, H: 10}, c.list.Flat().Batches[0].Clip, "cut to it")
}

func TestACanvasTakesBackWhatItDrewSinceAMark(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	c.Rect(geom.Rect{X: 1, Y: 1, W: 4, H: 4}, color.White)
	m := c.Mark()
	drawn, ended := len(c.list.Vertices), len(c.ended)
	c.BeginPicture()
	c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
	c.DrawPicture(c.EndPicture(0))

	c.Truncate(m)

	assert.Len(t, c.list.Vertices, drawn, "the drawing since the mark is gone")
	assert.Len(t, c.ended, ended, "its picture with it")
	assert.Zero(t, c.keptUsed, "its kept pass given back")
}

func TestACanvasKeepsARangeBetweenTwoMarksRoundItsGapsWithItsPictures(t *testing.T) {
	w, _, _ := app()
	w.RunFrames(1)
	c := CanvasFor(w, nil)
	c.Rect(geom.Rect{W: 4, H: 4}, color.White)
	from := c.Mark()
	c.BeginPicture()
	c.Rect(geom.Rect{X: 10, Y: 10, W: 40, H: 20}, color.White)
	c.DrawPicture(c.EndPicture(0))
	gapFrom := c.Mark()
	c.Rect(geom.Rect{X: 20, Y: 20, W: 8, H: 8}, color.RGB(1, 0, 0))
	gap := Gap{From: gapFrom, To: c.Mark()}
	c.Text(geom.V2(12, 25), "Save", FontSize(15), Baseline())
	to := c.Mark()
	c.Rect(geom.Rect{X: 300, W: 4, H: 4}, color.White)
	ended := slices.Clone(c.ended)

	var r Recording
	require.True(t, c.KeepBetween(from, to, []Gap{gap}, &r), "a range showing its own picture is kept round its gap")
	require.Len(t, r.parts, 2)
	assert.Len(t, r.parts[0].passes, 1, "the first part drew the picture")
	assert.Empty(t, r.parts[1].passes)

	c.resetPictures()
	filled := 0
	require.True(t, c.ReplayAround(&r, func(int) {
		filled++
		c.Rect(geom.Rect{X: 20, Y: 20, W: 8, H: 8}, color.RGB(1, 0, 0))
	}))
	assert.Equal(t, 1, filled)
	assert.Equal(t, ended, c.ended, "the part's pass is handed to the GPU again")

	c.PushClip(geom.Rect{W: 10, H: 10})
	defer c.PopClip()
	shifted := c.Mark()
	assert.False(t, c.KeepBetween(from, shifted, nil, &r), "not a range whose ends are under different states")
}
