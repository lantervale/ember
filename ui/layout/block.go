package layout

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

type blockItem struct {
	node  *node
	order uint32
	// ctx is the context the item is laid out in when it is in its parent's formatting
	// context, held with the item (blockChildren).
	ctx blockContext
	// inSameBFC is a block laid out in its parent's formatting context: its margins
	// collapse with its neighbours', its lines go round the floats and its own floats
	// reach the blocks after it. The others stand beside the floats, whole.
	inSameBFC bool
	// legend is a fieldset's legend, set on its top border.
	legend                 bool
	float                  computed.Float
	clear                  computed.Clear
	sizeStyle              computed.Size[computed.Length]
	size, minSize, maxSize size
	overflow               computed.Size[computed.Overflow]
	position               computed.Position
	alignSelf              computed.Align
	justifySelf            computed.Align
	padding, border        rect
	pbSum                  size
	staticPosition         point
	collapsesThrough       bool
	final                  *placed
	oof                    []oofCandidate
	// baseline is the item's first baseline from its top once placed, none
	// without one.
	baseline float32
}

func blockEstablishesBFC(st *computed.Computed) bool {
	return isScrollContainer(st) || st.AlignContent != computed.AlignNormal || st.FlowRoot || st.Table || st.Multicol() ||
		st.ContainerType != computed.ContainerNormal || st.LineClamp > 0 || st.ClampAuto
}

// ratioGrows reports a block whose height its aspect-ratio gives, its
// height and min-height auto, and which is no scroll container: the
// ratio's height is definite for what it holds, and its content may grow
// it past it, its automatic minimum size, as CSS Sizing says.
func ratioGrows(st *computed.Computed, ratio float32) bool {
	autoHeight := st.Size.Height.Kind == computed.Auto && st.MinSize.Height.Kind == computed.Auto
	return some(ratio) && autoHeight && !isScrollContainer(st)
}

// standsBesideFloats reports a block-level box the floats never overlap though it is no
// block container: a replaced element, a control, a table.
func standsBesideFloats(n *node) bool {
	return n.replaced || n.control != noControl || n.role == roleTable
}

// block lays out a block container whose children are blocks, Taffy's compute_block_layout.
func (t *tree) block(n *node, in input, ctx *blockContext) output {
	st := n.st
	ratio := aspectRatio(st)
	padding := edges(st.Padding, in.parent.w)
	border := n.borders()
	pbSize := padding.add(border).sum()
	adj := boxSizingAdjustment(st, pbSize)
	through := ratioInset(st, pbSize)
	styledMinSize := ratioThrough(resolveMinSize(st, in.parent).mAdd(adj), ratio, through)
	minSize := stretched(styledMinSize, st.MinSize, st, in.parent)
	styledMaxSize := ratioThrough(resolveMaxSize(st, in.parent).mAdd(adj), ratio, through)
	maxSize := stretched(styledMaxSize, st.MaxSize, st, in.parent)
	clamped := noSize
	if in.sizing == inherentSize {
		sized := ratioThrough(resolveSize(st.Size, in.parent).mAdd(adj), ratio, through)
		clamped = sized.mClamp(minSize, maxSize)
	}
	minMax := size{definiteMinMax(minSize.w, maxSize.w), definiteMinMax(minSize.h, maxSize.h)}
	styled := in.known.or(minMax).or(clamped).mMax(pbSize)
	// A block that places floats in its parent's context is laid out even when its size
	// is known, for the content after it to find them.
	if in.run == computeSize && (ctx == nil || !n.holdsFloats) && in.clamp.lines == 0 {
		if styled.both() {
			return sizeOutput(styled)
		}
		if in.axis == axisHorizontal && some(styled.w) {
			return sizeOutput(size{styled.w, 0})
		}
	}
	sub := in
	sub.known = styled
	if ctx == nil || blockEstablishesBFC(st) {
		ctx = newRootContext()
	}
	return t.blockInner(n, sub, ctx)
}

