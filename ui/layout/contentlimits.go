package layout

import "github.com/lantervale/ember/internal/computed"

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

// hasContentLimit reports a style whose min or max width or height is a
// content keyword.
func hasContentLimit(st *computed.Computed) bool {
	for _, l := range []computed.Length{st.MinSize.Width, st.MinSize.Height, st.MaxSize.Width, st.MaxSize.Height} {
		if contentKeyword(l) {
			return true
		}
	}
	return false
}

// contentKeyword reports a length that is min-content, max-content,
// fit-content, or calc-size() of one: fit-content() of a length is none.
func contentKeyword(l computed.Length) bool {
	switch l.Kind {
	case computed.MinContent, computed.MaxContent:
		return true
	case computed.FitContent:
		return l.Sized || l.Px == 0 && !hasPercent(l)
	case computed.Auto, computed.Fixed, computed.Fr, computed.None, computed.Stretch:
	}
	return false
}

// calcOfContent reports a calc-size() worked on the size the content gives its box: of
// auto or of a content keyword.
func calcOfContent(l computed.Length) bool {
	return l.Sized && (l.Kind == computed.Auto || contentKeyword(l))
}

// contentLimits are n's content-keyword min and max sizes in the layout in
// asks of it, a width of w; none on an axis whose limit is no content
// keyword.
func (t *tree) contentLimits(n *node, in input, w float32) (size, size) {
	st := n.st
	pb := edges(st.Padding, in.parent.w).add(n.borders()).sum()
	adj := boxSizingAdjustment(st, pb)
	lo, hi := noSize, noSize
	if contentKeyword(st.MinSize.Width) || contentKeyword(st.MaxSize.Width) {
		lo.w = t.contentWidth(n, st.MinSize.Width, in.parent, adj, stretchRoom(n, in))
		hi.w = t.contentWidth(n, st.MaxSize.Width, in.parent, adj, stretchRoom(n, in))
	}
	if contentKeyword(st.MinSize.Height) || contentKeyword(st.MaxSize.Height) {
		lo.h = t.contentHeight(n, st.MinSize.Height, in, w, adj.h)
		hi.h = t.contentMaxHeight(n, st.MaxSize.Height, in, w, adj.h)
	}
	return lo, hi
}

// contentWidth is the width l, a content keyword, gives n in a container
// of parent, worked through its calc-size(): its own height transferred
// through its aspect ratio where it has both, else its content's measured
// at its own height, fit-content within stretch. None for any other l.
func (t *tree) contentWidth(n *node, l computed.Length, parent, adj size, stretch float32) float32 {
	if !contentKeyword(l) {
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
	case computed.MinContent:
		width = minW
	case computed.FitContent:
		width = fmax(minW, mMin(maxW, stretch))
	case computed.Auto, computed.Fixed, computed.Fr, computed.None, computed.Stretch, computed.MaxContent:
	}

	return sizedLength(l, width, adj.w, parent.w)
}

// contentHeight is the height l, a content keyword, gives n at a width of
// w: its content's, worked through its calc-size(); none for any other l.
func (t *tree) contentHeight(n *node, l computed.Length, in input, w, adjH float32) float32 {
	if !contentKeyword(l) {
		return none
	}
	if n.across && !n.inside {
		return t.contentLength(n, l, in.parent, adjH)
	}
	width := def(w)
	if !some(w) {
		width = maxContentSpace
	}
	height := t.measureChildSize(n, size{w, none}, in.parent, spaces{width, maxContentSpace}, contentSize,
		vertical, [2]bool{})

	return sizedLength(l, height, adjH, in.parent.h)
}

// contentMaxHeight is contentHeight for l, n's max height. An orthogonal flow is as long as all
// its words at most, so that bounds it by nothing but in a flex column, which it may grow in.
func (t *tree) contentMaxHeight(n *node, l computed.Length, in input, w, adjH float32) float32 {
	if n.across && !n.inside && l.Kind == computed.MaxContent && !l.Sized && !inFlexColumn(n) {
		return none
	}

	return t.contentHeight(n, l, in, w, adjH)
}

// contentLength is contentHeight for an orthogonal flow, whose height is the length of its
// lines: its longest word or all its words, as wide as they then are.
func (t *tree) contentLength(n *node, l computed.Length, parent size, adjH float32) float32 {
	outer := n.st
	n.st, n.inside = n.inner, true
	if !outOfFlow(n.st.Position) {
		// Chrome limits a placed box by its length with shares of its container's height
		n.st = paddedIn(n.inner, parent.w)
	}
	defer func() { n.st, n.inside = outer, false }()

	return t.contentWidth(n, l, parent.across(), size{adjH, none}, parent.h)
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

// heightLimitsAt are lo and hi with n's content-keyword min and max
// heights measured at a width of w: the width a flex item of a column
// flexbox has before it is laid out, its own or the one it stretches to
// (CSS Flexbox §9.8.3).
func (t *tree) heightLimitsAt(n *node, lo, hi, parent size, w float32) (size, size) {
	st := n.st
	if n.limiting || !contentKeyword(st.MinSize.Height) && !contentKeyword(st.MaxSize.Height) {
		return lo, hi
	}
	n.limiting = true
	defer func() { n.limiting = false }()

	pb := edges(st.Padding, parent.w).add(n.borders()).sum()
	adj := boxSizingAdjustment(st, pb)
	in := input{parent: parent, avail: maxContentSpaces}
	lo.h = or(t.contentHeight(n, st.MinSize.Height, in, w, adj.h), lo.h)
	hi.h = or(t.contentMaxHeight(n, st.MaxSize.Height, in, w, adj.h), hi.h)

	return lo, hi
}

// stretchRoom is the width n stretches to in the layout in asks of it: its
// containing block's less its margins, none where that is unknown.
func stretchRoom(n *node, in input) float32 {
	m := n.st.Margin
	margins := resolveOrZero(m.Left, in.parent.w) + resolveOrZero(m.Right, in.parent.w)

	return mMax(mSub(in.parent.w, margins), 0)
}
