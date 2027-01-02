package paint

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/outline"
	"github.com/lantervale/ember/ui/internal/box"
)

// cutToCorners cuts what e, a replaced element, draws to its content box, rounded by its
// border-radius, and reports whether it did: PopClip ends it. Square corners cut nothing, nor do any
// inside both a clip-path and another rounded clip.
func (p *painter) cutToCorners(e entry) bool {
	radius := cornersInside(e.b)
	if radius.zero() {
		return false
	}

	area := p.snap(content(e))
	rounded, masked := p.cutAround()
	if !rounded {
		p.s.PushClipRounded(area, radius)
		return true
	}
	if masked {
		// a clip of each kind is around it, and another would take the place of one
		return false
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

// cornersInside are the corners of b's content box, by its border-radius.
func cornersInside(b *box.Box) radii {
	edges := box.Edges{
		Top:    b.Border.Top + b.Padding.Top,
		Right:  b.Border.Right + b.Padding.Right,
		Bottom: b.Border.Bottom + b.Padding.Bottom,
		Left:   b.Border.Left + b.Padding.Left,
	}

	return radiiOf(shown(b), b.Size).inside(edges)
}

// cutAround reports whether one of the clips held has round corners, and whether one is a mask.
func (p *painter) cutAround() (bool, bool) {
	var rounded, masked bool
	for _, c := range p.chain {
		rounded = rounded || c.radii != (radii{})
		masked = masked || c.shape != nil
	}

	return rounded, masked
}
