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

// A batch says whether a vertex of it may read the light: the list drew
// lit as the batch began, or as it took more. An unlit batch of gradients
// is what the GPU draws with the ramp shader alone.
func TestABatchSaysWhetherItWasDrawnLit(t *testing.T) {
	size := geom.V2(200, 100)
	toLight := draw.ToLight(size)
	ramp := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 64, 1)), Encoded: true}
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}

	var unlit draw.List
	unlit.Reset(0)
	unlit.GradientRamp(r, [4]float32{}, ramp, draw.KindGradientLinear, geom.V3(0.01, 0, 0), 64, color.White)
	require.Len(t, unlit.Batches, 1)
	assert.False(t, unlit.Batches[0].Lit, "drawn unlit, the batch says so")

	var lit draw.List
	lit.Reset(0)
	lit.SetLight(draw.LitPerPixel, toLight, geom.Vec2{})
	lit.GradientRamp(r, [4]float32{}, ramp, draw.KindGradientLinear, geom.V3(0.01, 0, 0), 64, color.White)
	require.Len(t, lit.Batches, 1)
	assert.True(t, lit.Batches[0].Lit, "drawn lit, the batch says so")

	var joined draw.List
	joined.Reset(0)
	joined.Rect(r, color.White)
	joined.SetLight(draw.LitPerPixel, toLight, geom.Vec2{})
	joined.Rect(r, color.White)
	require.Len(t, joined.Batches, 1, "a lit fill joins the unlit one before it")
	assert.True(t, joined.Batches[0].Lit, "and the batch says a vertex of it reads the light")
}

// A lit batch merged into an unlit one as a list is flattened keeps the
// mark: a recorded unlit gradient referred to, then the same ramp drawn
// lit after it, is one batch after Inline, and it says it was drawn lit.
func TestALitBatchMergedIntoAnUnlitOneKeepsTheMark(t *testing.T) {
	toLight := draw.ToLight(geom.V2(200, 100))
	ramp := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 64, 1)), Encoded: true}
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}

	var kept draw.List
	kept.Reset(0)
	m := kept.Mark()
	kept.GradientRamp(r, [4]float32{}, ramp, draw.KindGradientLinear, geom.V3(0.01, 0, 0), 64, color.White)
	var rec draw.Recording
	require.True(t, kept.Record(m, &rec))

	var c draw.List
	c.Reset(0)
	require.True(t, c.Refer(&rec, draw.Placement{}))
	c.SetLight(draw.LitPerPixel, toLight, geom.Vec2{})
	c.GradientRamp(r, [4]float32{}, ramp, draw.KindGradientLinear, geom.V3(0.01, 0, 0), 64, color.White)
	c.Inline()

	require.Len(t, c.Batches, 1, "the lit gradient merges into the recording's")
	assert.Equal(t, 12, c.Batches[0].Count)
	assert.True(t, c.Batches[0].Lit, "and the batch says a vertex of it reads the light")
}
