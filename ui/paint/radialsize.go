package paint

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// sizedRadii are the radii of a radial gradient of an explicit size: its
// lengths, a percentage of the box's width across and of its height down,
// never below a thousandth of a point.
func sizedRadii(g *computed.Gradient, area geom.Rect) (float32, float32) {
	rx := g.Radii[0].At(area.W)
	ry := g.Radii[1].At(area.H)

	return max(rx, 1e-3), max(ry, 1e-3)
}
