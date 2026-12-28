package layout

import (
	"maps"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// ImplicitAnchors gives layout each element's implicit anchor, the
// element whose popover it is shown by, nil for none: position-anchor's
// auto, and its normal for a popover, read it.
func ImplicitAnchors(f func(*dom.Node) *dom.Node) Option { return func(t *tree) { t.implicit = f } }

// maxAnchorPasses bounds the layouts one Layout runs for anchors placed
// by anchors placed by anchors.
const maxAnchorPasses = 4

// anchoring is what the elements positioned by anchors read of them,
// between layouts: each one's anchors where the last layout placed them.
type anchoring struct {
	of map[*dom.Node]*anchorsOf
}

// anchorsOf is one positioned element's anchors, their border boxes in
// its containing block's border box, as its containing block lays it
// out. A name it reads that no acceptable anchor has is missing.
type anchorsOf struct {
	named map[string]rect
	// def is the default anchor's, and implicit the implicit anchor's.
	def, implicit       rect
	hasDef, hasImplicit bool
	// hidden is set when the default anchor is clipped out of sight by
	// what scrolls or clips it below the containing block.
	hidden bool
	// shift is how far the default anchor's drawn box stands from where
	// the flow put it by the sticky offsets of it and its ancestors below
	// the containing block. The anchored box is drawn that far from where
	// its layout counts in scrollable overflow; the scroll an anchor
	// followed counts, as Chrome lays the box out again once a scroll
	// ends.
	shift geom.Vec2
}

func (a *anchorsOf) equal(o *anchorsOf) bool {
	if a == nil || o == nil {
		return a == o
	}
	return maps.Equal(a.named, o.named) && a.def == o.def && a.hasDef == o.hasDef && a.hidden == o.hidden &&
		a.implicit == o.implicit && a.hasImplicit == o.hasImplicit && a.shift == o.shift
}

// anchorUser reports whether a positioned element of style st reads
// anchors: by anchor() or anchor-size(), position-area, anchor-center, a
// fallback, or a default anchor it hides with.
func anchorUser(st *computed.Computed) bool {
	a := &st.Anchoring
	if a.Area.Set || len(a.Tries) > 0 || a.Anchor == computed.AnchorNamed || a.Anchor == computed.AnchorAuto ||
		st.AlignSelf.Position() == computed.AlignAnchorCenter || st.JustifySelf.Position() == computed.AlignAnchorCenter {
		return true
	}
	return slices.ContainsFunc(anchoredLengths(st), computed.Length.Anchored)
}

func anchoredLengths(st *computed.Computed) []computed.Length {
	return []computed.Length{st.Inset.Top, st.Inset.Right, st.Inset.Bottom, st.Inset.Left,
		st.Size.Width, st.Size.Height, st.MinSize.Width, st.MinSize.Height, st.MaxSize.Width, st.MaxSize.Height,
		st.Margin.Top, st.Margin.Right, st.Margin.Bottom, st.Margin.Left}
}

// names are the anchor names st and its fallbacks read.
func names(st *computed.Computed) []string {
	var out []string
	add := func(s *computed.Computed) {
		if s.Anchoring.Anchor == computed.AnchorNamed {
			out = append(out, s.Anchoring.AnchorName)
		}
		for _, l := range anchoredLengths(s) {
			if l.Anchored() {
				c := l.Calc.Value()
				c.Anchors(func(fn computed.AnchorFn) {
					if fn.Name != "" {
						out = append(out, fn.Name)
					}
				})
			}
		}
	}
	add(st)
	for _, t := range st.Anchoring.Tries {
		add(t)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// anchorsFor works out, from the laid-out tree out, the anchors of the
// positioned element whose box is b: for each name it reads, the last
// acceptable anchor of that name in tree order, where the scroll b
// follows put it.
func (t *tree) anchorsFor(out *box.Tree, b *box.Box, idx *anchorIndex) *anchorsOf {
	st := b.Style
	cb := containingBox(b)
	origin := cbOrigin(cb, st.Position)
	if e := placingInline(b, cb); e != nil {
		cb = out.Of[e]
		origin = cbOrigin(blockRound(cb), st.Position)
	}
	implicit := t.implicitAnchor(out, b, cb, idx)
	def := defaultAnchor(b, cb, implicit, idx)
	at := func(a *box.Box) rect {
		r := a.Rect()
		back := scrollBack(a, def, cb, st.Position)
		r.X, r.Y = r.X-origin.X+back.X, r.Y-origin.Y+back.Y
		if cb != nil && cb.Style != nil && cb.Style.Mode.Vertical() {
			// the containing block lays its boxes out in its own frame
			r = unturnRect(r, size{cb.Size.X, cb.Size.Y}, cb.Style.Mode)
		}
		return fromRect(r)
	}
	res := &anchorsOf{named: map[string]rect{}}
	for _, name := range names(st) {
		if a := idx.last(b, cb, name); a != nil {
			res.named[name] = at(a)
		}
	}
	if implicit != nil {
		res.implicit, res.hasImplicit = at(implicit), true
	}
	if def != nil {
		res.def, res.hasDef = at(def), true
		res.hidden = clippedAway(def, cb)
		res.shift = anchorShift(def, cb)
	}
	return res
}

// anchorShift is how far def's drawn box stands from where the flow put
// it under cb by the sticky offsets of it and its ancestors below cb.
func anchorShift(def, cb *box.Box) geom.Vec2 {
	var stuck geom.Vec2
	for x := def; x != nil && x != cb; x = above(x, cb) {
		if isSticky(x) {
			stuck = stuck.Add(x.Sticky)
		}
	}
	return stuck
}

// implicitAnchor is the box of b's implicit anchor element, nil without
// one b, positioned in cb, may be anchored to.
func (t *tree) implicitAnchor(out *box.Tree, b, cb *box.Box, idx *anchorIndex) *box.Box {
	if t.implicit == nil {
		return nil
	}
	e := t.implicit(b.Node)
	if e == nil {
		return nil
	}
	a := out.Of[e]
	if a == nil || !acceptable(b, cb, a, idx.order) {
		return nil
	}
	return a
}

// defaultAnchor is the box of b's default anchor, positioned in cb: the
// one position-anchor names, or the implicit anchor under
// position-anchor: auto, or under a position-area with no name.
func defaultAnchor(b, cb, implicit *box.Box, idx *anchorIndex) *box.Box {
	a := &b.Style.Anchoring
	switch a.Anchor {
	case computed.AnchorNamed:
		return idx.last(b, cb, a.AnchorName)
	case computed.AnchorAuto:
		return implicit
	case computed.AnchorNormal:
		if a.Area.Set {
			return implicit
		}
	case computed.AnchorNone:
	}
	return nil
}

// scrollBack is how far anchor a's drawn box moves back, along each axis,
// to undo the scroll a positioned element in cb does not follow, as CSS
// Anchor Positioning compensates for scroll and Chrome 158 does: the
// element follows the scroll containers of its default anchor def, so an
// anchor sharing def's nearest one along an axis stays where it is
// drawn, and any other, or every anchor without a default, stands
// where the flow put it.
func scrollBack(a, def, cb *box.Box, p computed.Position) geom.Vec2 {
	if a == def {
		return geom.Vec2{}
	}
	scrolled := scrolledBetween(a, cb, p)
	var back geom.Vec2
	if def == nil || scrollerBelow(a, cb, overflowAcross) != scrollerBelow(def, cb, overflowAcross) {
		back.X = scrolled.X
	}
	if def == nil || scrollerBelow(a, cb, overflowDown) != scrollerBelow(def, cb, overflowDown) {
		back.Y = scrolled.Y
	}
	return back
}

// scrollerBelow is the nearest box above a and below cb that scrolls
// along the axis overflow reads, nil when none does.
func scrollerBelow(a, cb *box.Box, overflow func(*computed.Computed) computed.Overflow) *box.Box {
	for x := above(a, cb); x != nil && x != cb; x = above(x, cb) {
		if x.Style != nil && scrollContainer(overflow(x.Style)) {
			return x
		}
	}
	return nil
}

// scrolledBetween is how far the scroll containers above a and below cb
// scrolled, with cb's own when it is the viewport holding a fixed box
// in place.
func scrolledBetween(a, cb *box.Box, p computed.Position) geom.Vec2 {
	var by geom.Vec2
	for x := above(a, cb); x != nil && x != cb; x = above(x, cb) {
		if x.Style != nil && isScrollContainer(x.Style) {
			by = by.Add(x.Scroll)
		}
	}
	if cb != nil && cb.Kind == box.Viewport && p == computed.FixedPosition {
		by = by.Add(cb.Scroll)
	}
	return by
}

// anchorIndex is a laid-out tree's boxes in tree order, and those of
// each anchor name.
type anchorIndex struct {
	order map[*box.Box]int
	named map[string][]*box.Box
}

func indexAnchors(root *box.Box) *anchorIndex {
	idx := &anchorIndex{order: map[*box.Box]int{}, named: map[string][]*box.Box{}}
	var walk func(b *box.Box)
	walk = func(b *box.Box) {
		idx.order[b] = len(idx.order)
		if b.Kind == box.Element && b.Style != nil {
			for _, name := range b.Style.Anchoring.Names {
				idx.named[name] = append(idx.named[name], b)
			}
		}
		for _, c := range b.Children {
			walk(c)
		}
	}
	if root != nil {
		walk(root)
	}
	return idx
}

// last is the last box in tree order named name that b, placed in cb,
// may be anchored to.
func (idx *anchorIndex) last(b, cb *box.Box, name string) *box.Box {
	var found *box.Box
	for _, a := range idx.named[name] {
		if acceptable(b, cb, a, idx.order) && inScope(a, b, name) &&
			(found == nil || idx.order[a] > idx.order[found]) {
			found = a
		}
	}
	return found
}

// acceptable reports whether b, positioned in cb, may be anchored to a,
// as CSS Anchor Positioning's acceptable anchor element: neither b nor
// under it, under cb, and laid out before b: no box between a and cb is
// positioned in cb after b in tree order.
func acceptable(b, cb, a *box.Box, order map[*box.Box]int) bool {
	if a == b || a.Style == nil || a.Style.Display == computed.DisplayNone {
		return false
	}
	for x := a; x != nil; x = above(x, cb) {
		if x == b {
			return false
		}
		if x == cb {
			return true
		}
		if x.Kind == box.Element && x.Style != nil && outOfFlow(x.Style.Position) && placedIn(x, cb) &&
			order[x] > order[b] {
			return false
		}
	}
	return cb == nil
}

// inScope reports whether a's name is in scope for b: no anchor-scope
// above a keeps the name to a subtree b is out of.
func inScope(a, b *box.Box, name string) bool {
	for s := a; s != nil; s = s.Parent {
		if s.Style == nil || s.Kind != box.Element {
			continue
		}
		sc := &s.Style.Anchoring
		if sc.Scope == computed.ScopeAll || sc.Scope == computed.ScopeNames && slices.Contains(sc.ScopeNames, name) {
			for x := b; x != nil; x = x.Parent {
				if x == s {
					return true
				}
			}
			return false
		}
	}
	return true
}

// above is the box over x on the way up to cb. It is cb itself where cb is an inline element
// that places boxes and x is in it, or stands in the lines that hold cb: Chrome takes an
// anchor from all of those lines.
func above(x, cb *box.Box) *box.Box {
	if cb == nil || cb.Node == nil || cb.Style == nil || cb.Style.Display != computed.Inline {
		return x.Parent
	}
	// a block in cb cuts it into parts, each a box of its own
	inPart := x.Parent != nil && x.Parent.Node == cb.Node
	if inPart || x.HeldBetween(cb.Node) || sharesLines(x, cb) {
		return cb
	}

	return x.Parent
}

// sharesLines reports whether x stands in the lines that hold inline, or floats among them:
// no block stands between the two in their container.
func sharesLines(x, inline *box.Box) bool {
	container := elementRound(inline)
	if x.Node == nil || container == nil || elementRound(x) != container {
		return false
	}
	from, to := childOf(container.Node, x.Node), childOf(container.Node, inline.Node)
	if from == nil || to == nil || outOfFlow(styleOf(from).Position) || breaksLines(from) {
		return false
	}

	return noBlockBetween(from, to) || noBlockBetween(to, from)
}

// elementRound is the box of the nearest element that is no inline above b.
func elementRound(b *box.Box) *box.Box {
	round := b.Parent
	for round != nil && (round.Node == nil || isInline(round.Node)) {
		round = round.Parent
	}

	return round
}

// childOf is the child of container that is e or holds it, nil for none.
func childOf(container, e *dom.Node) *dom.Node {
	for e != nil && dom.DrawnIn(e) != container {
		e = dom.DrawnIn(e)
	}

	return e
}

// noBlockBetween reports whether to comes after from, or is it, with no block between them.
func noBlockBetween(from, to *dom.Node) bool {
	for n := from; n != nil; n = dom.NextSibling(n) {
		if n == to {
			return true
		}
		if breaksLines(n) {
			return false
		}
	}

	return false
}

// breaksLines reports whether n is a block in the flow, which ends the lines before it.
func breaksLines(n *dom.Node) bool {
	if n.IsText() {
		return false
	}
	st := styleOf(n)
	if st.Display == computed.DisplayNone || st.Display == computed.Contents {
		return false
	}

	return st.Float == computed.FloatNone && !outOfFlow(st.Position) && isBlockLevel(st)
}

// placedIn reports whether cb places x, an absolutely or fixed positioned box.
func placedIn(x, cb *box.Box) bool {
	claims := containingBox(x)
	if inline := placingInline(x, claims); inline != nil {
		return cb != nil && cb.Node == inline
	}

	return claims == cb
}

// placingInline is the positioned inline element that places b, a box no box nearer than
// cb claims, nil where cb itself places b.
func placingInline(b, cb *box.Box) *dom.Node {
	if b.Style.Position != computed.Absolute {
		return nil
	}
	for a := b; a != nil && a != cb; a = a.Parent {
		if e := a.PositionedInline(); e != nil {
			return e
		}
	}

	return nil
}

// blockRound is the block an inline element's box hangs in, through the inline elements round
// it, from which what the element places is measured: that of its lines, or the container of
// the blocks that cut it.
func blockRound(inline *box.Box) *box.Box {
	block := inline.Parent
	for block != nil && block.Kind == box.Element && block.Style.Display == computed.Inline {
		block = block.Parent
	}

	return block
}

// containingBox is the box b, absolutely or fixed positioned, is laid
// out in: the nearest that claims it, the Viewport, or nil for the
// initial containing block. Inline elements are passed by (placingInline).
func containingBox(b *box.Box) *box.Box {
	for a := b.Parent; a != nil; a = a.Parent {
		if a.Kind == box.Viewport {
			return a
		}
		if a.Kind == box.Element && a.Style != nil && containingBlockClaims(a.Style).take(b.Style.Position) {
			return a
		}
	}
	return nil
}

// cbOrigin is where, in the root's space as drawn, the origin of the
// space cb lays a box positioned p out in stands: its border box's
// top-left, before its own scrolling; a scrolled viewport holds a fixed
// box in place.
func cbOrigin(cb *box.Box, p computed.Position) geom.Vec2 {
	if cb == nil {
		return geom.Vec2{}
	}
	r := cb.Rect()
	at := geom.V2(r.X, r.Y)
	if cb.Kind == box.Viewport && p == computed.FixedPosition {
		return at
	}
	return at.Sub(cb.Scroll)
}

// clippedAway reports whether a is out of sight in a box between it and
// cb that clips: what it scrolls or hides leaves none of a showing.
func clippedAway(a, cb *box.Box) bool {
	r := a.Rect()
	for x := above(a, cb); x != nil && x != cb; x = above(x, cb) {
		if x.Style == nil || x.Kind != box.Element && x.Kind != box.Viewport {
			continue
		}
		if x.Style.Overflow.Width == computed.Visible && x.Style.Overflow.Height == computed.Visible {
			continue
		}
		port := scrollport(x)
		at := x.Rect()
		port.X, port.Y = port.X+at.X, port.Y+at.Y
		if r.X >= port.X+port.W || r.X+r.W <= port.X || r.Y >= port.Y+port.H || r.Y+r.H <= port.Y {
			return true
		}
	}
	return false
}

// refreshAnchors works out again, from the tree out laid out with them,
// the anchors of each element that reads them, and lists the elements
// whose anchors moved.
func (t *tree) refreshAnchors(out *box.Tree, a *anchoring) []*dom.Node {
	var moved []*dom.Node
	idx := indexAnchors(out.Root)
	for e := range a.of {
		b := out.Of[e]
		if b == nil || b.Style == nil || !outOfFlow(b.Style.Position) || !anchorUser(b.Style) {
			delete(a.of, e)
			continue
		}
		now := t.anchorsFor(out, b, idx)
		if !now.equal(a.of[e]) {
			a.of[e] = now
			moved = append(moved, e)
		}
	}
	return moved
}
