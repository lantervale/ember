package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// resolveRadialSize works a radial gradient's explicit size out on the
// element: one length is a circle's radius, two an ellipse's radii across
// and down, each a length or a percentage of the box's side. Nothing is
// written for a gradient sized by an extent keyword.
func (x *ctx) resolveRadialSize(g *computed.Gradient, sizes []values.Size) {
	if len(sizes) == 0 {
		return
	}

	across := x.resolveLength(sizes[0])
	down := across
	if len(sizes) > 1 {
		down = x.resolveLength(sizes[1])
	}

	g.Sized = true
	g.Circle = len(sizes) == 1
	g.Radii = [2]computed.Length{across, down}
}
