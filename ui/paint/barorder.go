package paint

import (
	"slices"
	"sort"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// barOrder is, for the scrollers in a stacking context that make none
// themselves, after which of the context's entries their bars are drawn:
// with the last box each holds, which else would cover them, as Chrome
// orders its overlay scrollbars and resizers. That box counts out of view too, so that
// a scroll never changes the order. A scroller's bars join it as its own
// pass begins, so that one never drawn shows none.
type barOrder struct {
	places  map[*box.Box]barPlace
	waiting []waitingBars
	// drawn says the context has drawn its entries, their bars with them:
	// a pass of it drawn again alone adds none.
	drawn bool
}

// barPlace is when a scroller's bars are drawn: after the entry at after,
// an index among the context's positioned entries then its positive ones,
// or beforeAll, and among the bars there in the order of turn.
type barPlace struct{ after, turn int }

// beforeAll is the after of bars drawn after the flow and before every
// positioned entry.
const beforeAll = -1

type waitingBars struct {
	scroller entry
	alpha    float32
}

// barOrderOf is the order of the bars in the context of root, whose
// entries l holds, its positive ones sorted; root's own come after all of
// them. It is nil when every scroller draws its bars with its own pass.
func (p *painter) barOrderOf(root *box.Box, l *layers) *barOrder {
	count := len(l.positioned) + len(l.positive)
	if count == 0 {
		return nil
	}

	var holders []holder
	for _, s := range slices.Backward(l.barred) {
		if s == root || l.stacked(count-1).b == s {
			continue
		}
		if last, z := p.lastHeld(s); last != nil {
			holders = append(holders, holder{scroller: s, last: last, z: z})
		}
	}
	if holders == nil {
		return nil
	}
	// barred is in tree order and taken backwards: where a scroller and one
	// it holds have the same last box, the inner one's bars come first
	slices.SortStableFunc(holders, func(a, b holder) int { return paintOrder(a.last, a.z, b.last, b.z) })

	o := &barOrder{places: make(map[*box.Box]barPlace, len(holders))}
	for turn, h := range holders {
		later := sort.Search(count, func(i int) bool {
			return paintOrder(l.stacked(i).b, l.zAt(i), h.last, h.z) > 0
		})
		o.places[h.scroller] = barPlace{after: later - 1, turn: turn}
	}

	return o
}

// holder is a scroller and the last box it holds, at z-index z.
type holder struct {
	scroller, last *box.Box
	z              int
}

// paintOrder compares two boxes of a context by when they paint: by
// z-index, then tree order.
func paintOrder(a *box.Box, az int, b *box.Box, bz int) int {
	switch {
	case az != bz:
		return az - bz
	case a == b:
		return 0
	case treeBefore(a, b):
		return -1
	}

	return 1
}

// stacked is the entry at i of l's positioned entries, then its positive
// ones, and zAt the z-index it stacks at.
func (l *layers) stacked(i int) entry {
	if i < len(l.positioned) {
		return l.positioned[i]
	}

	return l.positive[i-len(l.positioned)]
}

func (l *layers) zAt(i int) int {
	if i < len(l.positioned) {
		return 0
	}

	return zOf(l.stacked(i).b)
}

// treeBefore reports whether a comes before b in tree order, as an
// ancestor of b does, a float where the document has it.
func treeBefore(a, b *box.Box) bool {
	up, down := pathTo(a), pathTo(b)
	for i := range min(len(up), len(down)) {
		if up[i] == down[i] {
			continue
		}
		if floatSwaps(up[i], down[i]) {
			return dom.DrawnBefore(nodeOr(up[i], a), nodeOr(down[i], b))
		}
		for _, c := range up[i].Parent.Children {
			if c == up[i] || c == down[i] {
				return c == up[i]
			}
		}
	}

	return len(up) < len(down)
}

// pathTo is b's ancestors from the root down, then b.
func pathTo(b *box.Box) []*box.Box {
	var path []*box.Box
	for ; b != nil; b = b.Parent {
		path = append(path, b)
	}
	slices.Reverse(path)

	return path
}

// lastHeld is the box s scrolls that paints last in the context round s,
// in view or not, and the z-index it stacks at: nil when it holds none that
// paints after the flow.
func (p *painter) lastHeld(s *box.Box) (*box.Box, int) {
	w := heldWalk{p: p}
	w.under(s, containing{}.in(shown(s)), false)

	return w.last, w.z
}

// heldWalk looks for the last box a scroller holds, from the last one back,
// so that the first found at the highest z-index is it.
type heldWalk struct {
	p    *painter
	last *box.Box
	z    int
}

// done reports whether no box of a Rise of at most rise can come after the
// one found. A whole walk trusts no Rise.
func (w *heldWalk) done(rise uint32) bool {
	if w.p.whole {
		return false
	}

	return rise == 0 || w.last != nil && riseAt(w.z) >= rise
}

func (w *heldWalk) found(b *box.Box, z int) {
	if z < 0 || w.last != nil && z <= w.z {
		return
	}

	w.last, w.z = b, z
}

// containing says whether a box on the way down from a scroller, itself
// included, is the containing block of the absolute and the fixed boxes
// below: one placed by a box above the scroller isn't scrolled by it.
type containing struct{ absolute, fixed bool }

func (c containing) in(st *computed.Computed) containing {
	return containing{
		absolute: c.absolute || st.HoldsAbsolute(),
		fixed:    c.fixed || st.HoldsFixed(),
	}
}

func (c containing) places(st *computed.Computed) bool {
	switch st.Position {
	case computed.Absolute:
		return c.absolute
	case computed.FixedPosition:
		return c.fixed
	case computed.Static, computed.Relative, computed.Sticky:
	}

	return true
}

// under takes the boxes b holds, as collect sorts them; past says they lie
// after a line-clamp's last line, where only positioned ones are drawn.
func (w *heldWalk) under(b *box.Box, around containing, past bool) {
	if skipsContents(b) {
		return
	}
	if b.FloatsAhead {
		w.across(b, around, past)
		return
	}

	for _, c := range slices.Backward(b.Children) {
		if w.done(b.HeldRise) {
			return
		}
		if !w.done(c.Rise) {
			w.take(c, b, around, past)
		}
	}
}

// across is under for a box with floats ahead of their lines: the last box is not in the last
// child, so each is walked by itself.
func (w *heldWalk) across(b *box.Box, around containing, past bool) {
	for _, c := range b.Children {
		in := heldWalk{p: w.p}
		in.take(c, b, around, past)
		if in.last == nil {
			continue
		}
		if w.last == nil || paintOrder(in.last, in.z, w.last, w.z) > 0 {
			w.last, w.z = in.last, in.z
		}
	}
}

// take takes c, a child of b, after the boxes c holds, which come later.
func (w *heldWalk) take(c, b *box.Box, around containing, past bool) {
	st := shown(c)
	around.absolute = around.absolute || c.InPositionedInline()
	how, z := w.p.placingOf(c, st, b)
	if how == standsNowhere {
		return
	}
	if how == standsThrough {
		w.under(c, around, past || c.Discarded)
		return
	}
	if !around.places(st) {
		return
	}

	if how != standsWhole || c.Discarded {
		w.under(c, around.in(st), past || c.Discarded)
	}

	hoisted := how == standsWhole || how == standsInPlace
	drawn := !c.Discarded && (!past || st.Position != computed.Static)
	if hoisted && drawn {
		w.found(c, z)
	}
}

// barred reports a box that may have scrollbars or a resizer to draw.
func barred(b *box.Box) bool {
	st := shown(b)
	return scrolls(st) || st.Resizable()
}

// coversContent reports a scroller whose bars or resizer lie over what it
// scrolls. Bars in a gutter are drawn with their box's own pass, as
// Chrome's classic ones.
func coversContent(b *box.Box) bool {
	st := shown(b)
	if st.Resizable() {
		return true
	}
	if st.ScrollbarNone || !st.ScrollbarOverlay && b.Scrollbar != (geom.Vec2{}) {
		return false
	}

	bars := BarsOf(b, geom.Vec2{})
	return bars.V || bars.H
}

// takeBars leaves to p's order the bars of the scrollers whose turn comes
// later, and returns the others, which the pass draws at its end.
func (p *painter) takeBars(scrollers []entry, alpha float32) []entry {
	o := p.barOrder
	if o == nil {
		return scrollers
	}

	var own []entry
	for _, s := range scrollers {
		_, later := o.places[s.b]
		switch {
		case !later:
			own = append(own, s)
		case !o.drawn:
			o.waiting = append(o.waiting, waitingBars{scroller: s, alpha: alpha})
		}
	}

	return own
}

// barsApart is scrollers, those of the pass of root, without root itself, then root alone:
// its bars lie over all the pass draws, the others' under the positioned boxes, which may
// cover them.
func barsApart(scrollers []entry, root *box.Box) ([]entry, []entry) {
	at := slices.IndexFunc(scrollers, func(s entry) bool { return s.b == root })
	if at < 0 {
		return scrollers, nil
	}
	others := slices.Concat(scrollers[:at], scrollers[at+1:])

	return others, scrollers[at : at+1]
}

// barsAfter draws the bars that come after the entry at, in their turn.
func (p *painter) barsAfter(at int) {
	o := p.barOrder
	if o == nil {
		return
	}

	var due []waitingBars
	for _, w := range o.waiting {
		if o.places[w.scroller.b].after == at {
			due = append(due, w)
		}
	}
	slices.SortFunc(due, func(a, b waitingBars) int {
		return o.places[a.scroller.b].turn - o.places[b.scroller.b].turn
	})
	for _, w := range due {
		p.scrollbars([]entry{w.scroller}, w.alpha)
	}
}
