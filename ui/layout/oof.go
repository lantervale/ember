package layout

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
)

// claims is which out-of-flow boxes a containing block lays out.
// claims is which out-of-flow boxes a containing block lays out: the
// absolute ones, the fixed ones, and, the initial containing block's
// alone, those of the top layer.
type claims struct{ absolute, fixed, top bool }

// takes reports whether c lays out the candidate o: the top layer's goes
// to the initial containing block whatever lies between, as CSS Positioned
// Layout says; any other by its position.
func (c claims) takes(o oofCandidate) bool {
	if o.node.st.InTopLayer() {
		return c.top
	}
	return o.area != nil || c.take(o.position)
}

func (c claims) take(p computed.Position) bool {
	switch p {
	case computed.Absolute:
		return c.absolute
	case computed.FixedPosition:
		return c.fixed
	case computed.Static, computed.Relative, computed.Sticky:
	}
	return false
}

// containingBlockClaims is which out-of-flow boxes a node of style st
// lays out: the absolute ones when it is positioned, and the fixed ones
// too when it holds them, as Chrome does.
func containingBlockClaims(st *computed.Computed) claims {
	return claims{absolute: st.HoldsAbsolute(), fixed: st.HoldsFixed()}
}

func alignInLine(container span, s float32, e staticEdge) float32 {
	switch e {
	case edgeEnd:
		return container.end - s
	case edgeCenter:
		return (container.start + container.end - s) / 2
	case edgeStart:
	}
	return container.start
}

type oofAlignment uint8

const (
	oofNormal oofAlignment = iota
	oofStretch
	oofStart
	oofCenter
	oofEnd
)

func oofAlignmentOf(a computed.Align) oofAlignment {
	switch a {
	case computed.AlignNormal, computed.AlignAuto:
		return oofNormal
	case computed.AlignStretch:
		return oofStretch
	case computed.AlignCenter, computed.AlignAnchorCenter:
		return oofCenter
	case computed.AlignEnd, computed.AlignFlexEnd, computed.AlignLastBaseline:
		return oofEnd
	case computed.AlignStart, computed.AlignFlexStart, computed.AlignBaseline, computed.AlignSpaceBetween,
		computed.AlignSpaceAround,
		computed.AlignSpaceEvenly: // at the start
	}
	return oofStart
}

func (a oofAlignment) physicalEdge(reversed bool) staticEdge {
	switch {
	case a == oofCenter:
		return edgeCenter
	case a == oofEnd && !reversed, a != oofEnd && reversed:
		return edgeEnd
	}
	return edgeStart
}

// oofAxis is one axis of an absolutely positioned box, CSS Positioned Layout §4.
type oofAxis struct {
	cbSize     float32
	inset      span // none where auto
	margin     span // none where auto
	static     staticPosition
	alignment  oofAlignment
	safe       bool
	unsafe     bool
	isInline   bool
	reversed   bool
	scrollAxis bool
	// outer is the containing block a position-area cut its cell from,
	// in the cell's space, which an overflowing box is kept in; zero for
	// the containing block itself.
	outer span
	// centre is where the middle of the box goes, that of the anchor anchor-center puts it
	// on; none without one.
	centre float32
}

func (a *oofAxis) startEdge() staticEdge {
	if a.reversed {
		return edgeEnd
	}
	return edgeStart
}

func (a *oofAxis) endEdge() staticEdge {
	if a.reversed {
		return edgeStart
	}
	return edgeEnd
}

