package ui

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/lantervale/ember/ui/paint"
)

// rebuilds reports whether this frame draws again only the chunks that
// own its changes, the rest replayed (decision 0286): the frame paints
// for a restyle, a layout or a transition alone, nothing else asked for
// a paint, no select is open, and every element restyled, laid out or
// moving, now or in the last frame, lies in a stacking context the last
// paint kept as a chunk. The Document notes the elements moving this
// frame either way.
func (d *Document) rebuilds(why string, animating bool) bool {
	moved := d.replay.moving
	moving := d.replay.spared[:0]
	for n := range d.moving() {
		moving = append(moving, n)
	}
	d.replay.moving, d.replay.spared = moving, moved
	d.replay.rebuilt = false
	only := why == repaintChanged && !d.replay.repaint || why == repaintTransition
	if !only || !d.replay.recorded || kept.Now() == kept.Off || d.replay.glided || d.listOpen() {
		return false
	}
	boxes := d.changedBoxes(moved, animating)
	if len(boxes) == 0 {
		// what changed is not placed: a restyle that moved only what
		// elements show (a sought animation), a script's animation
		return false
	}
	paint.Inked(d.inked())
	if !d.replay.live.Rebuild(boxes) {
		return false
	}
	d.replay.changed = false
	d.replay.rebuilt = true

	return true
}

// changedBoxes are the boxes of what changed this frame: the elements
// css restyled, those the layout wrote when one ran, those moving now and
// those that moved in the last frame. An element with no box draws
// nothing and asks for none.
func (d *Document) changedBoxes(moved []*Node, animating bool) []*box.Box {
	var boxes []*box.Box
	add := func(n *Node) bool {
		if b := d.tree.Of[n]; b != nil {
			boxes = append(boxes, b)
		}

		return true
	}
	for _, n := range d.changes.nodes {
		d.withHeld(n, add)
	}
	if d.changes.laid {
		for _, n := range d.tree.Written {
			add(n)
		}
	}
	if animating || d.replay.animating {
		for _, n := range d.replay.moving {
			add(n)
		}
		for _, n := range moved {
			add(n)
		}
	}

	return boxes
}

// listOpen reports whether a select shows its list, drawn by the last
// paint or opened this frame: a chunk drawn again in its gap would draw
// the list in its place, where a whole paint leaves it out for the
// window's Document (frame_lists.go).
func (d *Document) listOpen() bool {
	if d.replay.live.HasLists() {
		return true
	}
	for _, n := range d.controls {
		if dom.BehaviourOf(n) == dom.Choice && dom.StateOf(n)&dom.Open != 0 {
			return true
		}
	}
	return false
}
