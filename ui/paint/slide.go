package paint

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/kept"
)

// everywhere is a viewport that culls nothing.
//
//nolint:gochecknoglobals // a constant rectangle
var everywhere = geom.Rect{X: -unbounded, Y: -unbounded, W: 2 * unbounded, H: 2 * unbounded}

// slideBehind draws chunk k, whose box slides behind the edges of what is round it, and reports whether it
// could: the box whole, kept without the clips round it, placed by its move and cut to them after. One
// kept with them would take them along (uncut). move is its box's with the page, by its transform's.
func (p *painter) slideBehind(set *LiveSet, k int, c *twod.Canvas, move, by geom.Vec2) bool {
	node := &set.nodes[k]
	cut, ok := p.cutRound(node, move)
	if !ok || node.part.e.cut != nil {
		return false
	}

	mark := c.Mark()
	viewport, drawn, sliding := p.viewport, set.viewport, p.sliding
	p.viewport, p.sliding = everywhere, true
	if !node.unclipped || !p.replaySlid(set, k, c, move, by) {
		p.keepUnclipped(set, k, c)
	}
	p.viewport, set.viewport, p.sliding = viewport, drawn, sliding
	c.CutSince(mark, cut)

	return true
}

// cutRound is what shows of the chunk k moved by move, in the surface's pixels: what every clip round
// it leaves. ok is false where that is no rectangle, or not known here.
func (p *painter) cutRound(k *chunk, move geom.Vec2) (geom.Rect, bool) {
	if rootClipped(k.part.e.b) || !straight(p.base) {
		return geom.Rect{}, false
	}

	shift := p.shift
	p.shift = move
	defer func() { p.shift = shift }()

	cut := draw.Bounds(p.base, p.viewport)
	if p.placedClipped {
		cut = draw.Intersect(cut, p.placedIn)
	}
	for c := k.part.e.clip; c != nil; c = c.parent {
		under := p.shifted(c)
		if c.shape != nil || c.radii != (radii{}) || !straight(under) {
			return geom.Rect{}, false
		}
		cut = draw.Intersect(cut, draw.Bounds(under, c.rect))
	}

	return cut, true
}

// keepUnclipped draws chunk k where its box is now, whole and under no clip round it, and keeps that
// drawing. One that holds a picture cut by the surface is not kept: the frames after draw it again,
// under its clips.
func (p *painter) keepUnclipped(set *LiveSet, k int, c *twod.Canvas) {
	round := set.nodes[k].part.e.clip
	set.nodes[k].part.e.clip = nil

	k = p.rebuilt(set, k)
	set.keepHeld(c, k)

	whole := !set.holdsShort(k)
	fresh := &set.nodes[k]
	fresh.part.e.clip = round
	fresh.kept = fresh.kept && whole
	fresh.unclipped = fresh.kept
}

// holdsShort reports whether chunk k, or one in it, has a picture that the surface cut.
func (l *LiveSet) holdsShort(k int) bool {
	return l.nodes[k].short || slices.ContainsFunc(l.nodes[k].kids, l.holdsShort)
}

// replaySlid replays what keepUnclipped kept of chunk k, placed where its box is now.
func (p *painter) replaySlid(set *LiveSet, k int, c *twod.Canvas, move, by geom.Vec2) bool {
	if !wholePixels(by) {
		kept.Between()
	}

	return p.replayPlaced(set, k, c, nil, twod.Placing{Offset: move.Add(by).Sub(set.nodes[k].moved)})
}