func (a *oofAxis) imcb() span {
	var r span
	var weaker staticEdge
	switch {
	case some(a.inset.start) && some(a.inset.end):
		r, weaker = span{a.inset.start, a.cbSize - a.inset.end}, a.endEdge()
	case some(a.inset.start):
		r, weaker = span{a.inset.start, a.cbSize}, edgeEnd
	case some(a.inset.end):
		r, weaker = span{0, a.cbSize - a.inset.end}, edgeStart
	default:
		sp := a.static
		weaker = a.endEdge()
		switch sp.align.keyword {
		case edgeStart:
			r = span{sp.area.start, a.cbSize}
		case edgeEnd:
			r, weaker = span{0, sp.area.end}, edgeStart
		case edgeCenter:
			center := (sp.area.start + sp.area.end) / 2
			startDistance, endDistance := center, a.cbSize-center
			if abs(startDistance) <= abs(endDistance) {
				r = span{0, 2 * startDistance}
			} else {
				r = span{a.cbSize - 2*endDistance, a.cbSize}
			}
		}
	}
	if r.end < r.start {
		if weaker == edgeStart {
			r.start = r.end
		} else {
			r.end = r.start
		}
	}
	return r
}

func abs(v float32) float32 { return float32(math.Abs(float64(v))) }

func (a *oofAxis) stretchFitSize() float32 {
	r := a.imcb()
	return fmax(r.end-r.start-or(a.margin.start, 0)-or(a.margin.end, 0), 0)
}

// isStretchSized reports an axis whose insets set the box's size: a replaced box or a table aligned
// normal keeps its own, as start, CSS Positioned Layout §4.1.
func (a *oofAxis) isStretchSized(replaced bool) bool {
	if !some(a.inset.start) || !some(a.inset.end) {
		return false
	}
	return a.alignment == oofStretch || a.alignment == oofNormal && !replaced
}

func (a *oofAxis) resolveMargins(s float32) span {
	both := some(a.inset.start) && some(a.inset.end)
	r := a.imcb()
	free := r.end - r.start - s
	switch {
	case some(a.margin.start) && some(a.margin.end):
		return a.margin
	case !both:
		return span{or(a.margin.start, 0), or(a.margin.end, 0)}
	case some(a.margin.start):
		return span{a.margin.start, free - a.margin.start}
	case some(a.margin.end):
		return span{free - a.margin.end, a.margin.end}
	}
	if free < 0 && a.isInline {
		if a.reversed {
			return span{free, 0}
		}
		return span{0, free}
	}
	return span{free / 2, free / 2}
}

func (a *oofAxis) position(s float32, margin span) float32 {
	r := a.imcb()
	marginBox := s + margin.start + margin.end
	switch {
	case !some(a.inset.start) && !some(a.inset.end):
		sp := a.static
		var off float32
		if sp.align.safe && marginBox > r.end-r.start {
			off = alignInLine(r, marginBox, a.startEdge())
		} else {
			off = alignInLine(sp.area, marginBox, sp.align.keyword)
		}
		return off + margin.start
	case !some(a.inset.end):
		return r.start + margin.start
	case !some(a.inset.start):
		return r.end - s - margin.end
	}
	if !some(a.margin.start) || !some(a.margin.end) {
		return r.start + margin.start
	}
	start := alignInLine(r, marginBox, a.alignment.physicalEdge(a.reversed))
	centred := some(a.centre)
	if centred {
		start = a.centre - marginBox/2
	}
	fits := marginBox <= r.end-r.start
	switch {
	case a.unsafe:
	case centred && a.safe && a.reversed:
		start = fmin(start, r.end-marginBox)
	case centred && a.safe:
		start = fmax(start, r.start)
	case centred && fits:
		start = fmax(fmin(start, r.end-marginBox), r.start)
	case fits || a.alignment == oofNormal:
	default:
		limit := span{fmin(r.start, 0), fmax(r.end, a.cbSize)}
		if a.outer != (span{}) {
			limit = span{fmin(r.start, a.outer.start), fmax(r.end, a.outer.end)}
		}
		if a.scrollAxis {
			if a.reversed {
				limit.start = float32(math.Inf(-1))
			} else {
				limit.end = float32(math.Inf(1))
			}
		}
		if marginBox <= limit.end-limit.start {
			start = fmax(fmin(start, limit.end-marginBox), limit.start)
		} else {
			start = alignInLine(limit, marginBox, a.startEdge())
		}
	}
	return start + margin.start
}