//nolint:cyclop,funlen,gocognit,gocyclo,nestif // Taffy's block compute_inner, kept in its shape
func (t *tree) blockInner(n *node, in input, ctx *blockContext) output {
	st := n.st
	ratio := aspectRatio(st)
	padding := edges(st.Padding, in.parent.w)
	border := n.borders()
	gutter := gutterEdges(st, n.ownGutter())
	pb := padding.add(border)
	pbSize := pb.sum()
	inset := pb.add(gutter)
	ctx.setContentInset(inset.l, inset.r)
	adj := boxSizingAdjustment(st, pbSize)
	through := ratioInset(st, pbSize)
	sz := ratioThrough(resolveSize(st.Size, in.parent).mAdd(adj), ratio, through)
	styledMinSize := ratioThrough(resolveMinSize(st, in.parent).mAdd(adj), ratio, through)
	minSize := stretched(styledMinSize, st.MinSize, st, in.parent)
	styledMaxSize := ratioThrough(resolveMaxSize(st, in.parent).mAdd(adj), ratio, through)
	maxSize := stretched(styledMaxSize, st.MaxSize, st, in.parent)
	derived := ratioThrough(in.known, ratio, through).mClamp(minSize, maxSize)
	known := in.known.or(derived)
	percentBasis := size{known.w, none}
	switch {
	case in.knownIsDefinite.h && some(known.h):
		percentBasis.h = known.h
	case some(sz.h) && !inFlexColumn(n):
		// its own definite height is what its content's percentages resolve against while
		// its width is measured; a column flex item's height is the main size its
		// container gives it, never definite before
		percentBasis.h = mMax(sz.h, minSize.h)
	}
	contentBoxSize := percentBasis.mSub(inset.sum())
	newBFC := blockEstablishesBFC(st)
	oof := outOfFlow(st.Position)
	adjoin := [2]bool{
		in.collapsible[0] && !newBFC && !oof && padding.t == 0 && border.t == 0,
		in.collapsible[1] && !newBFC && !oof && padding.b == 0 && border.b == 0,
	}
	ownCollapse := [2]bool{adjoin[0], adjoin[1] && !some(sz.h)}
	preventsCollapse := st.Display != computed.Block || ctx.root || newBFC || oof ||
		padding.t > 0 || padding.b > 0 || border.t > 0 || border.b > 0

	items := t.blockItems(n, contentBoxSize)
	outerW := known.w
	if !some(outerW) {
		availW := in.avail.w.mSub(inset.horizontal())
		intrinsic := t.blockContentWidth(items, availW) + inset.horizontal()
		outerW = mMax(mClamp(intrinsic, minSize.w, maxSize.w), pbSize.w)
	}
	if in.run == computeSize && (ctx.root || !n.holdsFloats) && in.clamp.lines == 0 {
		if some(known.h) {
			return sizeOutput(size{outerW, known.h})
		}
		if in.axis == axisHorizontal {
			return sizeOutput(size{outerW, 0})
		}
	}
	percentH := percentBasis.h
	if !some(percentH) && in.sizing == inherentSize {
		percentH = mMax(sz.h, minSize.h)
	}
	percentW := or(in.parent.w, outerW)
	rPadding := edges(st.Padding, percentW)
	rBorder := border
	rInset := rPadding.add(rBorder).add(gutter)
	legend := renderedLegend(n, items)
	if legend != nil {
		legend.legend = true
		rInset.t = 0
	}

	clamp := clampFor(n, in.clamp)
	if clamp.lines == computed.ClampByHeight {
		clamp.lines = linesHeld(or(known.h, maxSize.h), func(lines int) (float32, int) {
			trial := clamp
			trial.lines = lines
			c := newRootContext()
			c.setContentInset(inset.l, inset.r)
			r := t.blockChildren(n, computeSize, items, outerW, percentH, inset.l, rInset,
				rBorder, rPadding, st, ownCollapse, isScrollContainer(st), c, trial)
			return fmax(r.height, c.floatHeight+rInset.b), r.lines
		})
	}
	res := t.blockChildren(n, in.run, items, outerW, percentH, inset.l, rInset,
		rBorder, rPadding, st, ownCollapse, isScrollContainer(st), ctx, clamp)
	if ctx.root || newBFC {
		res.height = fmax(res.height, ctx.floatHeight+rInset.b)
	}
	if n.box.Node != nil && n.box.Node.Tag() == dom.Fieldset {
		n.captionRoom = [2]float32{}
		if legend != nil && legend.final != nil {
			n.captionRoom[0] = fmax(0, (legend.final.size.h-rBorder.t)/2)
		}
	}
	content := mClamp(sizedHeight(st, res.height, adj.h, in.parent.h), minSize.h, maxSize.h)
	outerH := mMax(or(known.h, content), pbSize.h)
	if ratioGrows(st, ratio) && !n.containedAxes().h {
		outerH = fmax(outerH, content)
	}
	final := size{outerW, outerH}
	constrainedByMin := some(minSize.h) && minSize.h > 0 && minSize.h >= outerH
	// a max-height that cuts the content short keeps its last margin in, as Chrome's
	constrainedByMax := some(maxSize.h) && sizedHeight(st, res.height, adj.h, in.parent.h) > maxSize.h
	ownBottomCollapse := ownCollapse[1] && !constrainedByMin && !constrainedByMax
	alignContent := contentAlign(n)
	if alignContent != computed.AlignNormal {
		innerH := outerH - rInset.vertical()
		contentH := res.height - rInset.vertical()
		free := innerH - contentH
		a := align(alignContent)
		a.safe = !a.unsafe
		k := applyAlignmentFallback(free, 1, a)
		offset := computeAlignmentOffset(free, 1, 0, k, false, true) + n.lowered
		if some(res.firstBaseline) {
			res.firstBaseline += offset
		}
		if some(res.lastBaseline) {
			res.lastBaseline += offset
		}
		anyInFlow := false
		for _, it := range items {
			if it.final != nil {
				it.final.location.y += offset
				anyInFlow = true
			}
			if outOfFlow(it.position) {
				it.staticPosition.y += offset
			}
		}
		if anyInFlow {
			res.overflow = rect{}
			container := overflowContainer{
				scroll:   isScrollContainer(st),
				padded:   paddedOverflow(st),
				size:     final.sub(rBorder.sum()).sub(gutter.sum()),
				padding:  rPadding,
				reversed: fromEnd(st),
			}
			for _, it := range items {
				if it.final == nil {
					continue
				}
				l := it.final
				loc := point{l.location.x - rBorder.l - gutter.l, l.location.y - rBorder.t}
				contribution := overflowContribution(loc, l.size,
					l.overflow.rect, l.border, it.overflow, it.node, container, negativeEdges(l.margin))
				bounds := inFlowBounds(it.node, loc, l.size, container, negativeEdges(l.margin))
				res.overflow = res.overflow.union(contribution.union(bounds))
			}
		}
	}
	allCollapse := true
	for _, it := range items {
		if !outOfFlow(it.position) && it.float == computed.FloatNone && !it.collapsesThrough {
			allCollapse = false
		}
	}
	out := output{
		size:             final,
		reach:            res.reach,
		firstBaseline:    res.firstBaseline,
		lastBaseline:     res.lastBaseline,
		collapsesThrough: !preventsCollapse && outerH == 0 && allCollapse,
		lines:            res.lines,
		clamped:          res.clamped,
	}
	if ownCollapse[0] {
		out.topMargin = res.firstTop
	} else {
		out.topMargin = marginFrom(resolveOrZero(st.Margin.Top, in.parent.w))
	}
	if ownBottomCollapse {
		out.bottomMargin = res.lastBottom
	} else {
		out.bottomMargin = marginFrom(resolveOrZero(st.Margin.Bottom, in.parent.w))
	}
	if in.run == computeSize {
		return out
	}
	for _, it := range items {
		if it.final != nil {
			it.node.unrounded = *it.final
		}
	}
	var candidates []oofCandidate
	for _, it := range items {
		if outOfFlow(it.position) {
			inlineArea := span{rInset.l, outerW - rInset.r}
			blockArea := span{it.staticPosition.y, it.staticPosition.y}
			justify := it.justifySelf
			if justify == computed.AlignAuto {
				justify = st.JustifyItems
			}
			justify = sided(justify, it.node, n, horizontal)
			self := it.alignSelf
			if self == computed.AlignAuto {
				self = computed.AlignNormal
			}
			self = sided(self, it.node, n, vertical)
			candidates = append(candidates, oofCandidate{
				node:     it.node,
				order:    it.order,
				position: it.position,
				x:        startOf(staticFromAlignment(align(justify), inlineArea), st),
				y:        staticFromAlignment(align(self), blockArea),
			})
		} else if len(it.oof) > 0 && it.final != nil {
			candidates = append(candidates, translateCandidates(it.oof, it.final.location)...)
		}
	}
	areaInset := rBorder.add(gutter)
	out.oof = candidates
	out.area = &oofArea{size: final.sub(areaInset.sum()), offset: point{areaInset.l, areaInset.t}}
	if paddedOverflow(st) {
		res.overflow = res.overflow.union(rect{r: rPadding.r, b: rPadding.b})
	}
	out.overflow = finalizeOverflow(res.overflow,
		final.sub(rBorder.sum()).sub(gutter.sum()), fromEnd(st), isScrollContainer(st))
	for i, k := range n.kids {
		if k.st.Display == computed.DisplayNone {
			k.unrounded = placed{order: uint32(i)}
			t.performChildLayout(k, noSize, noSize, maxContentSpaces, inherentSize)
		}
	}
	return out
}

