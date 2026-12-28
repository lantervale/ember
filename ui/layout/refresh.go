package layout

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// Refresh brings a laid-out tree up to date with what can change without a layout: the
// kept scroll offsets, clamped and copied into Box.Scroll, and the sticky boxes they move,
// with the fixed ones a scrolled viewport holds in place.
// It is for a frame in which no node is dirty and the viewport is the same, visits only
// the tree's Live boxes, and reports whether any of them moved, and whether the only
// move was the viewport's own scroll: a frame that places the page's last drawing
// again, scrolled (decision 0286).
func Refresh(t *box.Tree, _ *dom.Node) (bool, bool) {
	if t == nil || t.Root == nil {
		return false, false
	}
	moved, viewportOnly := false, true
	for i, b := range t.Live {
		refreshBox(b)
		now := [2]geom.Vec2{b.Scroll, b.Sticky}
		if now == t.Applied[i] {
			continue
		}
		if b != t.Root || b.Kind != box.Viewport || now[1] != t.Applied[i][1] {
			viewportOnly = false
			t.Shifted = true
			t.Moved = append(t.Moved, b)
			if b.Kind != box.Viewport && now[0] != t.Applied[i][0] {
				t.ScrollerMoved = true
			}
		} else {
			t.ViewportScrolled = true
		}
		t.Applied[i] = now
		moved = true
	}

	return moved, moved && viewportOnly
}

// Settle takes what t noted of its moves since the last frame, for the
// Document to act on, and clears it: whether the viewport scrolled,
// whether another scroller did, and the other live boxes that moved, over
// every Refresh since.
func Settle(t *box.Tree) (bool, bool, []*box.Box) {
	if t == nil {
		return false, false, nil
	}
	viewportScrolled, scrollerMoved, moved := t.ViewportScrolled, t.ScrollerMoved, t.Moved
	t.ViewportScrolled, t.ScrollerMoved, t.Shifted, t.Moved = false, false, false, nil

	return viewportScrolled, scrollerMoved, moved
}

// collectLive refreshes every box below b, as a fresh layout leaves them, and gathers
// the live ones and their offsets into the tree. Under a still node the live boxes are
// those gathered last time, refreshed.
func (t *tree) collectLive(b *box.Box) {
	n := t.nodeOf(b)
	if n != nil && n.still {
		for _, l := range n.liveBelow {
			refreshBox(l)
			t.live(l)
		}
		return
	}
	from := len(t.out.Live)
	_, past := scrolledPast(b)
	moves := isSticky(b) || held(b) != nil || past
	if scrollsItself(b) && b.Style != nil && isScrollContainer(b.Style) || moves {
		refreshBox(b)
		t.live(b)
	}
	for _, c := range b.Children {
		t.collectLive(c)
	}
	if n != nil {
		n.liveBelow = append(n.liveBelow[:0], t.out.Live[from:]...)
	}
}

// live adds b to the tree's live boxes, with its offsets as applied.
func (t *tree) live(b *box.Box) {
	t.out.Live = append(t.out.Live, b)
	t.out.Applied = append(t.out.Applied, [2]geom.Vec2{b.Scroll, b.Sticky})
}

// nodeOf is the node whose own box b is, nil for any other box.
func (t *tree) nodeOf(b *box.Box) *node {
	if b.Node == nil || t.nodes == nil {
		return nil
	}
	n := t.nodes[b.Node]
	if n == nil || n.box != b {
		return nil
	}

	return n
}

func isSticky(b *box.Box) bool { return b.Style != nil && b.Style.Position == computed.Sticky }

func isFixed(b *box.Box) bool {
	return b.Kind == box.Element && b.Style != nil && b.Style.Position == computed.FixedPosition
}

// scrollsItself reports whether b's node's scroll offset is b's own: an
// element's, but for the root's under a viewport that scrolls, where it is
// the viewport's.
func scrollsItself(b *box.Box) bool {
	if b.Node == nil {
		return false
	}
	return b.Kind == box.Viewport || b.Kind == box.Element && (b.Parent == nil || b.Parent.Kind != box.Viewport)
}

// held is the scrolling viewport a fixed box stays put in, nil for any
// other box: one in no such viewport, inside a fixed box, which holds it
// already, or inside a transformed or filtered one, its containing block.
func held(b *box.Box) *box.Box {
	if !isFixed(b) {
		return nil
	}
	top := b.Parent
	for ; top != nil && top.Parent != nil; top = top.Parent {
		if isFixed(top) || top.Kind == box.Element && top.Style != nil && top.Style.HoldsFixed() {
			return nil
		}
	}
	if top == nil || top.Kind != box.Viewport {
		return nil
	}
	return top
}