// oofLayout lays out the out-of-flow boxes a node's layout surfaced, when the node is
// their containing block, Taffy's compute_oof_layout.
func (t *tree) oofLayout(n *node, out *output) {
	if out.area == nil {
		return
	}
	if len(out.oof) == 0 {
		n.hoisted = nil
		return
	}
	area := *out.area
	hoisted, unclaimed, r := t.performOOF(n, out.oof, area.size,
		area.offset, containingBlockClaims(n.st), n.st.Overflow, fromEnd(n.st))
	scroll := isScrollContainer(n.st)
	r = finalizeOverflow(r, area.size, fromEnd(n.st), scroll).rect
	n.hoisted = hoisted
	out.oof = unclaimed
	out.overflow = finalizeOverflow(out.overflow.rect.union(r), area.size, out.overflow.reversed, scroll)
}

// layoutOOFBoxIn is layoutOOFBox for c placed by cb: a box whose parent's content is
// in another frame than cb's is laid out and written in cb's, as Chrome places it in
// its containing block's writing mode.
func (t *tree) layoutOOFBoxIn(cb *node, c oofCandidate, area size, offset point,
	containerOverflow computed.Size[computed.Overflow], gridOwner *node) oofBoxLayout {
	n := c.node
	mode := frameOf(cb)
	if n.placer == nil && mode == frameOf(n.parent) {
		return t.layoutOOFBox(c, area, offset, containerOverflow, gridOwner)
	}
	st, inner, acrossed := n.st, n.inner, n.across
	n.placer = cb
	if mode == frameOf(n.parent) {
		n.placer = nil
	}
	t.frame(n, n.box.Style, mode)
	n.cache.clear()
	defer func() {
		n.st, n.inner, n.across = st, inner, acrossed
		n.cache.clear()
	}()
	return t.layoutOOFBox(c, area, offset, containerOverflow, gridOwner)
}

type oofBoxLayout struct {
	layout   placed
	surfaced []oofCandidate
	overflow computed.Size[computed.Overflow]
}