// renderedLegend is the legend a fieldset sets on its top border: its first box, when
// that is a legend in the flow.
// sizedFloatWidth is the width of a float whose width is calc-size(): the
// width its basis gives it, measured where the basis doesn't say it,
// worked through the calculation.
func (t *tree) sizedFloatWidth(it *blockItem, basisW float32, avail space, parent size, innerW float32) float32 {
	if !some(basisW) {
		basisW = t.measureChildSize(it.node, noSize, parent, spaces{avail, maxContentSpace},
			inherentSize, horizontal, [2]bool{})
	}
	adj := boxSizingAdjustment(it.node.st, it.pbSum)
	sized := sizedLength(it.sizeStyle.Width, basisW, adj.w, innerW)

	return mClamp(sized, it.minSize.w, it.maxSize.w)
}

// sizedHeight is the height of a block whose content takes h, its padding and
// border included: a calc-size() height worked on that size, in the box its
// box-sizing names (adj being the padding and border outside it), and h itself
// for any other and for a table cell, whose calc-size() height Chrome lays out
// as its keyword.
func sizedHeight(st *computed.Computed, h, adj, parent float32) float32 {
	if st.TablePart == computed.TableCell {
		return h
	}
	return sizedLength(st.Size.Height, h, adj, parent)
}

// sizedLength is a size of v, its padding and border included, worked
// through l when l is calc-size() (adj being the padding and border
// outside the box its box-sizing names), v itself otherwise, a
// calc-size() of a length basis resolved as that length.
func sizedLength(l computed.Length, v, adj, parent float32) float32 {
	if !l.Sized || l.Kind == computed.Fixed {
		return v
	}
	if l.Calc != (computed.Length{}).Calc {
		return calcOfSize(l, v-adj, parent) + adj
	}
	// in float64, or 1.6 times 50px and 23px come to 103.00001px
	worked := float64(l.Scale)*float64(v-adj) + float64(l.Px)
	share := float64(l.Percent) * float64(or(parent, 0)) / 100

	return float32(worked + share + float64(adj))
}

// calcOfSize is the calculation a calc-size() keeps, worked with size, its
// basis's size in the box its box-sizing names, and percentages of parent.
func calcOfSize(l computed.Length, size, parent float32) float32 {
	c := l.Calc.Value()
	v, _ := c.AtAnchors(or(parent, 0), func(fn computed.AnchorFn) (float32, bool) {
		return size, fn.Name == computed.CalcSizeName
	})

	return v
}

func renderedLegend(n *node, items []*blockItem) *blockItem {
	if e := n.box.Node; e == nil || e.Tag() != dom.Fieldset || len(items) == 0 {
		return nil
	}
	it := items[0]
	if e := it.node.box.Node; e == nil || e.Tag() != dom.Legend || outOfFlow(it.position) ||
		it.float != computed.FloatNone {
		return nil
	}
	return it
}

func negativeEdges(r rect) rect {
	return rect{l: fmin(r.l, 0), r: fmin(r.r, 0), t: fmin(r.t, 0), b: fmin(r.b, 0)}
}

func staticFromAlignment(a alignment, area span) staticPosition {
	edge := func(k computed.Align) staticEdge {
		switch k {
		case computed.AlignCenter, computed.AlignAnchorCenter:
			return edgeCenter
		case computed.AlignEnd, computed.AlignFlexEnd, computed.AlignLastBaseline:
			return edgeEnd
		// they sit at the start
		case computed.AlignNormal, computed.AlignAuto, computed.AlignStretch, computed.AlignStart, computed.AlignFlexStart,
			computed.AlignBaseline, computed.AlignSpaceBetween, computed.AlignSpaceAround, computed.AlignSpaceEvenly:
		}
		return edgeStart
	}
	fallback := a.keyword
	if a.safe {
		fallback = computed.AlignStart
	}
	return staticPosition{area: area,
		align: staticAlign{keyword: edge(a.keyword), safe: a.safe, unsafe: a.unsafe, fallback: edge(fallback)}}
}

// blockItems are n's children as block items, in the room of the last call's.
func (t *tree) blockItems(n *node, inner size) []*blockItem {
	items := n.items[:0]
	order := uint32(0)
	for _, k := range n.kids {
		st := k.st
		if st.Display == computed.DisplayNone {
			continue
		}
		ratio := k.styledRatio()
		padding := edges(st.Padding, inner.w)
		border := k.borders()
		pbSum := padding.add(border).sum()
		adj := boxSizingAdjustment(st, pbSum)
		through := ratioInset(st, pbSum)
		styledSize := ratioThrough(resolveSize(st.Size, inner).mAdd(adj), ratio, through)
		styledMin := ratioThrough(resolveMinSize(st, inner).mAdd(adj), ratio, through)
		styledMax := ratioThrough(resolveMaxSize(st, inner).mAdd(adj), ratio, through)
		same := st.Display == computed.Block && !outOfFlow(st.Position) && st.Float == computed.FloatNone &&
			!blockEstablishesBFC(st) && !standsBesideFloats(k) && k.inner == nil
		stretchedMin := stretched(styledMin, st.MinSize, st, inner)
		stretchedMax := stretched(styledMax, st.MaxSize, st, inner)
		items = append(items, blockItem{
			node:        k,
			order:       order,
			inSameBFC:   same,
			float:       st.Float,
			clear:       st.Clear,
			sizeStyle:   st.Size,
			size:        styledSize,
			minSize:     t.contentLimited(k, stretchedMin, st.MinSize, inner, adj),
			maxSize:     t.contentLimited(k, stretchedMax, st.MaxSize, inner, adj),
			overflow:    st.Overflow,
			position:    st.Position,
			alignSelf:   st.AlignSelf,
			justifySelf: st.JustifySelf,
			padding:     padding,
			border:      border,
			pbSum:       pbSum,
		})
		order++
	}
	clear(items[len(items):cap(items)])
	n.items = items

	return n.refsToItems()
}

// refsToItems is n's items by pointer, in the room of the last call's.
func (n *node) refsToItems() []*blockItem {
	refs := slices.Grow(n.itemRefs[:0], len(n.items))[:len(n.items)]
	for i := range n.items {
		refs[i] = &n.items[i]
	}
	n.itemRefs = refs

	return refs
}

// contentLimited is limit, a block's min or max size, with its width taken
// from its content where s names a content keyword (min-content,
// max-content, fit-content, or calc-size() of one), in a container of inner.
func (t *tree) contentLimited(n *node, limit size, s computed.Size[computed.Length], inner, adj size) size {
	width := t.contentWidth(n, s.Width, inner, adj, inner.w)
	if some(width) {
		limit.w = width
	}

	return limit
}

func relativeOffset(it *blockItem, parent size) point {
	if it.position != computed.Relative {
		return point{}
	}
	dir := it.node.st.Dir
	if p := it.node.parent; p != nil {
		dir = p.st.Dir
	}
	return insetOffset(it.node.st, parent, dir)
}

