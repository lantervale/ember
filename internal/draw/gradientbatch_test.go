package draw //nolint:testpackage // white-box: reads the list's batches

import (
	"image"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A batch of gradients holds nothing else, and says so, for the GPU to
// draw it with the shader that reads ramps, and every other batch with
// the one that does not: a fill before and after a gradient is drawn
// apart from it, in batches of its own.
func TestABatchOfGradientsHoldsNothingElseAndSaysSo(t *testing.T) {
	var c List
	c.Reset(0)
	ramp := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 64, 1)), Encoded: true}
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}

	c.Rect(r, color.White)
	require.Len(t, c.Batches, 1)
	assert.False(t, c.Batches[0].Gradient, "a fill is no gradient")

	c.GradientRamp(r, [4]float32{}, ramp, KindGradientLinear, geom.V3(0.01, 0, 0), 64, color.White)
	require.Len(t, c.Batches, 2, "the gradient starts a batch of its own")
	assert.True(t, c.Batches[1].Gradient, "which says it holds gradients")

	c.GradientRamp(r, [4]float32{}, ramp, KindGradientRadial, geom.V3(1, 1, 1), 64, color.White)
	require.Len(t, c.Batches, 2, "a second gradient joins it")

	c.Rect(r, color.White)
	require.Len(t, c.Batches, 3, "a fill after it starts another")
	assert.False(t, c.Batches[2].Gradient)
}

// A replay inlined (Shift) merges its first batch into the open one when
// they match, but never a fill into a batch of gradients, nor a gradient
// into one of fills: each keeps the shader it is drawn with.
func TestAnInlinedReplayNeverMergesAcrossTheGradientMark(t *testing.T) {
	ramp := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 64, 1)), Encoded: true}
	r := geom.Rect{W: 10, H: 10}
	var recorded List
	m := recorded.Mark()
	recorded.GradientRamp(r, [4]float32{}, ramp, KindGradientLinear, geom.V3(0.1, 0, 0), 64, color.White)
	gradient := &Recording{}
	require.True(t, recorded.Record(m, gradient))

	var c List
	c.Rect(r, color.White)
	require.True(t, c.Replay(gradient))
	c.Shift(geom.V2(5, 0))

	require.Len(t, c.Batches, 2, "the gradient's batch stays apart from the fill's")
	assert.False(t, c.Batches[0].Gradient)
	assert.True(t, c.Batches[1].Gradient)
}