// placeOOFBox sizes and places one absolutely positioned box in its containing block, and
// reports whether its margin box fits in the inset-modified containing block of p, a
// position option of an element its anchors place, when given.
func (t *tree) placeOOFBox(c oofCandidate, area size, offset point,
	containerOverflow computed.Size[computed.Overflow], gridOwner *node, p *placedStyle) (oofBoxLayout, bool) {
	n := c.node
	st := n.st
	if gridOwner != nil && gridOwner.grid != nil {
		r := gridOwner.grid.absoluteArea(st, rect{l: offset.x, r: offset.x + area.w, t: offset.y, b: offset.y + area.h})
		area, offset = size{r.r - r.l, r.b - r.t}, point{r.l, r.t}
	}
	ratio := n.styledRatio()
	margin := optionalEdges(st.Margin, area.w)
	padding := edges(st.Padding, area.w)
	border := borders(st)
	pbSum := padding.add(border).sum()
	adj := boxSizingAdjustment(st, pbSum)
	inset := rect{
		l: resolve(st.Inset.Left, area.w), r: resolve(st.Inset.Right, area.w),
		t: resolve(st.Inset.Top, area.h), b: resolve(st.Inset.Bottom, area.h),
	}
	styleSize := resolveSize(st.Size, area).withAspectRatio(ratio).mAdd(adj)

	justifySelf, alignSelf := sided(st.JustifySelf, n, c.cb, horizontal), sided(st.AlignSelf, n, c.cb, vertical)
	centre := p.centredOn()
	h := oofAxis{
		cbSize: area.w, inset: span{inset.l, inset.r}, margin: span{margin.l, margin.r},
		static:    staticPosition{area: span{c.x.area.start - offset.x, c.x.area.end - offset.x}, align: c.x.align},
		alignment: oofAlignmentOf(justifySelf.Position()), safe: justifySelf.Safe(), unsafe: justifySelf.Unsafe(),
		isInline:   true,
		reversed:   c.cb != nil && c.cb.st.Dir == computed.RTL,
		scrollAxis: scrollContainer(containerOverflow.Width), outer: p.outerSpan(true),
		centre: centre.w,
	}
	v := oofAxis{
		cbSize: area.h, inset: span{inset.t, inset.b}, margin: span{margin.t, margin.b},
		static:     staticPosition{area: span{c.y.area.start - offset.y, c.y.area.end - offset.y}, align: c.y.align},
		alignment:  oofAlignmentOf(alignSelf.Position()),
		safe:       alignSelf.Safe(),
		unsafe:     alignSelf.Unsafe(),
		scrollAxis: scrollContainer(containerOverflow.Height), outer: p.outerSpan(false),
		centre: centre.h,
	}
	stretchFit := size{h.stretchFitSize(), v.stretchFitSize()}
	minSize := stretchedTo(resolveMinSize(st, area).withAspectRatio(ratio).mAdd(adj), st.MinSize, stretchFit).
		or(pbSum).mMax(pbSum)
	maxSize := stretchedTo(resolveMaxSize(st, area).withAspectRatio(ratio).mAdd(adj), st.MaxSize, stretchFit)
	known := styleSize.mClamp(minSize, maxSize)
	avail := stretchFit.mClamp(minSize, maxSize)
	availSpace := spaces{def(avail.w), def(avail.h)}

	if isSizingKeyword(st.Size.Width) || isSizingKeyword(st.Size.Height) || stretches(st.Size) {
		t.resolveAbsoluteSizingKeywords(n, &known, st.Size, area, inset, margin, minSize, maxSize, contentSize)
		known = known.withAspectRatio(ratio).mClamp(minSize, maxSize)
	}
	stretchW := !some(known.w) && h.isStretchSized(n.keepsItsSize() || st.Table)
	stretchH := !some(known.h) && v.isStretchSized(n.keepsItsSize() || st.Table)
	stretchRatio := ratio
	if stretchW && stretchH && h.alignment == oofStretch && v.alignment == oofStretch {
		stretchRatio = none
	}
	if stretchW {
		known.w = stretchFit.w
		known = known.withAspectRatio(stretchRatio).mClamp(minSize, maxSize)
	}
	if !some(known.h) && stretchH {
		known.h = stretchFit.h
		known = known.withAspectRatio(stretchRatio).mClamp(minSize, maxSize)
	}
	measured := t.oofMeasured(n, known, area, availSpace, minSize, maxSize)
	final := sizedOOF(st, measured, adj, area, minSize, maxSize)

	out := t.computeChild(n, input{
		run:             performLayout,
		sizing:          contentSize,
		axis:            axisBoth,
		known:           final,
		knownIsDefinite: bools{true, true},
		parent:          area,
		avail:           availSpace,
	})
	if hasContentLimit(st) {
		// its content-keyword min and max sizes are kept by its own layout
		final = out.size
	}
	hm := h.resolveMargins(final.w)
	vm := v.resolveMargins(final.h)
	gutter := scrollbarGutter(st)
	layout := placed{
		order:     c.order,
		size:      final,
		overflow:  out.overflow,
		scrollbar: size{gutter.x, gutter.y},
		location:  point{h.position(final.w, hm) + offset.x, v.position(final.h, vm) + offset.y},
		padding:   padding,
		border:    border,
		margin:    rect{l: hm.start, r: hm.end, t: vm.start, b: vm.end},
	}
	n.unrounded = layout
	return oofBoxLayout{layout: layout, surfaced: out.oof, overflow: st.Overflow}, p.fits(layout, offset)
}

