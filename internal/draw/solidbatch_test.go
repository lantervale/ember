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