// insetOffset is how far position: relative moves a box of style st in a containing block
// of size parent and direction dir: by left, else by right, the other way round in
// right-to-left, where right wins over left.
func insetOffset(st *computed.Computed, parent size, dir computed.Direction) point {
	l, r := resolve(st.Inset.Left, parent.w), resolve(st.Inset.Right, parent.w)
	tp, b := resolve(st.Inset.Top, parent.h), resolve(st.Inset.Bottom, parent.h)
	return point{relativeX(l, r, dir), or(tp, or(-b, 0))}
}

// relativeX is how far left and right move a relatively positioned box in a containing
// block of direction dir.
func relativeX(l, r float32, dir computed.Direction) float32 {
	if dir == computed.RTL && some(r) {
		return -r
	}
	return or(l, or(-r, 0))
}

// inlineOffset is how far position: relative moves an inline element of style st, nothing
// for another position.
func inlineOffset(st *computed.Computed, parent size) geom.Vec2 {
	if st.Position != computed.Relative {
		return geom.Vec2{}
	}
	o := insetOffset(st, parent, st.Dir)
	return geom.Vec2{X: o.x, Y: o.y}
}

func collapsibleIf(same bool) [2]bool { return [2]bool{same, same} }

// blockContentWidth is the width the in-flow and floating children of a
// block take in availW, a calc-size() width worked on the width its basis
// gives the child, as its layout works it.
func (t *tree) blockContentWidth(items []*blockItem, availW space) float32 {
	maxW := float32(0)
	floats := floatWidths{avail: availW}
	for _, it := range items {
		if outOfFlow(it.position) {
			continue
		}
		known := it.size.mClamp(it.minSize, it.maxSize)
		marginX := edges(it.node.st.Margin, availW.value()).horizontal()
		w := known.w
		if !some(w) {
			itemAvail := availW.mSub(marginX)
			if k, s := resolveSizingKeyword(it.sizeStyle.Width, none, none); k == keywordMeasure {
				itemAvail = s
			}
			w = t.measureChildSize(it.node, known, noSize, spaces{itemAvail, minContentSpace},
				inherentSize, horizontal, collapsibleIf(it.inSameBFC))
			w = sizedContribution(it, w)
		}
		if st := it.node.st; it.node.replaced && (st.Size.Width.IsPercent || st.MaxSize.Width.IsPercent) {
			// A picture as wide as a share of the width being found gives way to it:
			// none of it at the box's narrowest, as Chrome's.
			switch availW.kind {
			case minContent:
				w = 0
			case definite:
				w = fmin(w, availW.v-marginX)
			case maxContent:
			}
		}
		w = fmax(w, it.pbSum.w) + marginX
		if it.float != computed.FloatNone {
			floats.add(w, sideOf(it.float), it.clear)
			continue
		}
		if run := floats.leading(); run > 0 && availW.kind != minContent && it.node.inline != nil &&
			it.node.box.Kind == box.AnonymousBlock {
			// The floats before text are on its lines, as Chrome's inline formatting
			// context holds them: side by side with it.
			wide := w + run
			if availW.definite() {
				wide = fmax(fmin(wide, availW.v), w)
			}
			w = wide
		}
		floats.run = [2]float32{}
		maxW = fmax(maxW, w)
	}
	return fmax(maxW, floats.result())
}

// sizedContribution is basisW, the width a child's basis gives it, worked
// through its calc-size() width and clamped by its min and max widths;
// basisW itself for any other width.
func sizedContribution(it *blockItem, basisW float32) float32 {
	width := it.sizeStyle.Width
	if !width.Sized {
		return basisW
	}

	adj := boxSizingAdjustment(it.node.st, it.pbSum)
	sized := sizedLength(width, basisW, adj.w, none)

	return mClamp(sized, it.minSize.w, it.maxSize.w)
}

type blockResult struct {
	overflow rect
	height   float32
	// reach is the highest a child's layout read the floats from, by its margins alone
	// and its own reach, from the block's top: above it, negative, where margins collapse
	// through the top or a child's margin pulls it up. The floats are read from there
	// (reachOf).
	reach         float32
	firstTop      marginSet
	lastBottom    marginSet
	firstBaseline float32
	lastBaseline  float32
	lines         int
	clamped       bool
}

// slotBesideFloats is the first room at or below minY wide enough for the border box of
// it, which no float may overlap; an auto width is never less than the margins take
// back.
func (t *tree) slotBesideFloats(ctx *blockContext, it *blockItem, parent size, minY float32, margin rect) bfcSlot {
	minAuto := -margin.horizontal()
	after := -1
	for {
		slot := ctx.findBFCSlot(minY, [2]float32{margin.l, margin.r}, it.clear, after)
		if slot.segment < 0 {
			return slot
		}
		at := slot.segment
		slot = ctx.slotDown(slot, it.size.h, [2]float32{margin.l, margin.r}, it.clear)
		stretch := fmax(fmax(slot.stretchWidth, minAuto), 0)
		w := it.size.w
		switch {
		case some(w):
		case standsBesideFloats(it.node) || it.node.st.Table:
			w = t.measureChildSize(it.node, noSize, parent, spaces{def(stretch), maxContentSpace},
				inherentSize, horizontal, collapsibleIf(false))
		default:
			w = stretch
		}
		if mClamp(w, it.minSize.w, it.maxSize.w) <= slot.borderWidth+fitTolerance {
			return slot
		}
		after = at
	}
}

