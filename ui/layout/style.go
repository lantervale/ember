package layout

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// resolve is a length against a basis, as Taffy's maybe_resolve: none for auto and sizing
// keywords, and for a percentage of a basis that is none.
func resolve(l computed.Length, basis float32) float32 {
	if l.Kind != computed.Fixed {
		return none
	}
	if !hasPercent(l) {
		return l.Px
	}
	if !some(basis) {
		return none
	}
	return l.At(basis)
}

// hasPercent reports a length with a percentage part, 0% included.
func hasPercent(l computed.Length) bool { return l.IsPercent || l.Percent != 0 }

// readsParent reports a style whose own lengths resolve against the parent's size: its
// layout depends on that size only then.
func readsParent(st *computed.Computed) bool {
	for _, l := range []computed.Length{
		st.Size.Width, st.Size.Height, st.MinSize.Width, st.MinSize.Height, st.MaxSize.Width, st.MaxSize.Height,
		st.Padding.Left, st.Padding.Right, st.Padding.Top, st.Padding.Bottom,
		st.Margin.Left, st.Margin.Right, st.Margin.Top, st.Margin.Bottom,
	} {
		if hasPercent(l) {
			return true
		}
	}
	return false
}

func resolveOrZero(l computed.Length, basis float32) float32 {
	return or(resolve(l, basis), 0)
}

func resolveSize(s computed.Size[computed.Length], basis size) size {
	return size{resolve(s.Width, basis.w), resolve(s.Height, basis.h)}
}

// resolveMax is max-width/height, where none is no limit.
func resolveMax(s computed.Size[computed.Length], basis size) size {
	return resolveSize(s, basis)
}

func edges(s computed.Sides[computed.Length], basis float32) rect {
	return rect{
		l: sideOn(s.Left, basis),
		r: sideOn(s.Right, basis),
		t: sideOn(s.Top, basis),
		b: sideOn(s.Bottom, basis),
	}
}

// sideOn is l, a margin or a padding, against basis. Where that is not known yet its percentage
// counts as nothing, and a length added to it stays, as in Chrome.
func sideOn(l computed.Length, basis float32) float32 {
	if !some(basis) && hasPercent(l) {
		return l.At(0)
	}

	return resolveOrZero(l, basis)
}

func borders(s *computed.Computed) rect {
	return rect{l: s.Border.Left, r: s.Border.Right, t: s.Border.Top, b: s.Border.Bottom}
}

// optionalEdges resolves each side to none where it is auto.
func optionalEdges(s computed.Sides[computed.Length], basis float32) rect {
	return rect{
		l: resolve(s.Left, basis),
		r: resolve(s.Right, basis),
		t: resolve(s.Top, basis),
		b: resolve(s.Bottom, basis),
	}
}

type autoEdges struct{ l, r, t, b bool }

func autoMargins(s *computed.Computed) autoEdges {
	m := s.Margin
	return autoEdges{
		l: m.Left.Kind == computed.Auto,
		r: m.Right.Kind == computed.Auto,
		t: m.Top.Kind == computed.Auto,
		b: m.Bottom.Kind == computed.Auto,
	}
}

func aspectRatio(s *computed.Computed) float32 {
	if ratio := s.AspectRatio.Value(); ratio > 0 {
		return ratio
	}
	return none
}

func contentBox(s *computed.Computed) bool { return s.BoxSizing == computed.ContentBox }

// ratioInset is what lies between a border box and the box an
// aspect-ratio sizes: its padding and border, pb, round the content box
// box-sizing: content-box names, and always under auto; none for a
// border box.
func ratioInset(s *computed.Computed, pb size) size {
	if contentBox(s) || s.AspectRatio.Auto {
		return pb
	}
	return size{}
}

// ratioThrough is the border box known with the side it leaves open
// given by ratio, held on the box inside inset.
func ratioThrough(known size, ratio float32, inset size) size {
	inner := known.mSub(inset)
	sized := inner.withAspectRatio(ratio)

	return sized.mAdd(inset)
}

func boxSizingAdjustment(s *computed.Computed, paddingBorder size) size {
	if contentBox(s) {
		return paddingBorder
	}
	return size{}
}

func scrollContainer(o computed.Overflow) bool {
	return o == computed.Hidden || o == computed.Scroll || o == computed.OverflowAuto
}

// leastWidth is the width of a box that asks for none, in a room basis wide: its min-width, else
// its padding and border.
func (n *node) leastWidth(basis float32) float32 {
	edges := edges(n.st.Padding, basis).add(n.borders()).sum()
	least := mAdd(resolve(n.st.MinSize.Width, basis), boxSizingAdjustment(n.st, edges).w)

	return fmax(or(least, 0), edges.w)
}

func isScrollContainer(s *computed.Computed) bool {
	return scrollContainer(s.Overflow.Width) || scrollContainer(s.Overflow.Height)
}

// scrollbarGutter is the room overflow: scroll reserves, transposed: a box that scrolls
// vertically reserves a gutter's width.
func scrollbarGutter(s *computed.Computed) point {
	var g point
	if s.Overflow.Height == computed.Scroll || s.GutterStable && scrollContainer(s.Overflow.Height) {
		g.x = s.ScrollbarWidth + startGutter(s)
	}
	if s.Overflow.Width == computed.Scroll {
		g.y = s.ScrollbarHeight
	}
	return g
}

// startGutter is the room scrollbar-gutter: stable both-edges keeps at the
// inline start, across from the vertical bar, as wide as it; part of
// scrollbarGutter's.
func startGutter(s *computed.Computed) float32 {
	if !s.GutterBothEdges || !scrollContainer(s.Overflow.Height) {
		return 0
	}
	return s.ScrollbarWidth
}

