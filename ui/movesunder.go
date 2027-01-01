package ui

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/paint"
)

// movesUnder reports whether something that moves in this frame, or moved in the last one, may
// be under at now. An open list stands where its select does, and what is in the top layer free of
// what holds it, so with either open anything may.
func (d *Document) movesUnder(at geom.Vec2) bool {
	if d.tree == nil {
		return false
	}

	moves := false
	under := func(n *Node) bool {
		if !moves {
			paint.Inked(d.inked())
		}
		moves = true
		b := d.tree.Of[n]

		return b != nil && mayHold(b, at)
	}
	for n := range d.moving() {
		if under(n) {
			return true
		}
	}
	if slices.ContainsFunc(d.replay.moving, under) {
		return true
	}

	return moves && (d.listOpen() || !d.tree.NoTopLayer)
}

// underSlack is how far past its ink a box may be found: what a scroll is snapped by, and the
// rounding of the places it is summed from.
const underSlack = 2

// mayHold reports whether b, or anything it holds, may be under the pixel at now. It answers
// without a walk, from b's ink and the transforms round it, so it may say yes where a hit test
// finds nothing of b. The tree's ink must stand (paint.Inked).
func mayHold(b *box.Box, at geom.Vec2) bool {
	loose := func(c *box.Box) bool { return c.Loose }
	if slices.ContainsFunc(b.Children, loose) {
		// b's ink says nothing of what stands otherwise in it
		return true
	}

	turned := geom.Identity2D()
	for a := b; a != nil; a = a.Parent {
		if own, ok := paint.TransformOf(a); ok {
			turned = own.Mul(turned)
		}
	}
	r := b.Rect()
	ink := geom.Rect{X: r.X + b.Ink.X, Y: r.Y + b.Ink.Y, W: b.Ink.W, H: b.Ink.H}
	shown := draw.Bounds(turned, ink)

	return at.X+1+underSlack > shown.X && at.X-underSlack < shown.X+shown.W &&
		at.Y+1+underSlack > shown.Y && at.Y-underSlack < shown.Y+shown.H
}