//nolint:cyclop,funlen,gocognit,gocyclo,maintidx // Taffy's perform_final_layout_on_in_flow_children, kept in its shape
func (t *tree) blockChildren(n *node, run runMode, items []*blockItem, outerW, percentH, insetL float32,
	rInset, rBorder, rPadding rect, st *computed.Computed, ownCollapse [2]bool, scroll bool,
	ctx *blockContext, clamp clampIn) blockResult {
	innerW := fmax(outerW-rInset.horizontal(), 0)
	container := overflowContainer{scroll: scroll, padded: scroll || paddedOverflow(st),
		size: size{innerW + rPadding.horizontal(), 0}, padding: rPadding, reversed: fromEnd(st)}
	percentH = mSub(percentH, rInset.vertical())
	parent := size{innerW, percentH}
	if ctx.root {
		ctx.bfc.floats.width = outerW
		ctx.setContentInset(rInset.l, rInset.r)
	}
	if !ownCollapse[0] {
		ctx.commitStrut()
	}
	var overflow rect
	committed := rInset.t
	// reach is measured from where the block entered its context: its own blocks'
	// margins move the context's place as they collapse through its top.
	blockEntered := ctx.y
	reach := float32(0)
	yForAbsolute := rInset.t
	var firstTop, active marginSet
	collapsingWithFirst := true
	firstBaseline, lastBaseline := none, none
	// activeHasClearance is set while the margins waiting to collapse are those of an
	// empty element with clearance: they collapse with what follows, never out of the
	// block's bottom.
	activeHasClearance := false
	hasActive := ctx.active(committed)
	// left is the lines the clamp leaves the blocks to come, and clampEnd where the block
	// holding its last line ends: this block's content ends there. A line-clamp that hides
	// what follows ends it below that block's bottom margin, as Chrome: clampHeld is what
	// stood committed and active after it.
	left, clampEnd := clamp.lines, none
	var clampHeld struct {
		committed, floats float32
		active            marginSet
	}
	lastInFlow := -1
	for i, it := range items {
		if !outOfFlow(it.position) && it.float == computed.FloatNone {
			lastInFlow = i
		}
	}
	// floats are the floats since the last block in the flow: those an anonymous block's
	// lines go round stand on its first line in Chrome.
	floats := 0
	// inLines are the floats since the last block in the flow that its lines place.
	var inLines []lineFloatItem
	// steps are the children's steps of a kept layout, when the block is plain
	// (blockSteps), at is where the loop stands and set puts it there.
	frame := blockFrame{outerW: outerW, percentH: percentH, insetL: insetL, rInset: rInset, rBorder: rBorder,
		rPadding: rPadding, st: st, ownCollapse: ownCollapse, scroll: scroll}
	steps := t.stepsOf(n, run, clamp, frame, len(items))
	at := func() blockCursor {
		return blockCursor{committed: committed, yForAbsolute: yForAbsolute, active: active, firstTop: firstTop,
			collapsingWithFirst: collapsingWithFirst, hasActive: hasActive, activeHasClearance: activeHasClearance,
			firstBaseline: firstBaseline, lastBaseline: lastBaseline, ctxY: ctx.y}
	}
	set := func(c blockCursor) {
		committed, yForAbsolute, active, firstTop = c.committed, c.yForAbsolute, c.active, c.firstTop
		collapsingWithFirst, hasActive, activeHasClearance = c.collapsingWithFirst, c.hasActive, c.activeHasClearance
		firstBaseline, lastBaseline, ctx.y = c.firstBaseline, c.lastBaseline, c.ctxY
	}
	// resume takes the loop past the ith child replayed from its step, which left it
	// at exit: the child adds to the overflow where it stands now.
	resume := func(i int, it *blockItem, exit blockCursor) {
		f := it.final
		overflow = overflow.union(contributionOf(it, f.location, f.size, f.overflow, f.margin, steps.inset(i),
			container, rInset, rBorder, rPadding))
		reach = fmin(reach, ctx.y-blockEntered+committed+steps.steps[i].above)
		set(exit)
		if !it.collapsesThrough {
			ctx.commitStrut()
		}
	}
	for i, it := range items {
		if outOfFlow(it.position) {
			it.staticPosition = point{rInset.l, yForAbsolute}
			continue
		}
		var enter blockCursor
		// childReach is how high the child read the floats from, from the block's top.
		childReach := float32(0)
		if steps != nil {
			enter = at()
			plain := floats == 0 && len(inLines) == 0
			if exit, ok := steps.replay(i, it, enter, t.gen, plain, ctx); ok {
				resume(i, it, exit)
				continue
			}
			steps.steps[i].valid = false
		}
		cst := it.node.st
		margin := optionalEdges(cst.Margin, innerW)
		nonAuto := rect{or(margin.l, 0), or(margin.r, 0), or(margin.t, 0), or(margin.b, 0)}
		g := scrollbarGutter(cst)
		gutter := size{g.x, g.y}

		if it.float != computed.FloatNone {
			if run == performLayout {
				it.node.discarded = clamp.hides && some(clampEnd)
			}
			hasActive = true
			// A float with an auto width shrinks to fit: the room left, between its
			// min-content and max-content widths.
			availW := fmax(innerW-nonAuto.horizontal(), 0)
			itemAvail, floatKnown := def(availW), noSize
			switch k, s := resolveSizingKeyword(it.sizeStyle.Width, availW, innerW); k {
			case keywordMeasure:
				itemAvail = s
			case keywordExact:
				floatKnown.w = mClamp(s.v, it.minSize.w, it.maxSize.w)
			case keywordNone:
			}
			if it.sizeStyle.Width.Sized {
				floatKnown.w = t.sizedFloatWidth(it, floatKnown.w, itemAvail, parent, innerW)
			}
			lo := t.computeChild(it.node, input{
				run:             run,
				sizing:          inherentSize,
				axis:            axisBoth,
				known:           floatKnown,
				knownIsDefinite: bools{true, true},
				parent:          parent,
				avail:           spaces{itemAvail, maxContentSpace},
			})
			it.oof = lo.oof
			off := relativeOffset(it, parent)
			if lf := it.node.inLines; lf != nil {
				// placed by the lines it stands among, once they are broken
				lf.pending, lf.placed = true, false
				lf.box, lf.side, lf.clearing = lo.size.add(nonAuto.sum()), sideOf(it.float), it.clear
				it.final = &placed{order: it.order, size: lo.size, overflow: lo.overflow, scrollbar: gutter,
					padding: it.padding, border: it.border, margin: nonAuto}
				inLines = append(inLines, lineFloatItem{it: it, lf: lf, margin: nonAuto, off: off, out: lo})
				floats++
				continue
			}
			// Between collapsing margins a float sits as an empty block would, below the
			// margins before it, unless those leave through the block's top: then its
			// place still moves with the margins after it.
			adjoins := collapsingWithFirst && ownCollapse[0]
			y := committed
			if !adjoins {
				y += active.resolve()
			}
			loc := ctx.place(lo.size.add(nonAuto.sum()), y, sideOf(it.float), it.clear, adjoins)
			loc = point{loc.x + nonAuto.l + off.x, loc.y + nonAuto.t + off.y}
			it.final = &placed{
				order:     it.order,
				size:      lo.size,
				overflow:  lo.overflow,
				scrollbar: gutter,
				location:  loc,
				padding:   it.padding,
				border:    it.border,
				margin:    nonAuto,
			}
			contributionLoc := point{loc.x - rInset.l + rPadding.l, loc.y - rBorder.t}
			contribution := overflowContribution(contributionLoc, lo.size,
				lo.overflow.rect, it.border, it.overflow, it.node, container, negativeEdges(nonAuto))
			bounds := inFlowBounds(it.node, contributionLoc, lo.size, container, negativeEdges(nonAuto))
			overflow = overflow.union(contribution.union(bounds))
			floats++
			continue
		}

		yMarginOffset := float32(0)
		room := innerW - nonAuto.horizontal()
		stretchW := fmax(room, 0)
		avoid, avoidW := point{}, float32(0)
		avoids, pushedBelow := false, false
		if !it.inSameBFC {
			if !collapsingWithFirst || !ownCollapse[0] {
				yMarginOffset = active.collapseWithMargin(nonAuto.t).resolve()
			}
			minY := committed + yMarginOffset
			avoid, avoidW = point{rInset.l, minY}, innerW
			if hasActive || ctx.active(minY) {
				minAuto := -nonAuto.horizontal()
				slot := t.slotBesideFloats(ctx, it, parent, minY, nonAuto)
				// Moved down past a float, its top margin no longer collapses with the
				// block's.
				pushedBelow = slot.y > minY
				hasActive = slot.segment >= 0
				avoids = true
				room = fmax(slot.stretchWidth, minAuto)
				stretchW = fmax(room, 0)
				avoid, avoidW = point{slot.x, slot.y}, slot.borderWidth
			}
		}
		justify := it.justifySelf
		if justify == computed.AlignAuto {
			justify = st.JustifyItems
		}
		justify = sided(justify, it.node, it.node.parent, horizontal)
		nonStretch := justify != computed.AlignNormal && justify != computed.AlignStretch
		widthStyle := it.sizeStyle.Width
		shrinks := nonStretch || it.node.role == roleTable || it.node.replaced || it.node.st.Table || it.node.across ||
			it.node.ranged()
		if shrinks && widthStyle.Kind == computed.Auto {
			widthStyle = computed.Length{Kind: computed.FitContent, Sized: widthStyle.Sized}
		}
		keywordW := none
		availH := maxContentSpace
		if it.node.across && some(percentH) {
			// an orthogonal flow's lines are as long as the height its container gives
			availH = def(fmax(percentH-nonAuto.vertical(), 0))
		}
		switch k, s := resolveSizingKeyword(widthStyle, stretchW, innerW); k {
		case keywordMeasure:
			keywordW = t.measureChildSize(it.node, noSize, parent, spaces{s, availH},
				inherentSize, horizontal, collapsibleIf(it.inSameBFC))
		case keywordExact:
			keywordW = s.v
		case keywordNone:
		}
		known := it.size
		if it.sizeStyle.Height.Kind == computed.Stretch && some(percentH) {
			stretchH := fmax(percentH-nonAuto.vertical(), 0)
			known.h = sizedLength(it.sizeStyle.Height, stretchH, boxSizingAdjustment(it.node.st, it.pbSum).h, percentH)
		}
		basisW := or(or(known.w, keywordW), stretchW)
		widthAdj := boxSizingAdjustment(it.node.st, it.pbSum)
		sizedW := sizedLength(it.sizeStyle.Width, basisW, widthAdj.w, innerW)
		known.w = mClamp(sizedW, it.minSize.w, it.maxSize.w)
		known = known.mClamp(it.minSize, it.maxSize)
		in := input{
			run:             run,
			sizing:          inherentSize,
			axis:            axisBoth,
			known:           known,
			knownIsDefinite: bools{true, true},
			parent:          parent,
			avail:           spaces{def(stretchW), availH},
			collapsible:     collapsibleIf(it.inSameBFC),
		}
		if left > 0 && it.inSameBFC {
			in.clamp = clampIn{lines: left, more: clamp.more || i < lastInFlow, hides: clamp.hides, bare: clamp.bare}
		}
		if run == performLayout {
			it.node.discarded = clamp.hides && some(clampEnd)
		}
		clearThreshold := ctx.clearedThreshold(it.clear)
		clearPos := or(clearThreshold, negInf)
		// childFloats is how far down the floats under a block of this context reach,
		// from its border top.
		childFloats := negInf
		// childTop is where the block's border top stood in the context as it was laid
		// out, and laidTop where it ended up there, its own blocks' margins collapsed.
		var childTop, laidTop float32
		var lo output
		// childEntry is the child's context as it entered, childInsets its insets in
		// this block's, and childAt its top from the committed height, for its step.
		var childEntry blockContext
		var childInsets [2]float32
		var childAt float32
		entered := false
		if it.inSameBFC {
			// Where the block's border box stands in the context, its auto margins
			// sharing the room left; its top is estimated, the margins it collapses
			// through not known yet.
			width := fmax(known.w, it.pbSum.w)
			left := estimatedLeft(st, margin, nonAuto.l, fmax(0, stretchW-width)) + insetL
			estimated := committed + active.collapseWithMargin(nonAuto.t).resolve()
			childY := fmax(estimated, clearPos)
			child := &it.ctx
			childInsets = [2]float32{left, outerW - width - left}
			ctx.sub(child, childY, childInsets)
			childEntry, childAt, entered = *child, childY-committed, true
			c := it.node.inline
			if c.pendingFloats() {
				c.floatsFrom = &floatsFrom{floats: ctx.bfc.floats.clone(), floatHeight: child.floatHeight}
			}
			lo = t.computeChildIn(it.node, in, child)
			if c != nil {
				c.floatsFrom = nil
			}
			// laid out from where its own margin alone estimated it, a float clearing
			// to below that raising it: the floats read from there
			childReach = ctx.y - blockEntered + estimated + lo.reach
			reach = fmin(reach, childReach)
			overflow = t.placeLineFloats(ctx, inLines, point{left, childY}, rInset, rBorder, rPadding, container,
				overflow)
			inLines = nil
			childFloats = child.floatHeight
			childTop, laidTop = ctx.y+childY, child.y
			top := child.topAdjoiningFloats()
			ctx.adjoining = [2]bool{ctx.adjoining[0] || top[0], ctx.adjoining[1] || top[1]}
		} else {
			lo = t.computeChild(it.node, in)
		}
		overflow = t.placeLineFloats(ctx, inLines, point{rInset.l, committed}, rInset, rBorder, rPadding, container,
			overflow)
		inLines = nil
		it.oof = lo.oof
		finalSize := lo.size
		topSet := lo.topMargin.collapseWithMargin(or(margin.t, 0))
		bottomSet := lo.bottomMargin.collapseWithMargin(or(margin.b, 0))
		freeX := fmax(0, stretchW-finalSize.w)
		autoCount := 0
		if !some(margin.l) {
			autoCount++
		}
		if !some(margin.r) {
			autoCount++
		}
		autoSize := float32(0)
		if autoCount > 0 {
			autoSize = freeX / float32(autoCount)
		}
		resolved := rect{l: or(margin.l, autoSize), r: or(margin.r, autoSize), t: or(margin.t, 0), b: or(margin.b, 0)}
		if autoCount == 0 {
			resolved.l += blockAlignOffset(st, freeX)
		}
		if over := room - finalSize.w; over < 0 && st.Dir == computed.RTL {
			// over-constrained, the left margin gives way: the box overflows its left
			resolved.l += over
		}
		insetOffset := relativeOffset(it, parent)
		if it.inSameBFC && (!collapsingWithFirst || !ownCollapse[0]) {
			yMarginOffset = active.collapseWithSet(topSet).resolve()
		}
		// Clearance comes in when the border top, placed by its margins alone, is not
		// below the floats cleared: the border top then goes to their bottom, or stays
		// where it was when lower. A float whose place still moves with these margins
		// forces it.
		hasClearance := false
		childReach = fmin(childReach, ctx.y-blockEntered+committed+active.collapseWithSet(topSet).resolve()+lo.reach)
		reach = fmin(reach, childReach)
		if it.inSameBFC && some(clearThreshold) {
			hypothetical := committed + active.collapseWithSet(topSet).resolve()
			if ctx.hasAdjoining(it.clear) || hypothetical < clearThreshold {
				hasClearance = true
				escaped := float32(0)
				if collapsingWithFirst && ownCollapse[0] {
					escaped = active.resolve()
				}
				yMarginOffset = clearThreshold - committed - escaped
			}
		}
		it.collapsesThrough = lo.collapsesThrough && !hasClearance
		if it.inSameBFC {
			it.staticPosition = point{rInset.l, fmax(committed+active.resolve(), clearPos)}
		} else {
			it.staticPosition = avoid
		}
		var loc point
		if it.inSameBFC {
			loc = point{rInset.l + insetOffset.x + resolved.l, committed + yMarginOffset + insetOffset.y}
		} else {
			// Beside floats the margins are in the room found already, but for what
			// auto margins add.
			extra := resolved.l
			if avoids {
				extra -= nonAuto.l
			}
			loc = point{avoid.x + extra + insetOffset.x, avoid.y + insetOffset.y}
		}
		if it.inSameBFC {
			// Floats stand where the block was laid out: what follows goes from there, the
			// margins its first block collapsed out through this one's top, or its own
			// blocks', placed again where it settled.
			if moved := laidTop - (loc.y - insetOffset.y) - ctx.y; moved != 0 &&
				(laidTop != childTop || collapsingWithFirst && ownCollapse[0]) {
				ctx.y += moved
			}
			ctx.floatHeight = fmax(ctx.floatHeight, loc.y-insetOffset.y+childFloats)
		}
		hasAutoX := !some(margin.l) || !some(margin.r)
		outerItemW := finalSize.w + nonAuto.horizontal()
		if nonStretch && !hasAutoX {
			start, free := rInset.l, innerW-outerItemW
			if avoids {
				start, free = avoid.x-resolved.l, avoidW-finalSize.w
			}
			off := float32(0)
			pos := justify.Position()
			if justify.Safe() && free < 0 {
				pos = computed.AlignStart
			}
			switch pos {
			case computed.AlignCenter, computed.AlignAnchorCenter:
				off = free / 2
			case computed.AlignEnd, computed.AlignFlexEnd:
				off = free
			// they stay at the start
			case computed.AlignNormal, computed.AlignAuto, computed.AlignStretch, computed.AlignStart, computed.AlignFlexStart,
				computed.AlignBaseline, computed.AlignLastBaseline, computed.AlignSpaceBetween, computed.AlignSpaceAround,
				computed.AlignSpaceEvenly:
			}
			if st.Dir == computed.RTL && pos != computed.AlignCenter {
				off = free - off
			}
			loc.x = start + nonAuto.l + insetOffset.x + off
		}
		it.baseline = childFirstBaseline(lo.firstBaseline, finalSize.h, it.overflow.Height)
		if !some(firstBaseline) && !it.legend && some(it.baseline) {
			firstBaseline = loc.y - insetOffset.y + it.baseline
		}
		if b := childLastBaseline(lo, finalSize.h, it.overflow.Height); some(b) {
			lastBaseline = loc.y - insetOffset.y + b
		}
		if avoids {
			if !some(margin.l) {
				resolved.l += avoid.x - rInset.l
			}
			if !some(margin.r) {
				resolved.r += outerW - rInset.r - avoid.x - avoidW
			}
		}
		it.final = &placed{
			order:     it.order,
			size:      finalSize,
			overflow:  lo.overflow,
			scrollbar: gutter,
			location:  loc,
			padding:   it.padding,
			border:    it.border,
			margin:    resolved,
		}
		contribution := contributionOf(it, loc, finalSize, lo.overflow, resolved, insetOffset,
			container, rInset, rBorder, rPadding)
		overflow = overflow.union(contribution)
		if run == performLayout && floats > 0 {
			t.raiseFloats(items[:i], floats, it.node, finalSize.w)
		}
		floats = 0
		if in.clamp.lines > 0 {
			left -= lo.lines
			if lo.clamped {
				left, clampEnd = 0, loc.y-insetOffset.y+finalSize.h
				clampHeld.floats = ctx.floatHeight
			}
		}
		if collapsingWithFirst && (pushedBelow || hasClearance) {
			collapsingWithFirst = false
		} else if collapsingWithFirst {
			if it.collapsesThrough {
				firstTop = firstTop.collapseWithSet(topSet).collapseWithSet(bottomSet)
			} else {
				firstTop = firstTop.collapseWithSet(topSet)
				collapsingWithFirst = false
			}
		}
		if it.collapsesThrough {
			active = active.collapseWithSet(topSet).collapseWithSet(bottomSet)
			yForAbsolute = committed + finalSize.h + yMarginOffset
			if steps != nil {
				steps.record(i, it, enter, at(), insetOffset, true,
					stepSeen(ctx, entered, childEntry, lo), reachOf(lo), childAt, childInsets)
				steps.steps[i].above = childReach - (enter.ctxY - blockEntered + enter.committed)
			}
			continue
		}
		committed = loc.y - insetOffset.y + finalSize.h
		if hasClearance && lo.collapsesThrough {
			// An empty element with clearance keeps its border top where it cleared,
			// its collapsed margins reaching below it.
			committed -= topSet.resolve()
			active = topSet.collapseWithSet(bottomSet)
			activeHasClearance = true
		} else {
			active = bottomSet
			activeHasClearance = false
		}
		if it.legend {
			// What follows a fieldset's legend starts below it, or below the border where
			// that is thicker, then the padding: no margin collapses across them.
			committed = fmax(committed+active.resolve(), rBorder.t) + rPadding.t
			active = marginSet{}
		}
		if lo.clamped && in.clamp.lines > 0 {
			clampHeld.committed, clampHeld.active = committed, active
		}
		yForAbsolute = committed + active.resolve()
		ctx.commitStrut()
		if steps != nil {
			steps.record(i, it, enter, at(), insetOffset, false,
				stepSeen(ctx, entered, childEntry, lo), reachOf(lo), childAt, childInsets)
			steps.steps[i].above = childReach - (enter.ctxY - blockEntered + enter.committed)
		}
	}
	if some(clampEnd) {
		// the floats after the clamp make the block no taller, as Chrome's
		ctx.floatHeight = clampHeld.floats
	}
	if some(clampEnd) && clamp.hides {
		committed, active, activeHasClearance = clampHeld.committed, clampHeld.active, false
	}
	lastBottom := active
	bottomOffset := lastBottom.resolve()
	switch {
	case activeHasClearance:
		lastBottom = marginSet{}
	case collapsingWithFirst && ownCollapse[0] && !ownCollapse[1]:
		// the margins of blocks that all collapse through went out of the block's top,
		// which its end stands at
		bottomOffset, lastBottom = 0, marginSet{}
	case ownCollapse[1]:
		bottomOffset = 0
	}
	overflow = t.placeLineFloats(ctx, inLines, point{rInset.l, committed}, rInset, rBorder, rPadding, container,
		overflow)
	committed += rInset.b + bottomOffset
	if some(clampEnd) && !clamp.hides {
		committed, lastBottom = clampEnd+rInset.b, marginSet{}
	}
	res := blockResult{
		overflow:      overflow,
		height:        fmax(0, committed),
		reach:         reach,
		firstTop:      firstTop,
		lastBottom:    lastBottom,
		firstBaseline: firstBaseline,
		lastBaseline:  lastBaseline,
		lines:         clamp.lines - max(left, 0),
		clamped:       some(clampEnd),
	}

	return t.stackRuby(st, items, res)
}

