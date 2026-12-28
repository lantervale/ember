package gpu //nolint:testpackage // reads the unexported shader sources and the batch rule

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

// The ramp shader reads a gradient's ramp and nothing else of the 2D
// shader: no light, no blend mode, no clip, cut or mix.
func TestTheRampShaderReadsRampsAndNothingElse(t *testing.T) {
	src := rampShader(false)

	assert.Contains(t, src, "fn vs(")
	assert.Contains(t, src, "fn rampAt(")
	assert.Contains(t, src, "fn gradientAt(")
	assert.Contains(t, src, "fn image(")
	assert.Contains(t, src, "fn srgbEncode(")
	absent := []string{"lightAt", "fn blended(", "fn mixed(", "fn roundedClip(", "fn cut(", "fn orb(", "acesInverse", "{{"}
	for _, absent := range absent {
		assert.NotContains(t, src, absent)
	}
}

// A batch of gradients runs the ramp shader when it asks nothing else of
// the whole shader; lit, clipped, cut, masked, mixed, blended otherwise
// than by alpha, or drawn into an HDR or linear target, it keeps the
// whole shader reading ramps; a batch holding no gradient never reads
// ramps.
func TestABatchOfGradientsAskingNothingElseRunsTheRampShader(t *testing.T) {
	plain := target2D{}
	gradients := func(change func(b *draw.Batch)) *draw.Batch {
		b := &draw.Batch{Gradient: true}
		change(b)
		return b
	}
	asIs := func(*draw.Batch) {}

	r := &webgpu2D{}
	assert.Equal(t, rampShading, r.shadingOf(gradients(asIs), plain))
	assert.Equal(t, plainShading, r.shadingOf(&draw.Batch{}, plain), "no gradient")

	for name, c := range map[string]struct {
		change func(b *draw.Batch)
		into   target2D
	}{
		"lit":          {func(b *draw.Batch) { b.Lit = true }, plain},
		"added":        {func(b *draw.Batch) { b.Blend = draw.Add }, plain},
		"masked":       {func(b *draw.Batch) { b.Mask = &render.Texture{} }, plain},
		"rounded clip": {func(b *draw.Batch) { b.Round.Rect.W = 10 }, plain},
		"mixed":        {func(b *draw.Batch) { b.Mix = 1 }, plain},
		"hdr target":   {asIs, target2D{exposure: 1}},
		"light target": {asIs, target2D{linear: true}},
	} {
		assert.Equal(t, gradientShading, r.shadingOf(gradients(c.change), c.into), name)
	}

	r.wholeShaderOnly = true
	assert.Equal(t, gradientShading, r.shadingOf(gradients(asIs), plain),
		"a test holding the ramp shader to the whole one")
}

// A gradient batch drawn lit keeps the whole shader. A kept recording
// never holds a lit vertex (the list refuses to record one), so a batch
// replayed from one is unlit, and placed elsewhere it keeps the mark the
// list set: the ramp shader.
func TestALitGradientBatchKeepsTheWholeShaderAndAReplayedOneRunsTheRamp(t *testing.T) {
	ramp := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 64, 1)), Encoded: true}
	r := &webgpu2D{}

	var lit draw.List
	lit.Reset(0)
	m := lit.Mark()
	lit.SetLight(draw.LitPerPixel, draw.ToLight(geom.V2(200, 100)), geom.Vec2{})
	body := geom.Rect{W: 200, H: 100}
	along := geom.V3(0.005, 0, 0)
	lit.GradientRamp(body, [4]float32{}, ramp, draw.KindGradientLinear, along, 64, color.White)
	require.Len(t, lit.Batches, 1)
	assert.Equal(t, gradientShading, r.shadingOf(&lit.Batches[0], target2D{}), "lit, the whole shader")
	var rec draw.Recording
	assert.False(t, lit.Record(m, &rec), "a lit range is never kept")

	var unlit draw.List
	unlit.Reset(0)
	m = unlit.Mark()
	unlit.GradientRamp(body, [4]float32{}, ramp, draw.KindGradientLinear, along, 64, color.White)
	require.True(t, unlit.Record(m, &rec))
	_, _, batches := rec.Data()
	require.Len(t, batches, 1)
	elsewhere := draw.Placement{Offset: geom.V2(10, 20), Clip: geom.Rect{W: 50, H: 50}, Clipped: true}
	placed := elsewhere.Place(batches[0])
	assert.Equal(t, rampShading, r.shadingOf(&placed, target2D{}), "replayed, placed and clipped, the ramp shader")
}
