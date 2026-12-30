package paint //nolint:testpackage // reads the painter's own state

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

func TestAMaskLiesOnWholePixelsOfTheScreen(t *testing.T) {
	stretched := func(x, y float32, origin geom.Vec2) geom.Transform2D {
		return geom.Transform2D{X: geom.V2(x, 0), Y: geom.V2(0, y), Origin: origin}
	}
	r := geom.Rect{X: 3, Y: 7, W: 40, H: 20}

	for _, c := range []struct {
		name string
		xf   geom.Transform2D
		// want is the rect on the screen, in points, at two pixels a point.
		want geom.Rect
	}{
		{"as it is", geom.Identity2D(), geom.Rect{X: 3, Y: 7, W: 40, H: 20}},
		{"moved by a part of a pixel", stretched(1, 1, geom.V2(0.3, 0.6)), geom.Rect{X: 3, Y: 7.5, W: 40.5, H: 20.5}},
		{"larger", stretched(1.25, 1.25, geom.V2(0.3, 0)), geom.Rect{X: 4, Y: 8.5, W: 50.5, H: 25.5}},
		{"uneven", stretched(1.25, 0.6, geom.Vec2{}), geom.Rect{X: 3.5, Y: 4, W: 50.5, H: 12.5}},
		{"mirrored", stretched(-1.25, 1, geom.V2(100, 0)), geom.Rect{X: 46, Y: 7, W: 50.5, H: 20}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &recorder{}
			s.SetTransform(c.xf)
			p := &painter{s: s, base: geom.Identity2D(), scale: 2}

			got := p.overPixels(r, p.maskScale())

			from, to := c.xf.Xform(geom.V2(got.X, got.Y)), c.xf.Xform(geom.V2(got.X+got.W, got.Y+got.H))
			assert.InDelta(t, c.want.X, min(from.X, to.X), 1e-4)
			assert.InDelta(t, c.want.Y, min(from.Y, to.Y), 1e-4)
			assert.InDelta(t, c.want.W, abs(to.X-from.X), 1e-4)
			assert.InDelta(t, c.want.H, abs(to.Y-from.Y), 1e-4)
		})
	}
}

func TestAMaskOfATurnedBoxGrowsFromItsCorner(t *testing.T) {
	s := &recorder{}
	s.SetTransform(geom.Transform2D{X: geom.V2(0.6, 0.8), Y: geom.V2(-0.8, 0.6)})
	p := &painter{s: s, base: geom.Identity2D(), scale: 2}

	got := p.overPixels(geom.Rect{X: 3.2, Y: 7.1, W: 40.2, H: 20}, 2)

	assert.Equal(t, geom.Rect{X: 3.2, Y: 7.1, W: 40.5, H: 20}, got)
}
