package draw_test

import (
	"image"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A batch says whether a gradient of it repeats: drawn by the shader
// knowing the repeating kinds, where a batch of plain gradients runs the
// plain one. A plain gradient joining a repeating batch leaves the mark;
// a repeating one joining a plain batch sets it.
func TestABatchSaysWhetherAGradientOfItRepeats(t *testing.T) {
	ramp := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 64, 1)), Encoded: true}
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}
	shape := geom.V3(0.01, 0, 0)

	var plain draw.List
	plain.Reset(0)
	plain.GradientRamp(r, [4]float32{}, ramp, draw.KindGradientLinear, shape, 64, color.White)
	require.Len(t, plain.Batches, 1)
	assert.False(t, plain.Batches[0].Repeating, "a plain gradient")

	var joined draw.List
	joined.Reset(0)
	joined.GradientRamp(r, [4]float32{}, ramp, draw.KindGradientLinear, shape, 64, color.White)
	joined.GradientRamp(r, [4]float32{}, ramp, draw.KindRepeatingConic, shape, 64, color.White)
	joined.GradientRamp(r, [4]float32{}, ramp, draw.KindGradientRadial, shape, 64, color.White)
	require.Len(t, joined.Batches, 1, "gradients of every kind share a batch")
	assert.True(t, joined.Batches[0].Repeating, "and it says one of them repeats")

	var after draw.List
	after.Reset(0)
	after.GradientRamp(r, [4]float32{}, ramp, draw.KindRepeatingLinear, shape, 64, color.White)
	after.Rect(r, color.White)
	require.Len(t, after.Batches, 2, "a fill never joins a batch of gradients")
	assert.False(t, after.Batches[1].Repeating, "and carries no mark")
}

// A repeating batch merged into a plain one as a list is flattened keeps
// the mark: a recorded plain gradient referred to, then a repeating one
// drawn after it, is one batch after Inline, and it says so.
func TestARepeatingBatchMergedIntoAPlainOneKeepsTheMark(t *testing.T) {
	ramp := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 64, 1)), Encoded: true}
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}
	shape := geom.V3(0.01, 0, 0)

	var kept draw.List
	kept.Reset(0)
	m := kept.Mark()
	kept.GradientRamp(r, [4]float32{}, ramp, draw.KindGradientLinear, shape, 64, color.White)
	var rec draw.Recording
	require.True(t, kept.Record(m, &rec))

	var c draw.List
	c.Reset(0)
	require.True(t, c.Refer(&rec, draw.Placement{}))
	c.GradientRamp(r, [4]float32{}, ramp, draw.KindRepeatingRadial, shape, 64, color.White)
	c.Inline()

	require.Len(t, c.Batches, 1, "the repeating gradient merges into the recording's")
	assert.Equal(t, 12, c.Batches[0].Count)
	assert.True(t, c.Batches[0].Repeating)
}