// scrolledPast is how far the elements that scroll between b, absolutely or fixed
// positioned, and its containing block scrolled, which b stays put in as Chrome's, and
// whether there is such an element. The root's scroll is the viewport's, which held
// answers for.
func scrolledPast(b *box.Box) (geom.Vec2, bool) {
	if b.Kind != box.Element || b.Style == nil ||
		b.Style.Position != computed.Absolute && b.Style.Position != computed.FixedPosition {
		return geom.Vec2{}, false
	}
	absolute := b.Style.Position == computed.Absolute
	var by geom.Vec2
	past := false
	for a := b; a.Parent != nil && a.Parent.Parent != nil; a = a.Parent {
		if absolute && a.InPositionedInline() {
			break
		}
		round := a.Parent
		if round.Kind != box.Element && round.Kind != box.AnonymousBlock {
			break
		}
		st := round.Style
		if st == nil {
			continue
		}
		if st.HoldsFixed() || isFixed(round) || absolute && st.Position != computed.Static {
			break
		}
		if isScrollContainer(st) {
			by, past = by.Add(round.Scroll), true
		}
	}
	return by, past
}

// refreshBox brings b's scroll offset up to date, and how far it moved as
// a sticky box, as a fixed one in a viewport that scrolled, or as one the elements it
// is placed past scrolled.
func refreshBox(b *box.Box) {
	if scrollsItself(b) {
		b.Scroll = clampScroll(b)
		dom.Data(b.Node).SetScroll(b.Scroll)
	}
	moved, ok := geom.Vec2{}, false
	if isSticky(b) {
		moved, ok = stickyOffset(b), true
	} else if v := held(b); v != nil {
		moved, ok = v.Scroll, true
	}
	if by, past := scrolledPast(b); past {
		moved, ok = moved.Add(by), true
	}
	if ok {
		b.Pos = b.Pos.Sub(b.Sticky).Add(moved)
		b.Sticky = moved
	}
}

// scrollport is a box's padding box less its scrollbar gutter, in its own space.
func scrollport(b *box.Box) geom.Rect {
	g := b.Scrollbar
	return geom.Rect{
		X: b.Border.Left, Y: b.Border.Top,
		W: b.Size.X - b.Border.Horizontal() - g.X,
		H: b.Size.Y - b.Border.Vertical() - g.Y,
	}
}

// clampScroll is a scroll container's kept offset within its scrollable overflow beyond
// the scrollport; anything else does not scroll, nor does an axis the container clips.
func clampScroll(b *box.Box) geom.Vec2 {
	if b.Style == nil || !isScrollContainer(b.Style) || b.Style.Display == computed.DisplayNone {
		return geom.Vec2{}
	}
	port := scrollport(b)
	off := box.ClampScroll(dom.Data(b.Node).Scroll(), b.ScrollStart, b.Content, geom.V2(port.W, port.H))

	return stilled(off, b.ScrollStart, b.Style)
}

// stilled is off with each axis st does not scroll along held at its start: a scroll
// container with overflow: clip on one axis scrolls nothing there, as Chrome.
func stilled(off, start geom.Vec2, st *computed.Computed) geom.Vec2 {
	if !scrollContainer(st.Overflow.Width) {
		off.X = start.X
	}
	if !scrollContainer(st.Overflow.Height) {
		off.Y = start.Y
	}
	return off
}

// placedAt is a box's border box top-left in the root's space before scrolling, under
// the boxes above it as they stand, stuck ones moved: a sticky box's own move counts
// from there.
func placedAt(b *box.Box) geom.Vec2 {
	var p geom.Vec2
	for x := b; x != nil; x = x.Parent {
		p = p.Add(x.Pos)
	}
	return p
}

