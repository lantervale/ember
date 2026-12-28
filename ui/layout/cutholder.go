package layout

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// containInCuts gives the absolute boxes waiting in n the containing block of the nearest
// positioned inline element round each that n's blocks cut, where there is one: moves says
// they move as position: relative moves that element. content is where n's content starts,
// as wide as it is.
func (t *tree) containInCuts(n *node, moves bool, waiting []oofCandidate, content geom.Rect) {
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
		area, ok := t.cutArea(n, cut, content)
		if !ok {
			continue
		}

		if moves {
			moved := movedAround(cut.box.Node, n.nearestElement(), size{content.W, none})
			area.offset = point{area.offset.x + moved.X, area.offset.y + moved.Y}
		}
		c.area = &area
	}
}

// movedInCuts is how far position: relative moves k, a child of n out of the flow, with the
// inline elements round it that n's blocks cut; n's content is width wide.
func (n *node) movedInCuts(k *node, width float32) geom.Vec2 {
	if len(n.cuts) == 0 {
		return geom.Vec2{}
	}

	return movedAround(dom.DrawnIn(k.box.Node), n.nearestElement(), size{width, none})
}

// positionedCut is the nearest positioned inline element round e that n's blocks cut, nil
// for none.
func (n *node) positionedCut(e *dom.Node) *cutInline {
	for p := dom.DrawnIn(e); p != nil && p != n.box.Node; p = dom.DrawnIn(p) {
		for _, c := range n.cuts {
			if c.box.Node == p && c.box.Style.Position != computed.Static {
				return c
			}
		}
	}

	return nil
}

// cutArea is the containing block cut makes in n, of content content: from where its first
// line starts to where its last one ends, false where it has no part. A block that cuts it
// is a line of its own, as wide as n's content whatever the block's width, from the
// block's margin down to its bottom border, as Chrome has it.
func (t *tree) cutArea(n *node, cut *cutInline, content geom.Rect) (oofArea, bool) {
	var first, last geom.Rect
	found := false
	reach := func(from, to geom.Rect) {
		if !found {
			first, found = from, true
		}
		last = to
	}
	under := content
	for i, k := range n.kids {
		if slices.Contains(cut.empty, i) {
			reach(under, under)
		}
		if from, to, ok := t.cutEnds(k, cut); ok {
			if k.inline.placing {
				// nothing but boxes out of the flow: an empty part
				from, to = under, under
			}
			reach(from, to)
		}
		if inFlow(k) && k.st.Display != computed.DisplayNone {
			under.Y = k.unrounded.location.y + k.unrounded.size.h
		}
	}
	if slices.Contains(cut.empty, len(n.kids)) {
		reach(under, under)
	}

	return areaBetween(first, last, n.st.Dir), found
}

// areaBetween is the containing block from the start of an inline element's line first to
// the end of its line last, in a container of direction dir.
func areaBetween(first, last geom.Rect, dir computed.Direction) oofArea {
	area := oofArea{
		size:   size{h: max(last.Y+last.H-first.Y, 0)},
		offset: point{first.X, first.Y},
	}
	if dir == computed.RTL {
		right := first.X + first.W
		area.size.w = max(right-last.X, 0)
		area.offset.x = right - area.size.w

		return area
	}
	area.size.w = max(last.X+last.W-first.X, 0)

	return area
}

// cutEnds is the first and the last line of cut's part on the lines of k, laid out, in k's
// container; false where k holds none.
func (t *tree) cutEnds(k *node, cut *cutInline) (geom.Rect, geom.Rect, bool) {
	c := k.inline
	if c == nil {
		return geom.Rect{}, geom.Rect{}, false
	}
	span := slices.IndexFunc(c.spans, func(s *inlineSpan) bool { return s.cut == cut })
	if span < 0 {
		return geom.Rect{}, geom.Rect{}, false
	}

	c.placesCut = true
	t.placeText(k, k.unrounded.size, rect{})
	c.placesCut = false
	first, last, ok := c.endsOf(span)
	at := k.unrounded.location
	first.X, first.Y = first.X+at.x, first.Y+at.y
	last.X, last.Y = last.X+at.x, last.Y+at.y

	return first, last, ok
}

// nearestElement is n's element, or for an anonymous box that of the nearest box round it
// that has one: what is above it is round n as a whole, not round what n holds.
func (n *node) nearestElement() *dom.Node {
	for b := n; b != nil; b = b.parent {
		if b.box.Node != nil {
			return b.box.Node
		}
	}

	return nil
}

// movedAround is how far position: relative moves e and the inline elements round it, up
// to the element upTo; cb is what their offsets' percentages are of.
func movedAround(e, upTo *dom.Node, cb size) geom.Vec2 {
	var moved geom.Vec2
	for p := e; p != nil && p != upTo; p = dom.DrawnIn(p) {
		if isInline(p) {
			moved = moved.Add(inlineOffset(styleOf(p), cb))
		}
	}

	return moved
}
