package layout

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// containInCuts gives the absolute boxes that n's child kid hands up, waiting, the
// containing block of the nearest positioned inline element round each that n's blocks
// cut, where there is one. n's content starts at start and is width wide.
func (t *tree) containInCuts(n, kid *node, waiting []oofCandidate, start point, width float32) {
	if len(n.cuts) == 0 {
		return
	}
	for i := range waiting {
		c := &waiting[i]
		if c.position != computed.Absolute || c.area != nil {
			continue
		}
		cut := n.positionedCut(c.node.box.Node)
		if cut == nil {
			continue
		}
		area, ok := t.cutArea(n, cut, start)
		if !ok {
			continue
		}

		if kid.inline != nil && kid.box.Kind == box.AnonymousBlock {
			// what a block holds moves with the block, once it is written (placeCuts)
			moved := movedAround(cut.box.Node, n.box.Node, size{width, none})
			area.offset = point{area.offset.x + moved.X, area.offset.y + moved.Y}
		}
		c.area = &area
	}
}

// positionedCut is the nearest positioned inline element round e that n's blocks cut, nil
// for none.
func (n *node) positionedCut(e *dom.Node) *cutInline {
	for p := e.Parent(); p != nil && p != n.box.Node; p = p.Parent() {
		for _, c := range n.cuts {
			if c.box.Node == p && c.box.Style.Position != computed.Static {
				return c
			}
		}
	}

	return nil
}

// cutArea is the containing block cut makes in n, whose content starts at start: from
// where its first part starts to where its last one ends; false where it has no part.
func (t *tree) cutArea(n *node, cut *cutInline, start point) (oofArea, bool) {
	var from, to point
	found := false
	reach := func(first, last point) {
		if !found {
			from, found = first, true
		}
		to = last
	}
	under := start
	for i, k := range n.kids {
		if slices.Contains(cut.empty, i) {
			reach(under, under)
		}
		if first, last, ok := t.cutCorners(k, cut); ok {
			reach(first, last)
		}
		if inFlow(k) && k.st.Display != computed.DisplayNone {
			under.y = k.unrounded.location.y + k.unrounded.size.h
		}
	}
	if slices.Contains(cut.empty, len(n.kids)) {
		reach(under, under)
	}

	return oofArea{
		size:   size{max(to.x-from.x, 0), max(to.y-from.y, 0)},
		offset: from,
	}, found
}

// cutCorners is where the part of cut on the lines of k, laid out, starts and ends in k's
// container, false where k holds none.
func (t *tree) cutCorners(k *node, cut *cutInline) (point, point, bool) {
	c := k.inline
	if c == nil {
		return point{}, point{}, false
	}
	span := slices.IndexFunc(c.spans, func(s *inlineSpan) bool { return s.cut == cut })
	if span < 0 {
		return point{}, point{}, false
	}

	c.placesCut = true
	t.placeText(k, k.unrounded.size, rect{})
	c.placesCut = false
	start, end, ok := c.cornersOf(span)
	at := k.unrounded.location

	return point{at.x + start.x, at.y + start.y}, point{at.x + end.x, at.y + end.y}, ok
}

// movedAround is how far position: relative moves e and the inline elements round it, up
// to the element upTo; cb is what their offsets' percentages are of.
func movedAround(e, upTo *dom.Node, cb size) geom.Vec2 {
	var moved geom.Vec2
	for p := e; p != nil && p != upTo; p = p.Parent() {
		if isInline(p) {
			moved = moved.Add(inlineOffset(styleOf(p), cb))
		}
	}

	return moved
}
