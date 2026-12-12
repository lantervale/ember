package layout

import "github.com/lantervale/ember/ui/internal/style"

// dispatchLimited lays n out, then again at the size its content-keyword
// min and max sizes (min-content, max-content, fit-content, or calc-size()
// of one) allow when its first layout breaks them: every box a parent lays
// out keeps to them, whatever context it lays it out in.
func (t *tree) dispatchLimited(n *node, in input, ctx *blockContext) output {
	out := t.dispatch(n, in, ctx)
	st := n.st
	if n.limiting || !hasContentLimit(st) {
		return out
	}
	n.limiting = true
	defer func() { n.limiting = false }()

	lo, hi := t.contentLimits(n, in, out.size.w)
	want := out.size.mClamp(lo, hi)
	if want == out.size {
		return out
	}
	limited := in
	if want.w != out.size.w {
		limited.known.w = want.w
		limited.knownIsDefinite.w = true
	}
	if want.h != out.size.h {
		limited.known.h = want.h
		limited.knownIsDefinite.h = true
	}

	return t.dispatch(n, limited, ctx)
}

// hasContentLimit reports a style whose min or max size is a content
// keyword that limits it: any in the inline axis, a calc-size() of one in
// the block axis, where a bare keyword is the property's initial value, as
// CSS Sizing has it.
func hasContentLimit(st *style.Computed) bool {
	for _, l := range inlineLimits(st) {
		if limitsContent(l, false) {
			return true
		}
	}
	for _, l := range blockLimits(st) {
		if limitsContent(l, true) {
			return true
		}
	}
	return false
}

// inlineLimits are the min and max sizes along st's inline axis: its
// widths, or its heights where its lines run down.
func inlineLimits(st *style.Computed) []style.Length {
	if st.Mode.Vertical() {
		return []style.Length{st.MinSize.Height, st.MaxSize.Height}
	}
	return []style.Length{st.MinSize.Width, st.MaxSize.Width}
}

// blockLimits are the min and max sizes along st's block axis.
func blockLimits(st *style.Computed) []style.Length {
	if st.Mode.Vertical() {
		return []style.Length{st.MinSize.Width, st.MaxSize.Width}
	}
	return []style.Length{st.MinSize.Height, st.MaxSize.Height}
}

// limitsContent reports a min or max size l, along the block axis when
// block, that a content keyword limits.
func limitsContent(l style.Length, block bool) bool {
	return contentKeyword(l) && (!block || l.Sized)
}

// contentKeyword reports a length that is min-content, max-content,
// fit-content, or calc-size() of one: fit-content() of a length is none.
func contentKeyword(l style.Length) bool {
	switch l.Kind {
	case style.MinContent, style.MaxContent:
		return true
	case style.FitContent:
		return l.Sized || l.Px == 0 && !hasPercent(l)
	case style.Auto, style.Fixed, style.Fr, style.None, style.Stretch:
	}
	return false
}

// contentLimits are n's content-keyword min and max sizes in the layout in
// asks of it, a width of w; none on an axis whose limit is no content
// keyword.
func (t *tree) contentLimits(n *node, in input, w float32) (size, size) {
	st := n.st
	pb := edges(st.Padding, in.parent.w).add(n.borders()).sum()
	adj := boxSizingAdjustment(st, pb)
	vertical := st.Mode.Vertical()
	lo, hi := noSize, noSize
	if limitsContent(st.MinSize.Width, vertical) || limitsContent(st.MaxSize.Width, vertical) {
		lo.w = t.contentWidth(n, st.MinSize.Width, in.parent, adj, stretchRoom(n, in), vertical)
		hi.w = t.contentWidth(n, st.MaxSize.Width, in.parent, adj, stretchRoom(n, in), vertical)
	}
	if limitsContent(st.MinSize.Height, !vertical) || limitsContent(st.MaxSize.Height, !vertical) {
		lo.h = t.contentHeight(n, st.MinSize.Height, in, w, adj.h, !vertical)
		hi.h = t.contentHeight(n, st.MaxSize.Height, in, w, adj.h, !vertical)
	}
	return lo, hi
}

// contentWidth is the width l, a content keyword, gives n in a container
// of parent, worked through its calc-size(): its own height transferred
// through its aspect ratio where it has both, else its content's measured
// at its own height, fit-content within stretch. None for any other l,
// and for a bare keyword along the block axis, which is the property's
// initial value.
func (t *tree) contentWidth(n *node, l style.Length, parent, adj size, stretch float32, block bool) float32 {
	if !limitsContent(l, block) {
		return none
	}
	st := n.st
	own := resolveSize(st.Size, parent).mAdd(adj)
	own.w = none
	pb := edges(st.Padding, parent.w).add(n.borders()).sum()
	transferred := ratioThrough(own, aspectRatio(st), ratioInset(st, pb)).w
	if some(transferred) {
		return sizedLength(l, transferred, adj.w, parent.w)
	}

	measure := func(width space) float32 {
		return t.measureChildSize(n, size{none, own.h}, parent, spaces{width, maxContentSpace}, contentSize,
			horizontal, [2]bool{})
	}
	minW := measure(minContentSpace)
	maxW := measure(maxContentSpace)
	width := maxW
	switch l.Kind {
	case style.MinContent:
		width = minW
	case style.FitContent:
		width = fmax(minW, mMin(maxW, stretch))
	case style.Auto, style.Fixed, style.Fr, style.None, style.Stretch, style.MaxContent:
	}

	return sizedLength(l, width, adj.w, parent.w)
}

// contentHeight is the height l, a content keyword, gives n at a width of
// w: its content's, worked through its calc-size(); none for any other l,
// and for a bare keyword along the block axis, which is the property's
// initial value.
func (t *tree) contentHeight(n *node, l style.Length, in input, w, adjH float32, block bool) float32 {
	if !limitsContent(l, block) {
		return none
	}
	width := def(w)
	if !some(w) {
		width = maxContentSpace
	}
	height := t.measureChildSize(n, size{w, none}, in.parent, spaces{width, maxContentSpace}, contentSize,
		vertical, [2]bool{})

	return sizedLength(l, height, adjH, in.parent.h)
}

// withContentLimits are lo and hi, an item's min and max sizes as its
// parent resolves them before laying it out, with its content-keyword ones
// measured in place of the none they resolve to.
func (t *tree) withContentLimits(n *node, lo, hi, parent size) (size, size) {
	if n.limiting || !hasContentLimit(n.st) {
		return lo, hi
	}
	n.limiting = true
	defer func() { n.limiting = false }()

	in := input{parent: parent, avail: maxContentSpaces}
	contentLo, contentHi := t.contentLimits(n, in, none)

	return contentLo.or(lo), contentHi.or(hi)
}

// stretchRoom is the width n stretches to in the layout in asks of it: its
// containing block's less its margins, none where that is unknown.
func stretchRoom(n *node, in input) float32 {
	m := n.st.Margin
	margins := resolveOrZero(m.Left, in.parent.w) + resolveOrZero(m.Right, in.parent.w)

	return mMax(mSub(in.parent.w, margins), 0)
}
