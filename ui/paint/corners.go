package paint

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/outline"
	"github.com/lantervale/ember/ui/internal/box"
)

// cutToCorners cuts what e, a replaced element, draws to its content box, rounded by its
// border-radius, and reports whether it did: PopClip ends it. Square corners cut nothing.
func (p *painter) cutToCorners(e entry) bool {
	b := e.b
	edges := box.Edges{
		Top:    b.Border.Top + b.Padding.Top,
		Right:  b.Border.Right + b.Padding.Right,
		Bottom: b.Border.Bottom + b.Padding.Bottom,
		Left:   b.Border.Left + b.Padding.Left,
	}
	radius := radiiOf(shown(b), b.Size).inside(edges)
	if radius.zero() {
		return false
	}

	area := p.snap(content(e))
	if !p.inRoundedClip() {
		p.s.PushClipRounded(area, radius)
		return true
	}

	// a rounded clip would take the place of the one around it, which a mask leaves be
	var corners [4]geom.Vec2
	for i, r := range radius {
		corners[i] = geom.V2(r, r)
	}
	shape := clipShape{path: outline.RoundedRect(area, corners), bounds: area, boxed: true}
	if s, ok := p.s.(shaped); ok {
		s.pushShape(&shape)
	} else {
		p.s.PushClipMask(area, masks.mask(&shape, p.maskScale()))
	}

	return true
}

// inRoundedClip reports whether one of the clips held has round corners.
func (p *painter) inRoundedClip() bool {
	for _, c := range p.chain {
		if c.radii != (radii{}) {
			return true
		}
	}

	return false
}