// estimatedLeft is how far right of its room a block with margins margin (left the
// resolved left one) stands in a container of style st, free being the room it leaves.
func estimatedLeft(st *computed.Computed, margin rect, left, free float32) float32 {
	switch {
	case !some(margin.l) && !some(margin.r):
		return free / 2
	case !some(margin.l):
		return free
	case some(margin.r):
		return left + blockAlignOffset(st, free)
	}
	return left
}

// blockAlignOffset is how far right of its place a block with free room beside it and
// no auto margin stands in the container of style st: at its end under direction rtl,
// where the left margin gives way, unless the container's text-align places blocks
// (-webkit-left, -webkit-center, -webkit-right).
func blockAlignOffset(st *computed.Computed, free float32) float32 {
	switch st.TextAlign {
	case computed.BlockCenter:
		return free / 2
	case computed.BlockRight:
		return free
	case computed.BlockLeft:
		return 0
	case computed.Start, computed.End, computed.Left, computed.Right, computed.Center, computed.Justify:
	}
	if st.Dir == computed.RTL {
		return free
	}
	return 0
}

// raiseFloats moves the last count floats of items, which stand before the anonymous
// block anon of width w, up by what text-box-trim takes off its first line, but for
// those its lines placed below it: Chrome lays them out on that line, which the trim
// raises with what stands on it.
func (t *tree) raiseFloats(items []*blockItem, count int, anon *node, w float32) {
	c := anon.inline
	if c == nil || anon.box.Kind != box.AnonymousBlock {
		return
	}
	top, _ := t.trims(c, c.lines(w))
	if top == 0 {
		return
	}
	for i := len(items) - 1; i >= 0 && count > 0; i-- {
		if it := items[i]; it.float != computed.FloatNone && !outOfFlow(it.position) && it.final != nil {
			if lf := it.node.inLines; lf == nil || lf.first {
				it.final.location.y -= top
			}
			count--
		}
	}
}