// sizedOOF is measured, a positioned box's size, with each calc-size() of
// its width and height worked on it, its min and max sizes clamping them.
func sizedOOF(st *computed.Computed, measured, adj, area, minSize, maxSize size) size {
	final := measured
	if st.Size.Width.Sized {
		sizedW := sizedLength(st.Size.Width, measured.w, adj.w, area.w)
		final.w = mClamp(sizedW, minSize.w, maxSize.w)
	}
	if st.Size.Height.Sized {
		sizedH := sizedLength(st.Size.Height, measured.h, adj.h, area.h)
		final.h = mClamp(sizedH, minSize.h, maxSize.h)
	}
	return final
}

// oofMeasured is the size of n, an absolutely positioned box of the sizes known, where
// its content gives those it lacks.
func (t *tree) oofMeasured(n *node, known, area size, avail spaces, minSize, maxSize size) size {
	final := known
	if n.replaced && !some(final.w) && !some(final.h) {
		// sized as an inline picture: its min and max sizes transfer through its ratio
		final = t.measureChildSizeBoth(n, final, area, avail, inherentSize)
	}
	if !some(final.w) && !some(final.h) {
		final.w = mClamp(t.measureChildSize(n, final, area, avail, contentSize, horizontal, [2]bool{}),
			minSize.w, maxSize.w)
	}
	if !final.both() {
		final = final.or(t.measureChildSizeBoth(n, final, area, avail, contentSize))
	}
	return final.mClamp(minSize, maxSize)
}

// unshifted is loc less the shift n's anchors carry: an anchored box
// counts in scrollable overflow where its layout stands with its anchor
// unstuck, as Chrome's, so a scroll never grows the overflow it scrolls
// through by moving a sticky anchor.
func (t *tree) unshifted(n *node, loc point) point {
	if t.anchors == nil || n.box.Node == nil {
		return loc
	}
	a := t.anchors.of[n.box.Node]
	if a == nil {
		return loc
	}
	return point{loc.x - a.shift.X, loc.y - a.shift.Y}
}

// performOOF lays out the candidates this containing block claims, and the ones they
// surface in turn; it returns the boxes it hoisted, the ones it left for an ancestor, and
// their scrollable overflow.
func (t *tree) performOOF(n *node, candidates []oofCandidate, area size, offset point, cl claims,
	containerOverflow computed.Size[computed.Overflow], reversed [2]bool) ([]*node, []oofCandidate, rect) {
	var overflow rect
	var hoisted []*node
	var unclaimed []oofCandidate
	if len(candidates) == 0 {
		return nil, nil, overflow
	}
	scrolls := scrollContainer(containerOverflow.Width) || scrollContainer(containerOverflow.Height)
	container := overflowContainer{
		scroll:   scrolls,
		padded:   scrolls,
		size:     area,
		reversed: reversed,
	}
	var work []oofCandidate
	for _, c := range candidates {
		if cl.takes(c) {
			work = append(work, c)
		} else {
			unclaimed = append(unclaimed, c)
		}
	}
	gridOwner := n
	if n.grid == nil {
		gridOwner = nil
	}
	for i := 0; i < len(work); i++ {
		c := work[i]
		hoisted = append(hoisted, c.node)
		cbSize, cbAt, owner := area, offset, gridOwner
		if c.area != nil {
			cbSize, cbAt, owner = c.area.size, c.area.offset, nil
		}
		c.cb = n
		lb := t.layoutOOFBoxIn(n, c, cbSize, cbAt, containerOverflow, owner)
		for _, s := range translateCandidates(lb.surfaced, lb.layout.location) {
			if cl.takes(s) {
				work = append(work, s)
			} else {
				unclaimed = append(unclaimed, s)
			}
		}
		loc := point{lb.layout.location.x - offset.x, lb.layout.location.y - offset.y}
		loc = t.unshifted(c.node, loc)
		overflow = overflow.union(overflowContribution(loc, lb.layout.size,
			lb.layout.overflow.rect, lb.layout.border, lb.overflow, c.node, container, rect{}))
	}
	return hoisted, unclaimed, overflow
}
