package ui

import (
	"math"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/paint"
)

// scrollStop reports an element that takes the focus for the one reason that the last layout gave
// it more than it shows, and its user can scroll to the rest. Which these are changes with every
// layout, so they are looked for as the focus is to move (targetScrollStops), and never each frame.
func (d *Document) scrollStop(n *Node) bool {
	if d.tree == nil || n == nil || n.IsText() || takesFocus(n) {
		return false
	}
	b := d.tree.Of[n]

	return b != nil && b.Kind == box.Element && hasWidth(n) && scrollsFurther(b)
}

// scrollsFurther reports whether b is seen, and holds more than it shows a way its user scrolls it.
func scrollsFurther(b *box.Box) bool {
	if b.Style == nil || !b.Style.Visible {
		return false
	}
	across, down := scrolls(b.Style.Overflow.Width), scrolls(b.Style.Overflow.Height)
	if !across && !down {
		return false
	}

	const far = math.MaxFloat32
	bars := paint.BarsOf(b, geom.Vec2{})
	least := bars.Clamp(geom.V2(-far, -far))
	most := bars.Clamp(geom.V2(far, far))

	return across && most.X > least.X || down && most.Y > least.Y
}

// targetScrollStops adds the scroll stops to the focus's targets, each in its place in the tree.
// Tab passes one that holds something it stops at, as in Chrome: there the arrows scroll it from
// what it holds.
func (d *Document) targetScrollStops() {
	if d.tree == nil {
		return
	}

	placed := map[*Node]control.Target[*Node]{}
	for _, target := range d.targets[d.flip] {
		if !d.scrollStop(target.Key) {
			placed[target.Key] = target
		}
	}

	d.flip ^= 1
	targets := d.targets[d.flip][:0]
	var add func(n *Node) bool
	add = func(n *Node) bool {
		if n.IsText() {
			return false
		}

		at := len(targets)
		target, takes := placed[n]
		stops := takes && target.TabIndex >= 0
		scrolls := !takes && d.scrollStop(n)
		if scrolls {
			target = control.Target[*Node]{Key: n, Scope: d.scopeOf(n)}
		}
		if takes || scrolls {
			targets = append(targets, target)
		}

		held := false
		for c := range dom.Shown(n) {
			held = add(c) || held
		}
		if scrolls && held {
			targets[at].TabIndex = -1
		}

		return stops || scrolls || held
	}
	add(d.top())

	forgetPast(targets)
	d.targets[d.flip] = targets
	d.focus.SetTargets(targets)
}

// stopKey answers i, of the key k, for the focused n of a program, a scroll stop: its keys scroll
// it, the arrows and a pad's cross too as far as it goes, and then they move the focus on.
func (d *Document) stopKey(n *Node, i control.Intent, k input.Key, shift bool) bool {
	if !d.scrollStop(n) {
		return false
	}
	way, kind, ok := stopScroll(i, k, shift)

	return ok && d.scrollBox(d.tree.Of[n], way, kind, k)
}

// stopScroll is keyScroll for a scroll stop, whose own the arrows and Space are.
func stopScroll(i control.Intent, k input.Key, shift bool) (geom.Vec2, snapKind, bool) {
	if dir := focusDir(i); dir != (geom.Vec2{}) {
		return dir, snapNext, true
	}

	return keyScroll(i, k, true, shift)
}