// lineFloatItem is a float the lines after it place, with what its place adds to where
// they put its margin box.
type lineFloatItem struct {
	it     *blockItem
	lf     *lineFloat
	margin rect
	off    point
	out    output
}

// placeLineFloats gives the floats the lines of the block at corner placed their places
// in its parent, and places at its top those they did not, and returns the parent's
// overflow with theirs.
func (t *tree) placeLineFloats(ctx *blockContext, floats []lineFloatItem, corner point,
	rInset, rBorder, rPadding rect, container overflowContainer, overflow rect) rect {
	for _, f := range floats {
		at := point{corner.x + f.lf.at.x, corner.y + f.lf.at.y}
		if !f.lf.placed {
			at = ctx.place(f.lf.box, corner.y, f.lf.side, f.lf.clearing, false)
		}
		f.lf.pending = false
		loc := point{at.x + f.margin.l + f.off.x, at.y + f.margin.t + f.off.y}
		f.it.final.location = loc
		contributionLoc := point{loc.x - rInset.l + rPadding.l, loc.y - rBorder.t}
		overflow = overflow.union(overflowContribution(contributionLoc, f.out.size,
			f.out.overflow.rect, f.it.border, f.it.overflow, f.it.node, container, negativeEdges(f.margin)))
	}
	return overflow
}