// endBars is the room of a box of style st, its own on the page, its bars
// take on the page, sc, less the gutter both-edges keeps at the start:
// the vertical bar's, or in a vertical writing mode the horizontal one's.
func endBars(st *computed.Computed, sc size) geom.Vec2 {
	if st == nil {
		return geom.Vec2{X: sc.w, Y: sc.h}
	}
	if st.Mode.Vertical() {
		start := float32(0)
		if st.GutterBothEdges && scrollContainer(st.Overflow.Width) {
			start = st.ScrollbarHeight
		}
		return geom.Vec2{X: sc.w, Y: sc.h - fmin(start, sc.h)}
	}
	return geom.Vec2{X: sc.w - fmin(startGutter(st), sc.w), Y: sc.h}
}

// gutterEdges is g, a box of style s's scrollbarGutter, on the edges it
// stands at: the vertical bar's at the end, or the start under direction
// rtl, as Chrome's, and both-edges' across from it; in the frame of a
// writing mode whose blocks start on the right, the page's vertical bar
// stands at the block start, on the page's right as Chrome's.
func gutterEdges(s *computed.Computed, g point) rect {
	r := mirroredGutterEdges(s, g)
	if s.Dir == computed.RTL {
		r.l, r.r = r.r, r.l
	}
	return r
}

// mirroredGutterEdges is gutterEdges for flex and grid, which lay out a right-to-left
// box as its mirror image (mirrored): the vertical bar at the image's end stands on
// the box's start once mirrored back.
func mirroredGutterEdges(s *computed.Computed, g point) rect {
	start := fmin(startGutter(s), g.x)
	r := rect{l: start, r: g.x - start, b: g.y}
	if s.Mode.BlockFromRight() {
		r.t, r.b = r.b, 0
	}
	return r
}

func outOfFlow(p computed.Position) bool {
	return p == computed.Absolute || p == computed.FixedPosition
}

// stretched is sz with each axis whose length in s is stretch the room cb leaves less
// st's margins, a border-box size whatever box-sizing says: none where cb's is unknown.
// A calc-size() of stretch is worked on that room.
func stretched(sz size, s computed.Size[computed.Length], st *computed.Computed, cb size) size {
	pb := edges(st.Padding, cb.w).add(borders(st)).sum()
	adj := boxSizingAdjustment(st, pb)
	if s.Width.Kind == computed.Stretch {
		m := resolveOrZero(st.Margin.Left, cb.w) + resolveOrZero(st.Margin.Right, cb.w)
		room := mMax(mSub(cb.w, m), 0)
		sz.w = sizedLength(s.Width, room, adj.w, cb.w)
	}
	if s.Height.Kind == computed.Stretch {
		m := resolveOrZero(st.Margin.Top, cb.w) + resolveOrZero(st.Margin.Bottom, cb.w)
		room := mMax(mSub(cb.h, m), 0)
		sz.h = sizedLength(s.Height, room, adj.h, cb.h)
	}
	return sz
}

// resolveMinSize is st's min-width and min-height against basis.
func resolveMinSize(st *computed.Computed, basis size) size {
	return resolveSize(minMaxLengths(st.MinSize, st, basis), basis)
}

// resolveMaxSize is st's max-width and max-height against basis, none
// where there is no limit.
func resolveMaxSize(st *computed.Computed, basis size) size {
	return resolveMax(minMaxLengths(st.MaxSize, st, basis), basis)
}

// minMaxLengths is a min or max size as layout resolves it against basis:
// a calc-size() of auto worked on the smallest box st can have, its
// padding and border, as an auto minimum is nothing.
func minMaxLengths(s computed.Size[computed.Length], st *computed.Computed, basis size) computed.Size[computed.Length] {
	pb := edges(st.Padding, basis.w).add(borders(st)).sum()
	adj := boxSizingAdjustment(st, pb)
	smallest := pb.mSub(adj)

	return computed.Size[computed.Length]{
		Width:  minMaxLength(s.Width, smallest.w),
		Height: minMaxLength(s.Height, smallest.h),
	}
}

// minMaxLength is l with a calc-size() of auto worked on smallest, the
// size its box has with no content, in the box box-sizing names.
func minMaxLength(l computed.Length, smallest float32) computed.Length {
	if !l.Sized || l.Kind != computed.Auto {
		return l
	}
	if l.Calc != (computed.Length{}).Calc {
		return computed.Length{Kind: computed.Fixed, Px: calcOfSize(l, smallest, none)}
	}
	px := l.Px + l.Scale*smallest

	return computed.Length{Kind: computed.Fixed, Px: px, Percent: l.Percent, IsPercent: l.IsPercent}
}

// stretchedTo is sz with each axis whose length in s is stretch fit, the
// border-box size an absolutely positioned box stretches to between its
// insets, or from its static position where they are auto.
func stretchedTo(sz size, s computed.Size[computed.Length], fit size) size {
	if s.Width.Kind == computed.Stretch {
		sz.w = fit.w
	}
	if s.Height.Kind == computed.Stretch {
		sz.h = fit.h
	}
	return sz
}

// stretches reports a size of stretch on either axis.
func stretches(s computed.Size[computed.Length]) bool {
	return s.Width.Kind == computed.Stretch || s.Height.Kind == computed.Stretch
}

func isSizingKeyword(l computed.Length) bool {
	switch l.Kind {
	case computed.MinContent, computed.MaxContent, computed.FitContent:
		return true
	case computed.Auto, computed.Fixed, computed.Fr, computed.None, computed.Stretch:
	}
	return false
}
