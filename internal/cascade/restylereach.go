package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// movedStates are the states of n that changed since css last styled it.
func movedStates(n *dom.Node) dom.State {
	data := dom.Data(n)
	if data.Dirty&dom.DirtyState == 0 {
		return 0
	}
	return dom.StateOf(n) ^ data.StyledState
}

// reaches adds to r.reach the subjects of the selectors that read one of
// the states moved on n, before a sibling combinator (beside) or above
// their subject, where n has what the compounds reading it name and no
// @media rule has the selector's rule off.
func (r *restyler) reaches(n *dom.Node, moved dom.State, beside bool) {
	for si, s := range r.sheets {
		var off []bool
		if r.m.off != nil {
			off = r.m.off[si]
		}
		x := indexed(s)
		for i := range x.reads {
			rd := &x.reads[i]
			if rd.states&moved != 0 && rd.beside == beside && (off == nil || !off[rd.rule]) && rd.names(n) {
				r.reach = append(r.reach, rd.subject)
			}
		}
	}
}

// anchor flags, before the tree under n is styled, the elements whose
// :has() a change may turn: round an element whose class, id, attribute
// or state some :has() reads changed, and round one whose children
// changed (flagAround). An element never styled is left with what is
// under it: it is styled whole, and its parent's children changed. Not so in
// a hidden part, under an element that shows no box: what has no style there
// may be no newcomer, and turn a :has() above that part or before it. A part whose
// children changed need not be looked into: flagAround asked every :has() round it. An
// element that is never drawn is such a part, and so is what one covers.
func (r *restyler) anchor(n *dom.Node, inHidden bool) {
	data := dom.Data(n)
	dirty := r.dirtyOf(n, data)
	inHidden = inHidden || dom.Undrawn(n)
	if data.Style == nil && !inHidden {
		return
	}
	hidden := inHidden || hidesBelow(n, data.Style)
	tree := dirty&dom.DirtyTree != 0
	turn := turning{moved: movedStates(n)}
	if tree {
		turn.changed = data.Changed
	}
	kids := tree && slices.Contains(data.Changed, dom.Children)
	if kids {
		r.flagAround(n, turning{kids: true})
	}
	if turn.moved&r.hasStates != 0 || slices.ContainsFunc(turn.changed, r.readInHas) {
		r.flagAround(n, turn)
	}
	if turn.moved&r.hasAwayStates != 0 || slices.ContainsFunc(turn.changed, r.readAwayInHas) {
		r.flagUnder(n, turn)
	}
	if dirty&dom.DirtyDescendant == 0 {
		return
	}
	for marked := dom.MarkedOf(n); marked.More(); {
		c := marked.Child()
		if !c.IsText() {
			r.anchor(c, hidden && !kids)
		}
	}
}

// flagTurned flags the elements under root whose :has() turned (anchor).
func (r *restyler) flagTurned(root *dom.Node) {
	r.looked = map[lookedAt]bool{}
	r.anchor(root, false)
	r.looked = nil
}

// forgetAnswers drops, under root, the answers to the :has() of the sheets that went.
func (r *restyler) forgetAnswers(root *dom.Node) {
	live := map[*selectors.Selector]bool{}
	for _, s := range r.sheets {
		for _, h := range indexed(s).has {
			live[&h.asked[0]] = true
		}
	}
	dom.WalkStyled(root, func(n *dom.Node) bool {
		selectors.ForgetAnswers(n, live)
		return true
	})
}

// flagAround flags for their :has() the ancestors of e, and when some
// :has() reads after its element, the elements before e and before each
// ancestor, for what changed on e (turn); when e's children changed, e
// itself too, and its children.
func (r *restyler) flagAround(e *dom.Node, turn turning) {
	if turn.kids {
		r.flag(e, false, turn)
		if r.hasBeside {
			for c := range dom.ChildrenOf(e) {
				if !c.IsText() {
					r.flag(c, true, turn)
				}
			}
		}
	}
	for x := e; x != nil; x = x.Parent() {
		if x != e {
			r.flag(x, false, turn)
		}
		if r.hasBeside {
			for b := dom.PreviousSibling(x); b != nil; b = dom.PreviousSibling(b) {
				if !b.IsText() {
					r.flag(b, true, turn)
				}
			}
		}
	}
}

// flag has a restyled for its :has() when a has what one reading below
// it (beside unset), or after it, is on, that what changed (turn) can
// turn and did, in a rule no @media rule has off. Children added or
// removed can turn any of them: an element looked at for that is not
// looked at again in the pass.
func (r *restyler) flag(a *dom.Node, beside bool, turn turning) {
	looked := lookedAt{element: a, beside: beside}
	if r.looked[looked] {
		return
	}
	if turn.kids {
		r.looked[looked] = true
	}
	for si, s := range r.sheets {
		var off []bool
		if r.m.off != nil {
			off = r.m.off[si]
		}
		x := indexed(s)
		for i := range x.has {
			h := &x.has[i]
			if h.beside != beside || off != nil && off[h.rule] || !h.turnedBy(turn) || !h.names(a) {
				continue
			}
			if selectors.Turned(h.asked, a) {
				dom.Invalidate(a, ":has")
				return
			}
		}
	}
}

// lookedAt is an element flag has looked at for its :has() reading below it, or
// after it (beside).
type lookedAt struct {
	element *dom.Node
	beside  bool
}

