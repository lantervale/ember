package paint

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/ui/internal/box"
)

// inPicture notes that r, in the space drawn in, is about to be drawn in a picture. A
// picture is a texture as large as the surface: what lies past the window, as in a paint a
// screen ahead of it, is not in it, and a scroll that moves the drawing would show a part
// cut off. The chunk round it is drawn again when it moves then, and the frame, when no
// chunk is, is not one to place.
func (p *painter) inPicture(r geom.Rect) {
	if p.live == nil || p.pictures > 0 {
		return
	}
	if within(draw.Bounds(p.s.Transform(), r), draw.Bounds(p.base, p.window)) {
		return
	}

	top := p.live.open[len(p.live.open)-1]
	p.live.nodes[top].short = true
	if top == 0 {
		p.drewFixed()
	}
}

// boxInPicture is inPicture for b and all it holds, its border box at at.
func (p *painter) boxInPicture(b *box.Box, at geom.Vec2) {
	if b.Loose {
		p.inPicture(geom.Rect{X: -unbounded, Y: -unbounded, W: 2 * unbounded, H: 2 * unbounded})
		return
	}

	p.inPicture(grow(geom.Rect{X: at.X + b.Ink.X, Y: at.Y + b.Ink.Y, W: b.Ink.W, H: b.Ink.H}, inkSlack))
}

func within(r, o geom.Rect) bool {
	return r.X >= o.X && r.Y >= o.Y && r.X+r.W <= o.X+o.W && r.Y+r.H <= o.Y+o.H
}
