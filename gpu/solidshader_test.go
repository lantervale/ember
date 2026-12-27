package gpu //nolint:testpackage // reads the unexported shader sources and shading

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/render"
)

// The solid shader writes the vertex colour encoded, as the whole shader
// does a plain colour's pixel, and reads nothing: no light, no atlas, no
// image, no shape.
func TestTheSolidShaderWritesTheColourAndReadsNothing(t *testing.T) {
	src := solidShader()
	fragment := solidFragmentWGSL

	assert.Contains(t, fragment, "return vec4f(srgbEncode(in.color.rgb), in.color.a);")
	assert.NotContains(t, fragment, "textureSample", "no texture read")
	assert.NotContains(t, fragment, "dpdx", "no derivative")
	assert.NotContains(t, src, "lightPicture", "no light bound")
	assert.NotContains(t, src, "roundRect", "no shape")
	assert.Contains(t, src, "fn vs(", "the shared vertex stage")
	assert.Contains(t, src, "fn srgbEncode(", "the encoding the whole shader writes with")
}

// A batch of plain colours asking nothing else runs the solid shader; one
// lit, blended otherwise, masked, cut, rounded, mixed, or drawn into an
// HDR or light target keeps the whole shader.
func TestABatchOfPlainColoursAskingNothingElseRunsTheSolidShader(t *testing.T) {
	plain := target2D{}
	solids := func(change func(b *draw.Batch)) *draw.Batch {
		b := &draw.Batch{Solid: true}
		change(b)

		return b
	}
	asIs := func(*draw.Batch) {}

	r := &webgpu2D{}
	assert.Equal(t, solidShading, r.shadingOf(solids(asIs), plain))
	assert.Equal(t, plainShading, r.shadingOf(&draw.Batch{}, plain), "a batch holding a shape")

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
		assert.Equal(t, plainShading, r.shadingOf(solids(c.change), c.into), name)
	}

	r.wholeShaderOnly = true
	assert.Equal(t, plainShading, r.shadingOf(solids(asIs), plain),
		"a test holding the solid shader to the whole one")
}
