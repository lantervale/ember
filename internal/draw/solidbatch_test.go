package draw //nolint:testpackage // white-box: reads the list's batches

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
)

// A batch of plain colours says so, for the GPU to draw it with the solid
// shader, and stops saying so as soon as a glyph, a shape, an image or a
// gradient joins it: the whole shader draws those.
func TestABatchOfPlainColoursSaysSoUntilAShapeJoinsIt(t *testing.T) {
	var c List
	c.Reset(0)
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}

	c.Rect(r, color.White)
	c.Triangles([]geom.Vec2{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 0, Y: 10}}, []int{0, 1, 2}, color.Black)
	require.Len(t, c.Batches, 1)
	assert.True(t, c.Batches[0].Solid, "fills and triangles are plain colours")

	c.RoundRect(r, 4, color.White)
	require.Len(t, c.Batches, 1, "a rounded rectangle joins the batch")
	assert.False(t, c.Batches[0].Solid, "and it is plain no more")

	c.Rect(r, color.White)
	assert.False(t, c.Batches[0].Solid, "a fill after it does not make it plain again")
}

func TestABatchStartingWithAShapeIsNotPlain(t *testing.T) {
	var c List
	c.Reset(0)
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}

	c.Circle(geom.V2(50, 50), 10, color.White)
	c.Rect(r, color.White)

	require.Len(t, c.Batches, 1)
	assert.False(t, c.Batches[0].Solid)
}

func TestAPlainBatchAfterAClipIsPlainAgain(t *testing.T) {
	var c List
	c.Reset(0)
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}

	c.RoundRect(r, 4, color.White)
	c.PushClip(geom.Rect{X: 0, Y: 0, W: 50, H: 50})
	c.Rect(r, color.White)
	c.PopClip()

	require.Len(t, c.Batches, 2, "the clip starts a batch")
	assert.False(t, c.Batches[0].Solid)
	assert.True(t, c.Batches[1].Solid)
}

// A replayed batch of shapes joining an open batch of fills (Inline) ends
// its plainness, as the shapes would have had they been drawn into it.
func TestAReplayedShapeJoiningABatchOfFillsEndsItsPlainness(t *testing.T) {
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}
	var shape List
	shape.Reset(0)
	from := shape.Mark()
	shape.RoundRect(r, 8, color.White)
	var rec Recording
	require.True(t, shape.Record(from, &rec))

	var c List
	c.Reset(0)
	c.Rect(r, color.Black)
	require.True(t, c.Replay(&rec))
	c.Inline()

	for i, b := range c.Batches {
		plain := true
		for _, v := range c.Indices[b.First : b.First+b.Count] {
			plain = plain && Kind(c.Vertices[v].Shape.X) == KindSolid
		}
		assert.Equal(t, plain, b.Solid, "batch %d of %d", i, len(c.Batches))
	}
}

// Two drawings are the same whether a fill came replayed in a batch of its
// own or was painted into one with a shape: the mark says which shader
// draws the batch, not what it draws.
func TestTheSameDrawingIsTheSameInAPlainBatchOrNot(t *testing.T) {
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}
	var fill List
	from := fill.Mark()
	fill.Rect(r, color.Black)
	var rec Recording
	require.True(t, fill.Record(from, &rec))

	var c List
	a := c.Mark()
	require.True(t, c.Replay(&rec))
	c.RoundRect(r, 8, color.White)
	b := c.Mark()
	c.Rect(r, color.Black)
	c.RoundRect(r, 8, color.White)

	what, same := c.SameDrawing(a, b, c.Mark(), 0)
	assert.True(t, same, what)
}
