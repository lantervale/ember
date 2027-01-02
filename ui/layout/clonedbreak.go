package layout

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// cloning are the spans whose part on each line has edges of its own, box-decoration-break:
// clone, each before the one that holds it.
func (c *inlineContent) cloning() []int {
	var found []int
	for k, sp := range c.spans {
		if sp.st.ClonesDecoration || sp.lineSt.ClonesDecoration {
			found = append(found, k)
		}
	}

	return found
}

// clonesOver reports whether span k has an edge of its own where a line breaks before piece i.
func (c *inlineContent) clonesOver(k, i int) bool {
	sp := c.spans[k]

	return sp.st.ClonesDecoration && sp.open < i && i <= sp.close
}

// startsCloned is the room of the start edges a line from piece i on repeats.
func (c *inlineContent) startsCloned(i int) float32 {
	var room float32
	for _, k := range c.clones {
		if c.clonesOver(k, i) {
			room += c.pieces[c.spans[k].open].width
		}
	}

	return room
}

// endsCloned is the room of the end edges a line that ends before piece i repeats.
func (c *inlineContent) endsCloned(i int) float32 {
	var room float32
	for _, k := range c.clones {
		if c.clonesOver(k, i) {
			room += c.pieces[c.spans[k].close].width
		}
	}

	return room
}

// opened is a pen past the edges a line from piece i on repeats at its start, which its tab stops
// are measured from before.
func (c *inlineContent) opened(i int) pen {
	p := c.pen(0)
	p.start += c.startsCloned(i)

	return p
}

// closed is l, whose width is its content's, with the room of the edges repeated at its end.
func (c *inlineContent) closed(l line) line {
	l.repeated = c.endsCloned(l.to)
	l.width += l.repeated

	return l
}

// withClones are the pieces of l as shown, order mapping each to its place in the line, with the
// edges the line repeats put round what it shows of each span.
func (c *inlineContent) withClones(l line, shown []piece, order []int, shared bool) ([]piece, []int) {
	for _, k := range c.clones {
		starts, ends := c.clonesOver(k, l.from), c.clonesOver(k, l.to)
		if !starts && !ends {
			continue
		}
		if order == nil {
			order = inPlace(len(shown))
		}
		if shared {
			shown, shared = slices.Clone(shown), false
		}

		first, last := c.shownOf(k, l.from, shown, order)
		if first < 0 {
			continue
		}
		sp := c.spans[k]
		left, right := sp.open, sp.close
		if sp.st.Dir == computed.RTL {
			left, right = right, left
			starts, ends = ends, starts
		}
		if ends {
			shown, order = c.putEdge(shown, order, last, last+1, right)
		}
		if starts {
			shown, order = c.putEdge(shown, order, first, first, left)
			shown[first].start = true
		}
	}

	return shown, order
}

// putEdge puts the edge that piece i is, as one a line repeats, at place to of the pieces shown,
// beside the one at place by. It is marked as standing on the right of its span.
func (c *inlineContent) putEdge(shown []piece, order []int, by, to, i int) ([]piece, []int) {
	repeated := c.pieces[i]
	repeated.repeated = true
	repeated.start = false
	repeated.level = shown[by].level
	beside := order[by]

	return slices.Insert(shown, to, repeated), slices.Insert(order, to, beside)
}

// shownOf is the first and the last place of span k among the pieces shown of the line from piece
// from on, -1 for none.
func (c *inlineContent) shownOf(k, from int, shown []piece, order []int) (int, int) {
	first, last := -1, -1
	for v := range shown {
		if !c.partOfSpan(k, from, shown, order, v) {
			continue
		}
		if first < 0 {
			first = v
		}
		last = v
	}

	return first, last
}

// partOfSpan reports whether the piece shown at v, on the line from piece from on, is of span k or
// of what it holds.
func (c *inlineContent) partOfSpan(k, from int, shown []piece, order []int, v int) bool {
	if shown[v].repeated {
		return c.spanWithin(shown[v].span, k)
	}
	i := from + logical(order, v)

	return i >= c.spans[k].open && i <= c.spans[k].close
}

// spanWithin reports whether span k is span holder, or one it holds.
func (c *inlineContent) spanWithin(k, holder int) bool {
	for k >= 0 && k != holder {
		k = c.spans[k].up
	}

	return k == holder
}

// endsOnPage are the sides each part of a cloning span has edges on, its lines' parts given: all of
// them in vertical lines, whose edges the page turns.
func endsOnPage(parts []spanLine, mode computed.WritingMode) []box.Ends {
	var ends []box.Ends
	for _, part := range parts {
		if mode.Vertical() {
			ends = append(ends, box.LeftEnd|box.RightEnd)
			continue
		}
		ends = append(ends, part.ends)
	}

	return ends
}