// flagUnder flags for their :has() the elements under e's parent, the
// elements after e and theirs included, where an :is() in a :has() reads
// what changed on e (turn) above or before them.
func (r *restyler) flagUnder(e *dom.Node, turn turning) {
	top := e
	if p := e.Parent(); p != nil {
		top = p
	}
	top.Walk(func(a *dom.Node) bool {
		if a.IsText() || dom.Data(a).Style == nil {
			return false
		}
		r.flag(a, false, turn)
		if r.hasBeside {
			r.flag(a, true, turn)
		}
		return true
	})
}

// readAwayInHas reports whether an :is() in some :has() reads the class,
// id or attribute a dom.Pipeline.Changed key names away from its subject.
func (r *restyler) readAwayInHas(key string) bool {
	return slices.ContainsFunc(r.sheets, func(s *rules.Sheet) bool { return indexed(s).hasAway[key] })
}

// readInHas reports whether some :has() reads the class, id or attribute
// a dom.Pipeline.Changed key names.
func (r *restyler) readInHas(key string) bool {
	return slices.ContainsFunc(r.sheets, func(s *rules.Sheet) bool { return indexed(s).hasKeys[key] })
}

// reached reports whether n may be the subject of a selector in r.reach.
func (r *restyler) reached(n *dom.Node) bool {
	return slices.ContainsFunc(r.reach, func(c *selectors.Compound) bool { return selectors.Names(c, n) })
}

// movesSiblings reports whether a class, an id or an attribute that
// changed on c, not restyled yet, is read before a sibling combinator.
func (r *restyler) movesSiblings(c *dom.Node) bool {
	if c.IsText() {
		return false
	}
	data := dom.Data(c)
	if r.dirtyOf(c, data)&dom.DirtyTree == 0 {
		return false
	}
	for _, k := range data.Changed {
		for _, sh := range r.sheets {
			if indexed(sh).beside[k] {
				return true
			}
		}
	}
	return false
}

// names has the descendants of the element visited that the selectors
// reading one of changed above their subjects can match restyled
// (namedBy).
func (r *restyler) names(changed []string) {
	for _, k := range changed {
		for _, sh := range r.sheets {
			if s := indexed(sh).subjects[k]; s != nil {
				r.named = append(r.named, s)
			}
		}
	}
}

// namedBy reports whether n can be the subject of a selector reading what
// changed on an element above it, with the names it needs there above n.
func (r *restyler) namedBy(n *dom.Node) bool {
	return slices.ContainsFunc(r.named, func(s *subjects) bool { return s.holds(n, r.m.anc) })
}

// deepFrom is the first of n's children whose subtree is restyled for a
// child added or removed, moved when one was and its subtree is not
// restyled whole anyway; -1 for none.
func (r *restyler) deepFrom(n *dom.Node, data *dom.Pipeline, moved bool) int {
	if !moved || !r.siblings && r.places == 0 {
		return -1
	}
	return r.movedFrom(n, data.FirstMoved)
}

// movesAll reports whether a child of n added or removed can move what
// the selectors read of the place of any of its children: a place counted
// from the last, or being the only one, which only a parent of one or
// two elements left can change.
func (r *restyler) movesAll(n *dom.Node) bool {
	if r.places&selectors.PlaceBefore != 0 {
		return true
	}
	if r.places&selectors.PlaceOnly == 0 {
		return false
	}
	elements := 0
	for c := range dom.ChildrenOf(n) {
		if !c.IsText() {
			elements++
		}
	}
	return elements <= 2
}

// movedFrom is the first of n's children whose subtree a child added or
// removed from place first restyles: that one and those after it, which
// a sibling combinator reaches and whose place from the first moved; and
// the element before them too when a selector reads whether a child is
// the last.
func (r *restyler) movedFrom(n *dom.Node, first int) int {
	if r.places&selectors.PlaceLast == 0 {
		return first
	}

	place, before := first-1, dom.LastChild(n)
	if moved := dom.ChildAt(n, first); moved != nil {
		before = dom.PreviousSibling(moved)
	} else {
		place = dom.ChildCount(n) - 1
	}
	for before != nil && before.IsText() {
		place, before = place-1, dom.PreviousSibling(before)
	}
	if before != nil && slices.ContainsFunc(r.lastOn, func(s *subjects) bool { return s.holds(before, nil) }) {
		return place
	}

	return first
}

// readAbove reports whether some sheet reads one of changed above an
// element in a way that restyles everything under it (index.above), or
// it is an attribute an element's descendants are hinted by.
func (r *restyler) readAbove(changed []string) bool {
	for _, k := range changed {
		for _, sh := range r.sheets {
			if indexed(sh).above[k] {
				return true
			}
		}
		if hintsBelow(r.hintings, k) || handedDown[k] {
			return true
		}
	}
	return false
}

// closedSlot reports whether n is held by a closed details other than as
// its first summary: Chrome shows none of that, whatever its display.
func closedSlot(n *dom.Node) bool {
	p := n.Parent()
	if p == nil || p.Behaviour() != dom.Disclosure {
		return false
	}
	if _, open := p.Attr("open"); open || dom.StateOf(p).Has(dom.Open) {
		return false
	}

	return dom.FirstDiscloser(p) != n
}