// stepsOf is the steps n's children take in this layout, readied for its frame, when the
// block records them: a kept layout laid out for good, without a clamp or a float that
// reaches its children; nil otherwise.
func (t *tree) stepsOf(n *node, run runMode, clamp clampIn, f blockFrame, count int) *blockSteps {
	if t.keep == nil || n == nil || run != performLayout {
		return nil
	}
	if clamp.lines != 0 || floatsReach(n) {
		// laid out beside a float, or clamped: the steps taken before would place
		// its children where they stood without, once the float is gone
		n.steps = nil
		return nil
	}
	if n.steps == nil {
		n.steps = &blockSteps{}
	}
	n.steps.begin(f, count)

	return n.steps
}

// floatsReach reports whether n's own content places floats in the formatting context:
// its children's places move with them as they are placed, so no step of theirs holds.
// The floats placed before n are each child's own affair: its step keeps those its
// layout could see (stepSeen), and replays only among the same.
func floatsReach(n *node) bool {
	return n.holdsFloats
}

// stepSeen is what a child's layout, entering the formatting context at entry and
// reaching as lo says, could see of its floats, as the child's cache keys on them; nil
// where the context has none, or the child was not laid out in it.
func stepSeen(ctx *blockContext, entered bool, entry blockContext, lo output) *floatsSeen {
	if !entered || !ctx.hasFloats() {
		return nil
	}

	return entry.seenFrom(reachOf(lo))
}

// contributionOf is what a child of a block adds to its overflow: placed at loc, of size
// and overflowing by over, its margins resolved and inset its relative offset, in the
// block's padding box.
func contributionOf(
	it *blockItem,
	loc point,
	size size,
	over overflowRect,
	resolved rect,
	inset point,
	container overflowContainer,
	rInset, rBorder, rPadding rect,
) rect {
	contributionLoc := point{loc.x - rInset.l + rPadding.l, loc.y - rBorder.t}
	contribution := overflowContribution(contributionLoc, size,
		over.rect, it.border, it.overflow, it.node, container, negativeEdges(resolved))
	flowLoc := point{contributionLoc.x - inset.x, contributionLoc.y - inset.y}

	return contribution.union(inFlowBounds(it.node, flowLoc, size, container, resolved))
}