// stickyOffset is how far a sticky box moves from its place under its ancestors, stuck
// ones moved, to keep its insets
// from the edges of its nearest scroll container's scrollport, found along each axis (the
// root's box when there is none, and a container that clips an axis counts for the other
// alone), without leaving its parent's content box; a table cell's, the table's, its row
// and row group being no containing block.
func stickyOffset(b *box.Box) geom.Vec2 {
	parent := b.Parent
	if parent == nil {
		return geom.Vec2{}
	}
	if b.Style != nil && b.Style.TablePart == computed.TableCell {
		for parent.Parent != nil && (parent.Style == nil || !parent.Style.Table) {
			parent = parent.Parent
		}
	}
	at := placedAt(b).Sub(b.Sticky)
	m := b.Margin
	inset := b.Style.Inset

	across := nearestScroller(b.Parent, overflowAcross)
	x := stickyAxis(
		span{at.X, at.X + b.Size.X},
		stickyBlock(parent, across, true),
		stickyPort(across, true),
		m.Left, m.Right,
		inset.Left, inset.Right,
		parent.Style != nil && parent.Style.Dir == computed.RTL,
	)
	down := nearestScroller(b.Parent, overflowDown)
	y := stickyAxis(
		span{at.Y, at.Y + b.Size.Y},
		stickyBlock(parent, down, false),
		stickyPort(down, false),
		m.Top, m.Bottom,
		inset.Top, inset.Bottom,
		false,
	)

	return geom.Vec2{X: x, Y: y}
}

func overflowAcross(st *computed.Computed) computed.Overflow { return st.Overflow.Width }

func overflowDown(st *computed.Computed) computed.Overflow { return st.Overflow.Height }

// nearestScroller is the nearest box, from b up, that scrolls along the axis overflow
// reads, the root's when none does.
func nearestScroller(b *box.Box, overflow func(*computed.Computed) computed.Overflow) *box.Box {
	sc := b
	for sc.Parent != nil && (sc.Style == nil || !scrollContainer(overflow(sc.Style))) {
		sc = sc.Parent
	}
	return sc
}

// stickyPort is the sticky view rectangle along one axis: sc's scrollport, scrolled where
// it is and inset by sc's padding, as CSS Positioned Layout keeps a stuck box in the
// scroll container's content area.
func stickyPort(sc *box.Box, horizontal bool) span {
	at := placedAt(sc)
	p := scrollport(sc)
	if horizontal {
		start := at.X + p.X + sc.Scroll.X
		return span{start + sc.Padding.Left, start + p.W - sc.Padding.Right}
	}
	start := at.Y + p.Y + sc.Scroll.Y
	return span{start + sc.Padding.Top, start + p.H - sc.Padding.Bottom}
}

// stickyBlock is parent's content box along one axis, the box a sticky child stays in;
// when parent is the scroll container sc it sticks to, it reaches over all it scrolls,
// from its scroll start: a column-reverse flex scroller's content begins above its
// scrollport.
func stickyBlock(parent, sc *box.Box, horizontal bool) span {
	at := placedAt(parent)
	p := scrollport(sc)
	own := parent == sc && sc.Parent != nil
	if horizontal {
		s := span{
			at.X + parent.Border.Left + parent.Padding.Left,
			at.X + parent.Size.X - parent.Border.Right - parent.Padding.Right,
		}
		if own {
			s.start = at.X + p.X + sc.ScrollStart.X + parent.Padding.Left
			s.end = at.X + p.X + max(sc.Content.X, p.W) - parent.Padding.Right
		}
		return s
	}
	s := span{
		at.Y + parent.Border.Top + parent.Padding.Top,
		at.Y + parent.Size.Y - parent.Border.Bottom - parent.Padding.Bottom,
	}
	if own {
		s.start = at.Y + p.Y + sc.ScrollStart.Y + parent.Padding.Top
		s.end = at.Y + p.Y + max(sc.Content.Y, p.H) - parent.Padding.Bottom
	}
	return s
}

// stickyAxis is how far a sticky box moves along one axis: el is its border box, cb its
// containing block and port the scrollport it sticks to, with its margins and insets on
// that axis. The inset that holds last wins where the box is too large for both: the
// start one, or the end one where endWins, the containing block's inline-start being
// its right side, as CSS Positioned Layout says.
func stickyAxis(el, cb, port span, marginStart, marginEnd float32, insetStart, insetEnd computed.Length,
	endWins bool) float32 {
	length := port.end - port.start
	toStart := func(d float32) float32 {
		v := resolve(insetStart, length)
		if !some(v) || el.start+d >= port.start+v {
			return d
		}
		return min(port.start+v-el.start, max(cb.end-marginEnd-el.end, 0))
	}
	toEnd := func(d float32) float32 {
		v := resolve(insetEnd, length)
		if !some(v) || el.end+d <= port.end-v {
			return d
		}
		return max(port.end-v-el.end, min(cb.start+marginStart-el.start, 0))
	}
	if endWins {
		return toEnd(toStart(0))
	}
	return toStart(toEnd(0))
}
