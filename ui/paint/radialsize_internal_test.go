package paint

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/draw"
)

// A radial gradient of an explicit size has the radii written, not an
// extent's: an ellipse's two across and down, a percentage of the box's
// own side, a circle's one; the ramp still reaches the farthest corner.
func TestARadialGradientOfAnExplicitSizeHasTheRadiiWritten(t *testing.T) {
	area := geom.Rect{X: 10, Y: 20, W: 100, H: 60}
	centre := computed.BackgroundPosition{X: pct(50), Y: pct(50)}

	oval := &computed.Gradient{Kind: computed.RadialGradient, At: centre, Sized: true,
		Radii: [2]computed.Length{pct(60), pxl(10)}, Stops: stops(red, blue)}
	rx, ry := radialRadii(oval, area, geom.V2(60, 50))
	assert.Equal(t, float32(60), rx, "60% of the width")
	assert.Equal(t, float32(10), ry)

	disc := &computed.Gradient{Kind: computed.RadialGradient, At: centre, Sized: true, Circle: true,
		Radii: [2]computed.Length{pxl(20), pxl(20)}, Stops: stops(red, blue)}
	rx, ry = radialRadii(disc, area, geom.V2(60, 50))
	assert.Equal(t, float32(20), rx)
	assert.Equal(t, float32(20), ry)

	r := newRecorder()
	p := &painter{s: r, base: geom.Identity2D(), scale: 1}
	p.gradient(area, radii{}, disc, 1)
	require.Len(t, r.ops, 3)
	o := r.ops[1]
	assert.Equal(t, draw.KindGradientRadial, o.GradientKind)
	assert.InDelta(t, 1.0/20, o.Shape.X, 1e-6, "a point is measured in the written radius")
	assert.InDelta(t, 1.0/20, o.Shape.Y, 1e-6)
	reach := float32(math.Hypot(50, 30)) / 20
	assert.InDelta(t, 1/reach, o.Shape.Z, 1e-6, "the ramp reaches the farthest corner, past the size")

	none := &computed.Gradient{Kind: computed.RadialGradient, At: centre, Sized: true,
		Radii: [2]computed.Length{pxl(0), pxl(0)}, Stops: stops(red, blue)}
	rx, ry = radialRadii(none, area, geom.V2(60, 50))
	assert.Equal(t, float32(1e-3), rx, "a size of nothing is a point, never a division by zero")
	assert.Equal(t, float32(1e-3), ry)
}
