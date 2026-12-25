package draw //nolint:testpackage // white-box: reads the list's vertices

import (
	"image"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A gradient is one quad: its ramp the batch's image, its kind and line
// in every vertex's Shape, the ramp's width in Extra, for the fragment
// shader to read the ramp where the line lies under each pixel; negative
// for a ramp of one row, with no hard stop to look for.
func TestAGradientIsOneQuadCarryingItsRampAndItsLine(t *testing.T) {
	var c List
	c.Reset(0)
	ramp := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 64, 1)), Encoded: true}
	r := geom.Rect{X: 10, Y: 20, W: 100, H: 50}
	c.GradientRamp(r, [4]float32{-10, -20, 90, 30}, ramp, KindGradientLinear, geom.V3(0.01, 0, 0), 64, color.White)

	require.Len(t, c.Vertices, 4)
	require.Len(t, c.Indices, 6)
	for _, v := range c.Vertices {
		assert.Equal(t, KindGradientLinear, Kind(v.Shape.X))
		assert.Equal(t, geom.Vec3{X: 0.01}, geom.V3(v.Shape.Y, v.Shape.Z, v.Shape.W))
		assert.Equal(t, float32(-64), v.Extra, "the ramp's width, negative: one row, no hard stop")
	}
	assert.Equal(t, geom.V2(-10, -20), c.Vertices[0].UV, "the top-left corner in the gradient's space")
	assert.Equal(t, geom.V2(90, 30), c.Vertices[2].UV)
	require.Len(t, c.Batches, 1)
	assert.Same(t, ramp, c.Batches[0].Images[0], "the ramp is the batch's picture")

	c.GradientRamp(r, [4]float32{}, ramp, KindGradientRadial, geom.V3(1, 1, 1), 64, color.White)
	assert.Len(t, c.Batches, 1, "a second gradient on the same ramp joins the batch")
	assert.Equal(t, KindGradientRadial, Kind(c.Vertices[4].Shape.X))

	hard := &render.Texture{Image: image.NewRGBA(image.Rect(0, 0, 64, 2)), Encoded: true}
	c.GradientRamp(r, [4]float32{}, hard, KindGradientLinear, geom.V3(0.01, 0, 0), 64, color.White)
	assert.Equal(t, float32(64), c.Vertices[8].Extra, "a ramp of two rows has hard stops to look for")
}
