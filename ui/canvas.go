package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// Invalidate has the canvas n drawn again on the next frame; it does
// nothing to anything else.
func (d *Document) Invalidate(n *Node) {
	if m, ok := d.machine(n).(*control.Canvas); ok {
		m.Invalidate()
		d.replay.invalidated = true
		d.asker.ask()
	}
}

// PointerOn is where the pointer is on the canvas n, from its content
// box's top-left in points; false while it isn't over the part of n that
// shows, or n isn't a canvas.
func (d *Document) PointerOn(n *Node) (geom.Vec2, bool) {
	if _, ok := d.machine(n).(*control.Canvas); !ok || len(d.hovered) == 0 || d.hovered[0] != n {
		return geom.Vec2{}, false
	}
	b := d.tree.Of[n]
	if b == nil {
		return geom.Vec2{}, false
	}
	r := dom.BorderBoxOf(n)
	return d.pointerAt.Sub(geom.V2(r.X+b.Border.Left+b.Padding.Left, r.Y+b.Border.Top+b.Padding.Top)), true
}
