package layout

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	"github.com/lantervale/ember/internal/computed"
)

// flexDir is a flex direction with its axes.
type flexDir computed.FlexDirection

func (d flexDir) isRow() bool    { return d == flexDir(computed.Row) || d == flexDir(computed.RowReverse) }
func (d flexDir) isColumn() bool { return !d.isRow() }
func (d flexDir) isReverse() bool {
	return d == flexDir(computed.RowReverse) || d == flexDir(computed.ColumnReverse)
}

func (d flexDir) main() axis {
	if d.isRow() {
		return horizontal
	}
	return vertical
}

func (d flexDir) cross() axis { return d.main().other() }

func (d flexDir) mainStart(r rect) float32 {
	if d.isRow() {
		return r.l
	}
	return r.t
}

func (d flexDir) mainEnd(r rect) float32 {
	if d.isRow() {
		return r.r
	}
	return r.b
}

func (d flexDir) crossStart(r rect) float32 {
	if d.isRow() {
		return r.t
	}
	return r.l
}

func (d flexDir) crossEnd(r rect) float32 {
	if d.isRow() {
		return r.b
	}
	return r.r
}

func (d flexDir) mainSum(r rect) float32  { return d.mainStart(r) + d.mainEnd(r) }
func (d flexDir) crossSum(r rect) float32 { return d.crossStart(r) + d.crossEnd(r) }

func (d flexDir) autoMainStart(a autoEdges) bool {
	if d.isRow() {
		return a.l
	}
	return a.t
}

func (d flexDir) autoMainEnd(a autoEdges) bool {
	if d.isRow() {
		return a.r
	}
	return a.b
}

func (d flexDir) autoCrossStart(a autoEdges) bool {
	if d.isRow() {
		return a.t
	}
	return a.l
}

func (d flexDir) autoCrossEnd(a autoEdges) bool {
	if d.isRow() {
		return a.b
	}
	return a.r
}

func (d flexDir) mainLength(s computed.Size[computed.Length]) computed.Length {
	if d.isRow() {
		return s.Width
	}
	return s.Height
}

func (d flexDir) crossLength(s computed.Size[computed.Length]) computed.Length {
	if d.isRow() {
		return s.Height
	}
	return s.Width
}

type flexItem struct {
	node      *node
	order     uint32
	size      size
	sizeStyle computed.Size[computed.Length]
	// compressed is the size of a compressible control with its percentages counted as nothing,
	// what it shrinks to at its narrowest; none along an axis its size has no percentage on.
	compressed              size
	minSize, maxSize        size
	aspectRatio             float32
	alignSelf               computed.Align
	safe                    bool
	overflow                computed.Size[computed.Overflow]
	scrollbarWidth          float32
	shrink, grow            float32
	basisIsDefinite         bool
	resolvedMinimumMainSize float32
	relativeInset           size
	margin                  rect
	marginIsAuto            autoEdges
	padding, border         rect
	flexBasis               float32
	innerFlexBasis          float32
	violation               float32
	frozen                  bool
	contentFlexFraction     float32
	hypotheticalInnerSize   size
	hypotheticalOuterSize   size
	targetSize              size
	outerTargetSize         size
	baseline                float32
	synthetic               float32
	lastBaseline            float32
	offsetMain, offsetCross float32
	oof                     []oofCandidate
}

func (it *flexItem) boxSizingAdjustment() size {
	if contentBox(it.node.st) {
		return it.padding.add(it.border).sum()
	}
	return size{}
}

func (it *flexItem) isScrollContainer() bool {
	return scrollContainer(it.overflow.Width) || scrollContainer(it.overflow.Height)
}

func (it *flexItem) isStretched(d flexDir) bool {
	return !d.autoCrossStart(it.marginIsAuto) && !d.autoCrossEnd(it.marginIsAuto) &&
		it.alignSelf == computed.AlignStretch && d.crossLength(it.sizeStyle).Kind == computed.Auto
}

// sizedCrossKnown is the cross size an item of a calc-size() cross size is
// measured at for its flex base size: the size an auto basis stretches
// to, else its content's min-content or max-content size, no more than avail but for
// max-content, worked through the calculation.
func (t *tree) sizedCrossKnown(it *flexItem, cross float32, avail space, parent size, c *flexConstants) float32 {
	d := c.dir
	if !some(cross) || d.crossLength(it.sizeStyle).Kind != computed.Auto {
		content := maxContentSpace
		if d.crossLength(it.sizeStyle).Kind == computed.MinContent {
			content = minContentSpace
		}
		spaces := maxContentSpaces.with(d.cross(), content)
		measured := t.measureChildSize(it.node, noSize, parent, spaces, contentSize, d.cross(), [2]bool{})
		cross = measured
		if d.crossLength(it.sizeStyle).Kind != computed.MaxContent && avail.kind == definite {
			cross = fmin(measured, avail.v)
		}
	}

	return it.sizedCross(d, cross, c)
}

// stretchedCross is the cross size that a stretched item has while its main size is worked out: the
// room, or that of its content where it has proportions and its line may have others beside it.
func (t *tree) stretchedCross(it *flexItem, room space, parent size, c *flexConstants) float32 {
	if !c.isWrap || !it.node.replaced && !some(it.aspectRatio) {
		return room.value()
	}
	if c.isRow || !some(it.aspectRatio) {
		return none
	}
	avail := spaces{room, maxContentSpace}

	return t.measureChildSize(it.node, noSize, parent, avail, contentSize, horizontal, [2]bool{})
}

// sizedCross is cross, the cross size an item's content gives it, worked
// through its calc-size() cross size; a stretch basis is worked where the
// item stretches, and any other size is cross itself.
func (it *flexItem) sizedCross(d flexDir, cross float32, c *flexConstants) float32 {
	l := d.crossLength(it.sizeStyle)
	if l.Kind == computed.Stretch {
		return cross
	}
	adj := it.boxSizingAdjustment().get(d.cross())

	return sizedLength(l, cross, adj, c.nodeInnerSize.get(d.cross()))
}

func (it *flexItem) baselineAligned(d flexDir) bool {
	return it.alignSelf.Baseline() && !d.autoCrossStart(it.marginIsAuto) && !d.autoCrossEnd(it.marginIsAuto)
}

// atCrossEnd reports whether a baseline-aligned item shares its baseline with the items
// packed at its line's cross end: on its last baseline, or its first in wrap-reverse.
func (it *flexItem) atCrossEnd(c *flexConstants) bool {
	return (it.alignSelf == computed.AlignLastBaseline) != c.isWrapReverse
}

type flexLine struct {
	items       []*flexItem
	crossSize   float32
	offsetCross float32
}

type flexConstants struct {
	// unit is the layout units a point holds.
	unit                  float32
	dir                   flexDir
	isRow, isColumn       bool
	isWrap, isWrapReverse bool
	// balance is flex-wrap: balance, and lineCount flex-line-count.
	balance                 bool
	lineCount               int
	minSize, maxSize        size
	border                  rect
	contentBoxInset         rect
	paddingBoxInset         rect
	padding                 rect
	scrollbarGutter         point
	gutter                  rect
	isScrollContainer       bool
	paddedOverflow          bool
	gap                     size
	alignItems              computed.Align
	alignContent            alignment
	justifyContent          alignment
	nodeOuterSize           size
	nodeInnerSize           size
	knownMainSizeIsDefinite bool
	hasDefiniteMainSize     bool
	// maxMainIsDefinite reports a max size along the lines that is a length, which breaks them
	// where the size itself is not decided; a share of such a container's own is none.
	maxMainIsDefinite    bool
	hasDefiniteCrossSize bool
	crossAvailIsDefinite bool
	// webkitBox is display: -webkit-box: its items flex by -webkit-box-flex, stand in
	// -webkit-box-ordinal-group's order, align as the box says, shrink to nothing at
	// least, and a row's are no wider than it.
	webkitBox          bool
	containerSize      size
	innerContainerSize size
}

func (c *flexConstants) scrollOriginReversed() [2]bool {
	main, cross := c.dir.isReverse(), c.isWrapReverse
	if c.isColumn {
		return [2]bool{cross, main}
	}
	return [2]bool{main, cross}
}

// physicalJustify is a justify-content of left (start) or right (end) on a main axis, as
// Chrome takes it: line-left and line-right along a row, the line-left of a right-to-left
// one its end; the sides they name along a column across a vertical writing mode, left
// its end where blocks stack from the right; start along a column down the page.
func physicalJustify(k computed.Align, row bool, st *computed.Computed) computed.Align {
	var flip bool
	switch {
	case row:
		flip = st.Dir == computed.RTL
	case st.Mode.Vertical():
		flip = st.Mode.BlockFromRight()
	default:
		return computed.AlignStart
	}
	if !flip {
		return k
	}
	if k == computed.AlignStart {
		return computed.AlignEnd
	}
	return computed.AlignStart
}

// lineRoom is the room across a line of a balanced container with v across it all: v
// less the gaps between flex-line-count lines, shared among them. Chrome leaves the
// room of a container that wraps without balancing whole, whatever its line count.
func (c *flexConstants) lineRoom(v float32) float32 {
	if !c.balance || c.lineCount <= 1 {
		return v
	}
	n := float32(c.lineCount)
	return fmax((v-(n-1)*c.gap.get(c.dir.cross()))/n, 0)
}

func normalToStretch(a computed.Align) computed.Align {
	if a == computed.AlignNormal {
		return computed.AlignStretch
	}
	return a
}

// flex lays out a flex container, CSS Flexbox §9, Taffy's compute_flexbox_layout.
func (t *tree) flex(n *node, in input) output {
	st := n.st
	ratio := aspectRatio(st)
	padding := edges(st.Padding, in.parent.w)
	border := n.borders()
	pbSum := padding.sum().add(border.sum())
	adj := boxSizingAdjustment(st, pbSum)
	minSize := stretched(resolveMinSize(st, in.parent).withAspectRatio(ratio).mAdd(adj), st.MinSize, st, in.parent)
	maxSize := stretched(resolveMaxSize(st, in.parent).withAspectRatio(ratio).mAdd(adj), st.MaxSize, st, in.parent)
	clamped := noSize
	if in.sizing == inherentSize {
		clamped = resolveSize(st.Size, in.parent).withAspectRatio(ratio).mAdd(adj).mClamp(minSize, maxSize)
	}
	minMax := size{definiteMinMax(minSize.w, maxSize.w), definiteMinMax(minSize.h, maxSize.h)}
	styled := in.known.or(minMax.or(clamped).mMax(pbSum))
	if in.run == computeSize {
		if styled.both() {
			return sizeOutput(styled)
		}
		if in.axis == axisHorizontal && some(styled.w) {
			return sizeOutput(size{styled.w, 0})
		}
	}
	knownIsDefinite := bools{
		w: in.knownIsDefinite.w || !some(in.known.w),
		h: in.knownIsDefinite.h || !some(in.known.h),
	}
	sub := in
	sub.known = styled
	sub.knownIsDefinite = knownIsDefinite
	return t.flexPreliminary(n, sub)
}

//nolint:nestif // Taffy's flexbox compute_preliminary, kept in its shape
func (t *tree) flexPreliminary(n *node, in input) output {
	c := t.flexConstants(n, in.known, in.knownIsDefinite, in.parent, in.avail)
	items := t.flexItems(n, c)
	if len(items) == 0 && !hasOutOfFlowOrHidden(n) {
		return t.flexEmpty(in, c)
	}
	if w := t.widthOfColumn(n, in, items, c); some(w) {
		return t.flexInWidth(n, in, w)
	}
	avail := flexAvailableSpace(in.known, in.avail, c)
	t.flexBaseSizes(c, avail, items)
	lines := collectFlexLines(c, avail, items)
	d := c.dir
	if inner := c.nodeInnerSize.get(d.main()); some(inner) {
		c.innerContainerSize.set(d.main(), inner)
		c.containerSize.set(d.main(), inner+d.mainSum(c.contentBoxInset))
	} else {
		narrowest := func() float32 {
			narrow := in.avail.with(d.main(), minContentSpace)

			return t.measureChildSize(n, in.known, in.parent, narrow, inherentSize, d.main(), [2]bool{})
		}
		t.flexContainerMainSize(avail, lines, c, narrowest)
		c.nodeInnerSize.set(d.main(), c.innerContainerSize.get(d.main()))
		c.nodeOuterSize.set(d.main(), c.containerSize.get(d.main()))
		gapLen := n.st.Gap.Width
		if d.isColumn() {
			gapLen = n.st.Gap.Height
		}
		c.gap.set(d.main(), or(resolve(gapLen, c.innerContainerSize.get(d.main())), 0))
	}
	if in.run == computeSize && mainIsRequested(d, in.axis) {
		return sizeOutput(size{}.with(d.main(), c.containerSize.get(d.main())))
	}
	for _, l := range lines {
		resolveFlexibleLengths(l, c)
	}
	for _, l := range lines {
		t.hypotheticalCrossSize(l, c, in.known, avail)
	}
	t.childrenBaselines(in.known, avail, lines, c)
	calculateCrossSize(lines, in.known, c)
	alignContentStretch(lines, in.known, c)
	determineUsedCrossSize(lines, c)
	distributeRemainingFreeSpace(lines, c)
	resolveCrossAutoMargins(lines, c)
	totalCross := flexContainerCrossSize(lines, in.known, c)
	if in.run == computeSize {
		return sizeOutput(c.containerSize)
	}
	alignLines(lines, c, totalCross)
	inflowOverflow := t.flexFinalPass(lines, c)
	candidates := t.flexOOFCandidates(n, c, lines)
	area := oofArea{
		size:   c.containerSize.sub(c.paddingBoxInset.sum()),
		offset: point{c.paddingBoxInset.l, c.paddingBoxInset.t},
	}
	for i, k := range n.kids {
		if k.st.Display == computed.DisplayNone {
			k.unrounded = placed{order: uint32(i)}
			t.performChildLayout(k, noSize, noSize, maxContentSpaces, contentSize)
		}
	}
	first, synthetic := none, float32(0)
	var firstLine *flexLine
	if len(lines) > 0 {
		firstLine = lines[0]
		if c.isWrapReverse {
			firstLine = lines[len(lines)-1]
		}
	}
	if firstLine != nil && len(firstLine.items) > 0 {
		if c.isColumn {
			it := firstLine.items[0]
			if d.isReverse() {
				it = firstLine.items[len(firstLine.items)-1]
			}
			first, synthetic = it.baseline, it.synthetic
		} else {
			first, synthetic = firstLine.items[0].baseline, firstLine.items[0].synthetic
			for _, it := range firstLine.items {
				if it.baselineAligned(d) {
					first, synthetic = it.baseline, it.synthetic
					break
				}
			}
		}
	}
	out := output{
		size: c.containerSize,
		overflow: finalizeOverflow(inflowOverflow,
			c.containerSize.sub(c.border.sum()).sub(size{c.scrollbarGutter.x, c.scrollbarGutter.y}),
			c.scrollOriginReversed(), c.isScrollContainer),
		firstBaseline: first,
		synthetic:     synthetic,
		lastBaseline:  flexLastBaseline(lines, c),
		oof:           candidates,
		area:          &area,
	}
	return out
}

// flexLastBaseline is a flex container's last baseline: that of its last line's items on
// their last baseline, else the last baseline of its endmost item.
func flexLastBaseline(lines []*flexLine, c *flexConstants) float32 {
	if len(lines) == 0 {
		return none
	}
	l := lines[len(lines)-1]
	if c.isWrapReverse {
		l = lines[0]
	}
	if len(l.items) == 0 {
		return none
	}
	if c.isRow {
		for _, it := range l.items {
			if it.baselineAligned(c.dir) && it.alignSelf == computed.AlignLastBaseline {
				return it.lastBaseline
			}
		}
	}
	it := l.items[len(l.items)-1]
	if c.isColumn && c.dir.isReverse() {
		it = l.items[0]
	}
	return it.lastBaseline
}

func hasOutOfFlowOrHidden(n *node) bool {
	for _, k := range n.kids {
		if outOfFlow(k.st.Position) || k.st.Display == computed.DisplayNone {
			return true
		}
	}
	return false
}

func mainIsRequested(d flexDir, a requestedAxis) bool {
	if d.isRow() {
		return a == axisHorizontal
	}
	return a == axisVertical
}

func (t *tree) flexEmpty(in input, c *flexConstants) output {
	d := c.dir
	avail := flexAvailableSpace(in.known, in.avail, c)
	if inner := c.nodeInnerSize.get(d.main()); some(inner) {
		c.innerContainerSize.set(d.main(), inner)
		c.containerSize.set(d.main(), inner+d.mainSum(c.contentBoxInset))
	} else {
		t.flexContainerMainSize(avail, nil, c, func() float32 { return 0 })
	}
	if in.run == computeSize && mainIsRequested(d, in.axis) {
		return sizeOutput(size{}.with(d.main(), c.containerSize.get(d.main())))
	}
	flexContainerCrossSize(nil, in.known, c)
	out := sizeOutput(c.containerSize)
	out.overflow = finalizeOverflow(rect{},
		c.containerSize.sub(c.border.sum()).sub(size{c.scrollbarGutter.x, c.scrollbarGutter.y}),
		c.scrollOriginReversed(), c.isScrollContainer)
	out.area = &oofArea{}
	return out
}

func (t *tree) flexConstants(n *node, known size, knownIsDefinite bools, parent size, avail spaces) *flexConstants {
	st := n.st
	d := flexDir(st.Direction)
	ratio := aspectRatio(st)
	padding := edges(st.Padding, parent.w)
	border := n.borders()
	adj := boxSizingAdjustment(st, padding.sum().add(border.sum()))
	alignContent := align(st.AlignContent)
	if alignContent.keyword == computed.AlignNormal {
		alignContent.keyword = computed.AlignStretch
	}
	justify := align(st.JustifyContent)
	if justify.keyword == computed.AlignNormal {
		justify.keyword = computed.AlignFlexStart
	}
	if st.JustifyContent.LineSide() {
		justify.keyword = physicalJustify(justify.keyword, d.isRow(), st)
	}
	gutter := n.ownGutter()
	ge := mirroredGutterEdges(st, gutter)
	inset := padding.add(border).add(ge)
	paddingBoxInset := border.add(ge)
	inner := known.mSub(inset.sum())
	hasMain := knownIsDefinite.get(d.main()) && some(known.get(d.main()))
	hasCross := knownIsDefinite.get(d.cross()) && some(known.get(d.cross()))
	gapBasis := inner.or(size{})
	return &flexConstants{
		unit:                    unitsPerPoint(t.fonts),
		dir:                     d,
		isRow:                   d.isRow(),
		isColumn:                d.isColumn(),
		isWrap:                  st.Wrap != computed.NoWrap,
		isWrapReverse:           st.Wrap.Reverse(),
		balance:                 st.Wrap.Balance(),
		lineCount:               max(st.LineCount, 1),
		minSize:                 transferred(resolveMinSize(st, parent), ratio, known).mAdd(adj),
		maxSize:                 transferred(resolveMaxSize(st, parent), ratio, known).mAdd(adj),
		border:                  border,
		contentBoxInset:         inset,
		paddingBoxInset:         paddingBoxInset,
		padding:                 padding,
		scrollbarGutter:         gutter,
		gutter:                  ge,
		isScrollContainer:       isScrollContainer(st),
		paddedOverflow:          paddedOverflow(st),
		gap:                     size{resolveOrZero(st.Gap.Width, gapBasis.w), resolveOrZero(st.Gap.Height, gapBasis.h)},
		alignItems:              normalToStretch(st.AlignItems),
		alignContent:            alignContent,
		justifyContent:          justify,
		nodeOuterSize:           known,
		nodeInnerSize:           inner,
		knownMainSizeIsDefinite: knownIsDefinite.get(d.main()),
		hasDefiniteMainSize:     hasMain,
		maxMainIsDefinite:       some(resolve(d.mainLength(st.MaxSize), none)),
		hasDefiniteCrossSize:    hasCross,
		crossAvailIsDefinite:    hasCross || avail.get(d.cross()).definite(),
		webkitBox:               st.WebkitBox,
	}
}

// transferred is a min or max size with what the aspect ratio transfers from the other
// axis, except into an axis whose size is already known: a stretched item keeps its size.
func transferred(limit size, ratio float32, known size) size {
	t := limit.withAspectRatio(ratio)
	if some(known.w) && !some(limit.w) {
		t.w = none
	}
	if some(known.h) && !some(limit.h) {
		t.h = none
	}
	return t
}

func relativeInset(inset rect, d flexDir) size {
	mainV := or(d.mainStart(inset), or(-d.mainEnd(inset), 0))
	crossV := or(d.crossStart(inset), or(-d.crossEnd(inset), 0))
	return size{}.with(d.main(), mainV).with(d.cross(), crossV)
}

func (t *tree) flexItems(n *node, c *flexConstants) []*flexItem {
	percentBasis := c.nodeInnerSize
	if !c.knownMainSizeIsDefinite {
		percentBasis = percentBasis.with(c.dir.main(), none)
	}
	items := make([]*flexItem, 0, len(n.kids))
	all := make([]flexItem, len(n.kids))
	for i, k := range n.kids {
		st := k.st
		if outOfFlow(st.Position) || st.Display == computed.DisplayNone {
			continue
		}
		ratio := k.styledRatio()
		padding := edges(st.Padding, c.nodeInnerSize.w)
		border := k.borders()
		adj := boxSizingAdjustment(st, padding.add(border).sum())
		minSize := stretched(resolveMinSize(st, percentBasis).mAdd(adj), st.MinSize, st, percentBasis)
		maxSize := stretched(resolveMaxSize(st, percentBasis).mAdd(adj), st.MaxSize, st, percentBasis)
		minSize, maxSize = t.withContentLimits(k, minSize, maxSize, percentBasis)
		it := &all[i]
		*it = flexItem{
			node:  k,
			order: uint32(i),
			size: stretched(resolveSize(st.Size, percentBasis).withAspectRatio(ratio).mAdd(adj), st.Size, st,
				percentBasis),
			sizeStyle:      st.Size,
			compressed:     compressedSize(k, adj),
			minSize:        minSize,
			maxSize:        maxSize,
			aspectRatio:    ratio,
			margin:         edges(st.Margin, c.nodeInnerSize.w),
			marginIsAuto:   autoMargins(st),
			padding:        padding,
			border:         border,
			overflow:       st.Overflow,
			scrollbarWidth: st.ScrollbarWidth,
			grow:           st.Grow,
			shrink:         st.Shrink,
		}
		self := st.AlignSelf
		if c.webkitBox {
			it.grow, it.shrink, self = st.BoxFlex, st.BoxFlex, computed.AlignAuto
		}
		if self == computed.AlignAuto {
			self = c.alignItems
		}
		self = sided(self, k, n, c.dir.cross())
		it.alignSelf, it.safe = normalToStretch(self).Position(), self.Safe()
		if st.Position == computed.Relative {
			inset := rect{
				l: resolve(st.Inset.Left, c.nodeInnerSize.w), r: resolve(st.Inset.Right, c.nodeInnerSize.w),
				t: resolve(st.Inset.Top, c.nodeInnerSize.h), b: resolve(st.Inset.Bottom, c.nodeInnerSize.h),
			}
			it.relativeInset = relativeInset(inset, c.dir)
		}
		items = append(items, it)
	}
	order := func(it *flexItem) int { return it.node.st.Order }
	if c.webkitBox {
		order = func(it *flexItem) int { return it.node.st.BoxOrdinal }
	}
	slices.SortStableFunc(items, func(a, b *flexItem) int { return cmp.Compare(order(a), order(b)) })
	return items
}

func flexAvailableSpace(known size, outer spaces, c *flexConstants) spaces {
	w := outer.w.mSub(c.contentBoxInset.horizontal()).mMax(0)
	if some(known.w) {
		w = def(fmax(known.w-c.contentBoxInset.horizontal(), 0))
	}
	h := outer.h.mSub(c.contentBoxInset.vertical()).mMax(0)
	if some(known.h) {
		h = def(fmax(known.h-c.contentBoxInset.vertical(), 0))
	}
	return spaces{w, h}
}

func automaticMinSize(o computed.Size[computed.Overflow]) size {
	s := noSize
	if scrollContainer(o.Width) {
		s.w = 0
	}
	if scrollContainer(o.Height) {
		s.h = 0
	}
	return s
}

//nolint:cyclop,funlen,gocognit,gocyclo,nestif // Taffy's determine_flex_base_size, kept in its shape
func (t *tree) flexBaseSizes(c *flexConstants, avail spaces, items []*flexItem) {
	d := c.dir
	for _, it := range items {
		st := it.node.st
		crossParent := c.nodeInnerSize.get(d.cross())
		childParent := noSize.with(d.cross(), crossParent)
		if d.isRow() {
			// its padding in percent is a share of the row's width
			childParent.w = c.nodeInnerSize.w
		}
		tMin := it.minSize.withAspectRatio(it.aspectRatio)
		tMax := it.maxSize.withAspectRatio(it.aspectRatio)
		minCross, maxCross := tMin.get(d.cross()), tMax.get(d.cross())
		var crossAvail space
		switch a := avail.get(d.cross()); a.kind {
		case definite:
			crossAvail = def(mClamp(fmax(c.lineRoom(or(crossParent, a.v))-d.crossSum(it.margin), 0), minCross, maxCross))
		case minContent:
			crossAvail = spaceOr(minCross, minContentSpace)
		case maxContent:
			crossAvail = spaceOr(maxCross, maxContentSpace)
		}
		crossIsDefinite := some(it.size.get(d.cross()))
		ckd := it.size.with(d.main(), none)
		ckd.set(d.cross(), mClamp(ckd.get(d.cross()), tMin.get(d.cross()), tMax.get(d.cross())))
		if it.alignSelf == computed.AlignStretch && !d.autoCrossStart(it.marginIsAuto) &&
			!d.autoCrossEnd(it.marginIsAuto) && !some(ckd.get(d.cross())) {
			crossIsDefinite = !c.isWrap && c.hasDefiniteCrossSize && some(crossParent)
			ckd.set(d.cross(), t.stretchedCross(it, crossAvail, childParent, c))
		}
		if l := d.crossLength(it.sizeStyle); l.Sized && l.Kind != computed.Stretch && l.Kind != computed.Fixed {
			ckd.set(d.cross(), t.sizedCrossKnown(it, ckd.get(d.cross()), crossAvail, childParent, c))
		}
		adjMain := it.boxSizingAdjustment().get(d.main())
		percentMain := none
		if c.knownMainSizeIsDefinite {
			percentMain = c.nodeInnerSize.get(d.main())
		}
		basisStyle := st.Basis
		basis := mAdd(resolve(basisStyle, percentMain), adjMain)
		it.flexBasis = func() float32 {
			mainSize := it.size.get(d.main())
			stretch := fmax(mSub(percentMain, d.mainSum(it.margin)), 0)
			if !some(percentMain) {
				stretch = none
			}
			keywordAvail := space{kind: 255}
			if isSizingKeyword(basisStyle) {
				if k, s := resolveSizingKeyword(basisStyle, stretch, percentMain); k == keywordMeasure {
					keywordAvail = s
				}
			} else {
				b := basis
				if !some(b) && basisStyle.Kind == computed.Auto {
					b = mainSize
				}
				if basisStyle.Kind == computed.Stretch {
					b = stretch
				}
				if some(b) {
					it.basisIsDefinite = true
					return b
				}
				if basisStyle.Kind == computed.Auto {
					if k, s := resolveSizingKeyword(d.mainLength(it.sizeStyle), stretch, percentMain); k == keywordMeasure {
						keywordAvail = s
					}
				}
			}
			if b, ok := it.transferred(d, ckd, crossIsDefinite); ok {
				it.basisIsDefinite = true
				return b
			}
			mainAvail := maxContentSpace
			if avail.get(d.main()).kind == minContent {
				mainAvail = minContentSpace
			}
			if keywordAvail.kind != 255 {
				mainAvail = keywordAvail
			}
			if room, ok := fillRoom(c, it); ok {
				mainAvail = room
			}
			if c.webkitBox && d.isRow() && some(stretch) && mainAvail.kind == maxContent {
				// A -webkit-box's item is no wider than the box: fit-content, not max-content.
				mainAvail = def(stretch)
			}
			childAvail := maxContentSpaces.with(d.main(), mainAvail).with(d.cross(), crossAvail)
			measured := t.measureChildSize(it.node, ckd, childParent, childAvail, contentSize, d.main(), [2]bool{})
			if crossIsDefinite {
				return measured
			}
			return it.replacedMain(d, measured)
		}()
		if basisStyle.Kind == computed.Auto {
			it.flexBasis = sizedLength(d.mainLength(it.sizeStyle), it.flexBasis, adjMain, percentMain)
		}
		it.flexBasis = sizedLength(basisStyle, it.flexBasis, adjMain, percentMain)
		pbMain := d.mainSum(it.padding) + d.mainSum(it.border)
		it.flexBasis = fmax(it.flexBasis, pbMain)
		it.innerFlexBasis = it.flexBasis - pbMain
		pbSums := it.padding.add(it.border).sum()
		if crossIsDefinite && d.main() == vertical {
			it.minSize, it.maxSize = t.heightLimitsAt(it.node, it.minSize, it.maxSize, childParent, ckd.w)
			tMin = it.minSize.withAspectRatio(it.aspectRatio)
			tMax = it.maxSize.withAspectRatio(it.aspectRatio)
		}
		explicitMin := it.minSize.get(d.main())
		compressed := it.compressed.get(d.main())
		styleMinMain := it.minSize.or(automaticMinSize(it.overflow)).get(d.main())
		if c.webkitBox && !some(styleMinMain) {
			styleMinMain = 0
		}
		switch {
		case some(explicitMin):
			it.resolvedMinimumMainSize = explicitMin
		case some(compressed):
			// CSS Sizing 3: a compressible control is as narrow as its size without its percentage.
			narrowest := mMin(compressed, tMax.get(d.main()))
			it.resolvedMinimumMainSize = mMax(narrowest, pbSums.get(d.main()))
		case some(styleMinMain):
			it.resolvedMinimumMainSize = styleMinMain
		case it.node.isSvg():
			it.resolvedMinimumMainSize = pbSums.get(d.main())
		default:
			childAvail := spaces{minContentSpace, minContentSpace}.with(d.cross(), crossAvail)
			if room, ok := fillRoom(c, it); ok {
				childAvail = childAvail.with(d.main(), room)
			}
			// a picture with proportions alone is as small as its definite cross size makes it
			minContentMain, ok := it.transferred(d, ckd, crossIsDefinite)
			if !ok || !it.node.fills() {
				minContentMain = t.measureChildSize(it.node, ckd, childParent, childAvail, contentSize, d.main(), [2]bool{})
				if !crossIsDefinite {
					minContentMain = it.replacedMain(d, minContentMain)
				}
			}
			clampedMin := mMin(mMin(minContentMain, it.size.get(d.main())), tMax.get(d.main()))
			it.resolvedMinimumMainSize = mMax(clampedMin, pbSums.get(d.main()))
		}
		hypMin := mMax(mMax(it.resolvedMinimumMainSize, tMin.get(d.main())), pbSums.get(d.main()))
		hypInner := mClamp(it.flexBasis, hypMin, tMax.get(d.main()))
		it.hypotheticalInnerSize.set(d.main(), hypInner)
		it.hypotheticalOuterSize.set(d.main(), hypInner+d.mainSum(it.margin))
	}
}

// compressedSize is n's size with its percentages resolved against nothing, box-sizing's
// adjustment added, along each axis its size has a percentage on, when n is a compressible
// control.
func compressedSize(n *node, adj size) size {
	out := noSize
	if !compressibleControl(n) {
		return out
	}

	nothing := size{0, 0}
	resolved := resolveSize(n.st.Size, nothing).mAdd(adj)

	if hasPercent(n.st.Size.Width) {
		out.w = resolved.w
	}
	if hasPercent(n.st.Size.Height) {
		out.h = resolved.h
	}
	return out
}

// narrowestRow is the main size of a row at its narrowest: what its items ask for one beside
// the other, or the most that one asks for where they wrap.
func (t *tree) narrowestRow(avail spaces, lines []*flexLine, c *flexConstants) float32 {
	total, widest, items := float32(0), float32(0), 0
	for _, l := range lines {
		for _, it := range l.items {
			asked := t.askedWidth(it, avail, c)
			if !c.isWrap {
				asked = it.movedWidth(asked)
			}
			outer := asked + it.margin.horizontal()

			total += outer
			widest = fmax(widest, outer)
			items++
		}
	}
	if c.isWrap {
		return widest
	}

	return total + sumAxisGaps(c.gap.w, items)
}

// widthOfColumn is the width of n, a column with none of its own, where its layout alone does not
// find it; none where it does, and for a row.
func (t *tree) widthOfColumn(n *node, in input, items []*flexItem, c *flexConstants) float32 {
	switch {
	case some(in.known.w) || !c.isColumn:
		return none
	case c.widthIsOfItsPictures(items):
		return t.columnWidth(items, in.avail.w, c)
	case c.isWrap && in.avail.w.kind != maxContent:
		return t.wrappingColumnWidth(n, in, items, c)
	}

	return none
}

// flexInWidth lays out n, a column with no width of its own, in the width w found for it.
func (t *tree) flexInWidth(n *node, in input, w float32) output {
	if in.run == computeSize && in.axis == axisHorizontal {
		return sizeOutput(size{w, 0})
	}

	in.known.w = w
	in.knownIsDefinite.w = true

	return t.flexPreliminary(n, in)
}

// widthIsOfItsPictures reports a column of one line that holds a picture or a compressible
// control: what these ask of its width is not what they take of it.
func (c *flexConstants) widthIsOfItsPictures(items []*flexItem) bool {
	if !c.isColumn || c.isWrap {
		return false
	}

	return slices.ContainsFunc(items, func(it *flexItem) bool {
		return it.node.replaced || compressibleControl(it.node)
	})
}

// columnWidth is the width of a column with none of its own in the room avail: the room, between
// the most that an item asks for at its narrowest and the most that one asks for at its widest.
func (t *tree) columnWidth(items []*flexItem, avail space, c *flexConstants) float32 {
	inset := c.contentBoxInset.horizontal()
	width := float32(0)

	if avail.kind != minContent {
		width = t.widestAsked(items, maxContentSpace)
	}
	if avail.definite() {
		width = fmin(width, fmax(avail.v-inset, 0))
	}
	if avail.kind != maxContent {
		width = fmax(width, t.widestAsked(items, minContentSpace))
	}

	return fmax(mClamp(width+inset, c.minSize.w, c.maxSize.w), inset)
}

// wrapsColumn reports a flex column that breaks its items into lines side by side, whose width
// at its widest follows its height.
func (n *node) wrapsColumn() bool {
	st := n.st
	flex := st.Display == computed.FlexDisplay || st.Display == computed.InlineFlex

	return flex && st.Wrap != computed.NoWrap && flexDir(st.Direction).isColumn()
}

// wrappingColumnWidth is the width of n, a column that wraps with no width of its own: its room,
// between its widest item at its narrowest and what its lines take side by side.
func (t *tree) wrappingColumnWidth(n *node, in input, items []*flexItem, c *flexConstants) float32 {
	narrowest := t.columnWidth(items, minContentSpace, c)
	if in.avail.w.kind == minContent {
		return narrowest
	}

	widest := in
	widest.run = computeSize
	widest.axis = axisHorizontal
	widest.avail.w = maxContentSpace
	lines := t.computeChild(n, widest).size.w

	return fmax(fmin(lines, in.avail.w.v), narrowest)
}

// widestAsked is the most that an item of a column asks of its width in the room avail, its
// margins included.
func (t *tree) widestAsked(items []*flexItem, avail space) float32 {
	widest := float32(0)
	for _, it := range items {
		widest = fmax(widest, t.askedOfColumn(it, avail)+it.margin.horizontal())
	}

	return widest
}

// askedOfColumn is the width that an item of a column asks for in the room avail.
func (t *tree) askedOfColumn(it *flexItem, avail space) float32 {
	edges := it.padding.add(it.border).horizontal()
	if avail.kind == minContent && it.asksNoWidth() {
		return fmax(or(it.minSize.w, 0), edges)
	}

	known := it.size.mClamp(it.minSize, it.maxSize)
	asked := known.w
	if !some(asked) {
		if kind, room := resolveSizingKeyword(it.node.st.Size.Width, none, none); kind == keywordMeasure {
			avail = room
		}
		room := spaces{avail, maxContentSpace}
		asked = t.measureChildSize(it.node, known, noSize, room, inherentSize, horizontal, [2]bool{})
	}

	return fmax(mClamp(asked, it.minSize.w, it.maxSize.w), edges)
}

// widestBesideBasis is the most that an item with a flex-basis asks a wrapping row for at its
// narrowest, which its basis may be less than; 0 where none has one.
func (t *tree) widestBesideBasis(avail spaces, lines []*flexLine, c *flexConstants) float32 {
	narrow := avail.with(horizontal, minContentSpace)
	widest := float32(0)
	for _, l := range lines {
		for _, it := range l.items {
			if it.basisIsWritten() {
				widest = fmax(widest, t.askedWidth(it, narrow, c)+it.margin.horizontal())
			}
		}
	}

	return widest
}

// basisIsWritten reports an item whose flex-basis is a length or a percentage.
func (it *flexItem) basisIsWritten() bool {
	basis := it.node.st.Basis

	return basis.Kind != computed.Auto && !isSizingKeyword(basis)
}

// askedWidth is the width that an item of a row asks for in the room avail, its margins left
// out: its width, else its content's, within its limits.
func (t *tree) askedWidth(it *flexItem, avail spaces, c *flexConstants) float32 {
	edges := it.padding.add(it.border).horizontal()
	width := it.node.st.Size.Width

	switch {
	case avail.w.kind == minContent && it.asksNoWidth():
		return fmax(or(it.minSize.w, 0), edges)
	case isSizingKeyword(width):
		return fmax(mClamp(it.flexBasis, it.minSize.w, it.maxSize.w), edges)
	case some(it.size.w):
		return fmax(mClamp(it.size.w, it.minSize.w, it.maxSize.w), edges)
	}

	return fmax(mClamp(t.contentMain(it, avail, c), it.minSize.w, it.maxSize.w), edges)
}

// asksNoWidth reports an item that asks its row for no width at its narrowest: a picture whose
// width or max-width is a share of the row's, and a compressible control whose width is one (CSS
// Sizing 3, compressible replaced elements).
func (it *flexItem) asksNoWidth() bool {
	st := it.node.st
	if it.node.replaced {
		return hasPercent(st.Size.Width) || hasPercent(st.MaxSize.Width)
	}

	return compressibleControl(it.node) && hasPercent(st.Size.Width)
}

// movedWidth is what an item of a row counts for of the width it asks for: its basis within its
// limits, where it may not grow or shrink from there to what it asks for.
func (it *flexItem) movedWidth(asked float32) float32 {
	short := asked < it.flexBasis && it.shrink == 0 && (it.hasOwnBasis() || !it.asksNoWidth())
	long := asked > it.flexBasis && it.grow == 0
	if !short && !long {
		return asked
	}

	return it.hypotheticalInnerSize.w
}

// hasOwnBasis reports an item whose flex-basis, or width where that is auto, is a length.
func (it *flexItem) hasOwnBasis() bool {
	basis := it.node.st.Basis
	if basis.Kind == computed.Auto {
		basis = it.node.st.Size.Width
	}

	return some(resolve(basis, none))
}

// heldBasis is the outer main size that an item which may not shrink keeps whatever the room,
// its basis within its limits; 0 for one that may.
func (it *flexItem) heldBasis(d flexDir) float32 {
	if it.shrink != 0 {
		return 0
	}
	basis := mClamp(it.flexBasis, it.minSize.get(d.main()), it.maxSize.get(d.main()))

	return basis + d.mainSum(it.margin)
}

// replacedMain is the main size measured of a replaced item with proportions and no
// definite cross size, made to keep the cross size they give it within its min and max
// cross sizes, as Chrome sizes a picture: an img 20×50 with min-width: 40px is 100 tall
// down a column.
func (it *flexItem) replacedMain(d flexDir, measured float32) float32 {
	r := it.aspectRatio
	if !some(r) {
		r = it.node.naturalRatio()
	}
	if !it.node.replaced || !some(r) || r <= 0 || !some(measured) {
		return measured
	}
	pb := it.padding.add(it.border)
	pbMain, pbCross := d.mainSum(pb), d.crossSum(pb)
	main := fmax(measured-pbMain, 0)
	cross := main / r
	if !d.isRow() {
		cross = main * r
	}
	clamped := mClamp(cross, mSub(it.minSize.get(d.cross()), pbCross), mSub(it.maxSize.get(d.cross()), pbCross))
	if clamped == cross {
		return measured
	}
	if d.isRow() {
		return clamped*r + pbMain
	}
	return clamped/r + pbMain
}

// transferred is the main size an item with an aspect ratio takes from its definite
// cross size, false for one without either.
func (it *flexItem) transferred(d flexDir, known size, crossIsDefinite bool) (float32, bool) {
	cross := known.get(d.cross())
	if !crossIsDefinite || !some(it.aspectRatio) || !some(cross) {
		return 0, false
	}
	if d.isRow() {
		return cross * it.aspectRatio, true
	}
	return cross / it.aspectRatio, true
}

// fillRoom is the room a picture with proportions and no size of its own takes in a row:
// the container's width, its flex basis and its minimum both, as Chrome sizes it.
func fillRoom(c *flexConstants, it *flexItem) (space, bool) {
	w := c.nodeInnerSize.w
	if !c.dir.isRow() || !it.node.fills() || !some(w) {
		return space{}, false
	}
	return def(fmax(w-c.dir.mainSum(it.margin), 0)), true
}

func collectFlexLines(c *flexConstants, avail spaces, items []*flexItem) []*flexLine {
	d := c.dir
	breaks := c.knownMainSizeIsDefinite || c.maxMainIsDefinite
	if !c.isWrap || !breaks {
		return []*flexLine{{items: items}}
	}
	var mainAvail space
	switch maxMain := c.maxSize.get(d.main()); {
	case some(maxMain):
		a := or(avail.get(d.main()).value(), maxMain)
		if !c.hasDefiniteMainSize {
			a = fmin(a, maxMain)
		}
		mainAvail = def(mMax(a, c.minSize.get(d.main())))
	case !d.isRow() && !c.hasDefiniteMainSize && avail.get(d.main()).definite():
		mainAvail = maxContentSpace
	default:
		mainAvail = avail.get(d.main())
	}
	if c.isColumn && mainAvail.kind == minContent {
		// a column's items stand in one line until a height breaks it
		mainAvail = maxContentSpace
	}
	switch mainAvail.kind {
	case maxContent:
		if c.balance && c.lineCount > 1 {
			return shortestLines(items, outerMainSizes(c, items), mainGap(c), min(c.lineCount, len(items)))
		}
		return []*flexLine{{items: items}}
	case minContent:
		lines := make([]*flexLine, 0, len(items))
		for _, it := range items {
			lines = append(lines, &flexLine{items: []*flexItem{it}})
		}
		return lines
	case definite:
	}
	if c.balance {
		sizes := outerMainSizes(c, items)
		count := len(greedyLines(items, sizes, mainGap(c), mainAvail.v))
		return balancedLines(items, sizes, mainGap(c), mainAvail.v, max(count, min(c.lineCount, len(items))))
	}
	var lines []*flexLine
	gap := c.gap.get(d.main())
	rest := items
	for len(rest) > 0 {
		length := float32(0)
		index := len(rest)
		for i, it := range rest {
			g := gap
			if i == 0 {
				g = 0
			}
			length += it.hypotheticalOuterSize.get(d.main()) + g
			if length > mainAvail.v && i != 0 {
				index = i
				break
			}
		}
		lines = append(lines, &flexLine{items: rest[:index]})
		rest = rest[index:]
	}
	return lines
}

// mainGap is the gap between items along a line.
func mainGap(c *flexConstants) float32 { return c.gap.get(c.dir.main()) }

// outerMainSizes are the items' outer hypothetical main sizes, floored at 0, as
// balancing measures them.
func outerMainSizes(c *flexConstants, items []*flexItem) []float64 {
	sizes := make([]float64, len(items))
	for i, it := range items {
		sizes[i] = float64(fmax(it.hypotheticalOuterSize.get(c.dir.main()), 0))
	}
	return sizes
}

// greedyLines fills each line in turn with what fits in avail.
func greedyLines(items []*flexItem, sizes []float64, gap, avail float32) []*flexLine {
	var lines []*flexLine
	for start := 0; start < len(items); {
		end, length := start+1, sizes[start]
		for end < len(items) && length+float64(gap)+sizes[end] <= float64(avail) {
			length += float64(gap) + sizes[end]
			end++
		}
		lines = append(lines, &flexLine{items: items[start:end]})
		start = end
	}
	return lines
}

// balanceTie is how close two errors are to be the same.
const balanceTie = 1e-9

// balancedLines divides items into count lines, CSS Flexbox 2 §9.7: none longer than
// avail but an item alone, a zero-sized item at the end of the line before it where it
// fits there, and the squares of what each line leaves of avail the least they can sum
// to, ties going to the partition with the most items on its first line, then its second.
func balancedLines(items []*flexItem, sizes []float64, gap, avail float32, count int) []*flexLine {
	if lines := partition(sizes, gap, count, func(length float64, n, next int) (float64, bool) {
		if length > float64(avail) && n > 1 {
			return 0, false
		}
		if next < len(sizes) && sizes[next] == 0 && length+float64(gap) <= float64(avail) {
			return 0, false
		}
		e := float64(avail) - length
		return e * e, true
	}, func(a, b float64) float64 { return a + b }); lines != nil {
		return cut(items, lines)
	}
	return greedyLines(items, sizes, gap, avail)
}

// shortestLines divides items into count lines with the longest of them the shortest
// it can be, ties going to the most items on the first line, then the second: the lines
// of a balanced flex container with room for any.
func shortestLines(items []*flexItem, sizes []float64, gap float32, count int) []*flexLine {
	return cut(items, partition(sizes, gap, count, func(length float64, _, _ int) (float64, bool) {
		return length, true
	}, math.Max))
}

// partition is where each of count lines of sizes ends, the lines' costs combined the
// least they can be: a line's cost is that of its length, its number of items and the
// index of the item after it, false where it may not be. Nil when no partition may be.
func partition(sizes []float64, gap float32, count int, cost func(length float64, n, next int) (float64, bool),
	combine func(a, b float64) float64) []int {
	n := len(sizes)
	inf := math.Inf(1)
	// best[l][i] is the least cost of items i… in l lines, first[l][i] where its first line ends.
	best := make([][]float64, count+1)
	first := make([][]int, count+1)
	for l := range best {
		best[l], first[l] = make([]float64, n+1), make([]int, n+1)
		for i := range best[l] {
			best[l][i] = inf
		}
	}
	best[0][n] = 0
	for l := 1; l <= count; l++ {
		for i := n - l; i >= 0; i-- {
			length := -float64(gap)
			for j := i + 1; j <= n-l+1; j++ {
				length += float64(gap) + sizes[j-1]
				rest := best[l-1][j]
				if math.IsInf(rest, 1) {
					continue
				}
				c, ok := cost(length, j-i, j)
				if !ok {
					continue
				}
				if total := combine(c, rest); total <= best[l][i]+balanceTie*fmax64(1, math.Abs(total)) {
					best[l][i], first[l][i] = total, j
				}
			}
		}
	}
	if math.IsInf(best[count][0], 1) {
		return nil
	}
	ends := make([]int, 0, count)
	for l, i := count, 0; l > 0; l-- {
		i = first[l][i]
		ends = append(ends, i)
	}
	return ends
}

func fmax64(a, b float64) float64 { return math.Max(a, b) }

// cut makes the lines of items that end at ends.
func cut(items []*flexItem, ends []int) []*flexLine {
	lines := make([]*flexLine, 0, len(ends))
	start := 0
	for _, end := range ends {
		lines = append(lines, &flexLine{items: items[start:end]})
		start = end
	}
	return lines
}

func itemKnownDefiniteness(c *flexConstants, it *flexItem) bools {
	d := c.dir
	mainIsDefinite := c.hasDefiniteMainSize || it.basisIsDefinite
	crossAuto := d.autoCrossStart(it.marginIsAuto) || d.autoCrossEnd(it.marginIsAuto)
	stretched := !crossAuto && it.alignSelf == computed.AlignStretch && d.crossLength(it.sizeStyle).Kind == computed.Auto
	crossIsDefinite := stretched || some(it.size.get(d.cross())) || (!d.isRow() && c.crossAvailIsDefinite)
	return bools{true, true}.with(d.main(), mainIsDefinite).with(d.cross(), crossIsDefinite)
}

// minContentMainSize is a single-line container's min-content main size: what its items
// can shrink to, side by side, or the widest of them when they may wrap.
func minContentMainSize(lines []*flexLine, c *flexConstants) float32 {
	d := c.dir
	total, widest := float32(0), float32(0)
	for _, l := range lines {
		for _, it := range l.items {
			v := it.resolvedMinimumMainSize
			if it.shrink == 0 {
				v = fmax(v, it.flexBasis)
			}
			v = mMax(v, it.minSize.get(d.main())) + d.mainSum(it.margin)
			total += v
			widest = fmax(widest, v)
		}
		total += sumAxisGaps(c.gap.get(d.main()), len(l.items))
	}
	if c.isWrap {
		return widest
	}
	return total
}

// balancedMaxContent is the max-content main size of a balanced container with a line
// count: the longest of its items' lines when they are as short as that many can be.
func balancedMaxContent(lines []*flexLine, c *flexConstants) float32 {
	var items []*flexItem
	for _, l := range lines {
		items = append(items, l.items...)
	}
	if len(items) == 0 {
		return 0
	}
	longest := float32(0)
	for _, l := range shortestLines(items, outerMainSizes(c, items), mainGap(c), min(c.lineCount, len(items))) {
		length := sumAxisGaps(mainGap(c), len(l.items))
		for _, it := range l.items {
			length += fmax(it.hypotheticalOuterSize.get(c.dir.main()), 0)
		}
		longest = fmax(longest, length)
	}
	return longest
}

func sumAxisGaps(gap float32, items int) float32 {
	if items <= 1 {
		return 0
	}
	return gap * float32(items-1)
}

// flexContainerMainSize gives a container without a main size the one its lines and the room
// make; narrowest measures the smallest it may be, for a row wider than its room.
func (t *tree) flexContainerMainSize(avail spaces, lines []*flexLine, c *flexConstants, narrowest func() float32) {
	d := c.dir
	inset := d.mainSum(c.contentBoxInset)
	itemMainLength := func(it *flexItem) float32 {
		if c.isRow && it.basisIsWritten() {
			asked := t.askedWidth(it, avail.with(horizontal, maxContentSpace), c)

			return it.movedWidth(asked) + it.margin.horizontal()
		}
		pb := d.mainSum(it.padding.add(it.border))
		return fmax(mClamp(it.flexBasis, it.minSize.get(d.main()), it.maxSize.get(d.main())), pb) + d.mainSum(it.margin)
	}
	longestLine := func() float32 {
		longest := float32(0)
		for i, l := range lines {
			total := sumAxisGaps(c.gap.get(d.main()), len(l.items))
			for _, it := range l.items {
				total += itemMainLength(it)
			}
			if i == 0 || total > longest {
				longest = total
			}
		}
		return longest
	}
	outer := c.nodeOuterSize.get(d.main())
	if !some(outer) {
		switch a := avail.get(d.main()); {
		case a.kind == definite:
			s := longestLine() + inset
			if c.isRow && c.isWrap {
				s = fmax(s, t.widestBesideBasis(avail, lines, c)+inset)
			}
			switch {
			case c.balance && c.lineCount > 1:
				s = fmax(fmin(balancedMaxContent(lines, c), a.v), minContentMainSize(lines, c)) + inset
			case c.isRow && s > a.v+inset:
				s = fmax(a.v+inset, narrowest())
			case c.isRow && len(lines) > 1:
				s = a.v + inset
			case len(lines) > 1:
				s = fmax(s, a.v)
			}
			outer = s
		case a.kind == minContent && c.isRow:
			outer = t.narrowestRow(avail, lines, c) + inset
		case !c.isRow:
			outer = highestLine(lines, c) + inset
		default:
			outer = t.flexIntrinsicMainSize(avail, lines, c) + inset
		}
	}
	outer = fmax(mClamp(outer, c.minSize.get(d.main()), c.maxSize.get(d.main())), inset-c.scrollbarGutter.get(d.main()))
	inner := fmax(outer-inset, 0)
	c.containerSize.set(d.main(), outer)
	c.innerContainerSize.set(d.main(), inner)
	c.nodeInnerSize.set(d.main(), inner)
}

// highestLine is the height of a column of no height of its own, which its items make before they
// grow or shrink in it.
func highestLine(lines []*flexLine, c *flexConstants) float32 {
	highest := float32(0)
	for _, l := range lines {
		height := sumAxisGaps(c.gap.h, len(l.items))
		for _, it := range l.items {
			height += it.hypotheticalOuterSize.h
		}
		highest = fmax(highest, height)
	}

	return highest
}

// contentMain is the main size of what the item holds in the room avail, or the one its
// proportions give it.
func (t *tree) contentMain(it *flexItem, avail spaces, c *flexConstants) float32 {
	d := c.dir
	crossParent := c.nodeInnerSize.get(d.cross())
	crossAvail := avail.get(d.cross()).mapDefinite(func(v float32) float32 {
		return fmax(or(crossParent, v)-d.crossSum(it.margin), 0)
	}).mClamp(it.minSize.get(d.cross()), it.maxSize.get(d.cross()))
	childAvail := avail.with(d.cross(), crossAvail)
	ckd := it.size.with(d.main(), none)
	tMin := it.minSize.withAspectRatio(it.aspectRatio)
	tMax := it.maxSize.withAspectRatio(it.aspectRatio)
	ckd.set(d.cross(), mClamp(ckd.get(d.cross()), tMin.get(d.cross()), tMax.get(d.cross())))
	if it.alignSelf == computed.AlignStretch && !some(ckd.get(d.cross())) {
		ckd.set(d.cross(), crossAvail.value())
	}
	measured := t.measureChildSize(it.node, ckd, c.nodeInnerSize, childAvail, contentSize, d.main(), [2]bool{})
	if !some(ckd.get(d.cross())) {
		measured = it.replacedMain(d, measured)
	}
	transferred := none
	if some(it.aspectRatio) && some(ckd.get(d.cross())) {
		if c.isRow {
			transferred = ckd.get(d.cross()) * it.aspectRatio
		} else {
			transferred = ckd.get(d.cross()) / it.aspectRatio
		}
	}

	return mMax(measured, transferred)
}

// fractionOf is the flex fraction that brings the item from its basis to one further by diff.
func (it *flexItem) fractionOf(diff float32) float32 {
	switch {
	case diff > 0:
		return diff / fmax(1, it.grow)
	case diff < 0:
		return diff / (fmax(1, it.shrink) * it.innerFlexBasis)
	}

	return 0
}

// flexIntrinsicMainSize is the width of a row that holds its items at their widest.
func (t *tree) flexIntrinsicMainSize(avail spaces, lines []*flexLine, c *flexConstants) float32 {
	d := c.dir
	mainSize := float32(0)
	for _, l := range lines {
		for _, it := range l.items {
			styleMin := it.minSize.get(d.main())
			marginSum := d.mainSum(it.margin)
			stylePreferred := it.size.get(d.main())
			styleMax := it.maxSize.get(d.main())
			clampingBasis := mMax(it.flexBasis, stylePreferred)
			basisMin, basisMax := none, none
			if it.shrink == 0 {
				basisMin = mMin(clampingBasis, styleMax)
			}
			if it.grow == 0 {
				basisMax = clampingBasis
			}
			minMain := or(or(mMax(styleMin, basisMin), basisMin), it.resolvedMinimumMainSize)
			minMain = fmax(minMain, it.resolvedMinimumMainSize)
			maxMain := or(or(mMin(styleMax, basisMax), basisMax), float32(math.Inf(1)))
			var contribution float32
			switch {
			case some(stylePreferred) && (maxMain <= minMain || maxMain <= stylePreferred):
				contribution = fmax(fmin(stylePreferred, maxMain), minMain) + marginSum
			case maxMain <= minMain:
				contribution = minMain + marginSum
			case it.isScrollContainer():
				contribution = it.flexBasis + marginSum
			case some(stylePreferred):
				pb := d.mainSum(it.padding) + d.mainSum(it.border)
				contribution = mClamp(fmax(stylePreferred, pb), styleMin, styleMax) + marginSum
			default:
				contribution = mClamp(t.contentMain(it, avail, c), styleMin, styleMax) + marginSum
			}
			contribution = fmax(contribution, it.heldBasis(d))
			it.contentFlexFraction = it.fractionOf(contribution - marginSum - it.flexBasis)
		}
		largest := float32(0)
		sum := float32(0)
		for _, it := range l.items {
			var contribution float32
			switch {
			case it.contentFlexFraction > 0:
				contribution = fmax(1, it.grow) * it.contentFlexFraction
			case it.contentFlexFraction < 0:
				scaled := fmax(1, it.shrink) * it.innerFlexBasis
				if scaled != 0 {
					contribution = scaled * it.contentFlexFraction
				}
			}
			s := it.flexBasis + contribution + d.mainSum(it.margin)
			if c.isWrap {
				largest = fmax(largest, s)
			}
			sum += s
		}
		mainSize = fmax(mainSize, fmax(largest, sum+sumAxisGaps(c.gap.get(d.main()), len(l.items))))
	}
	return mainSize
}

//nolint:cyclop,funlen,gocognit,gocyclo,nestif // Taffy's resolve_flexible_lengths, kept in its shape
func resolveFlexibleLengths(l *flexLine, c *flexConstants) {
	d := c.dir
	m := d.main()
	totalGap := sumAxisGaps(c.gap.get(m), len(l.items))
	hypOuter := float32(0)
	for _, it := range l.items {
		hypOuter += it.hypotheticalOuterSize.get(m)
	}
	usedFlexFactor := totalGap + hypOuter
	inner := c.nodeInnerSize.get(m)
	growing := usedFlexFactor < or(inner, 0)
	shrinking := usedFlexFactor > or(inner, 0)
	exact := !growing && !shrinking
	for _, it := range l.items {
		target := it.hypotheticalInnerSize.get(m)
		it.targetSize.set(m, target)
		if exact || (it.grow == 0 && it.shrink == 0) ||
			(growing && it.flexBasis > it.hypotheticalInnerSize.get(m)) ||
			(shrinking && it.flexBasis < it.hypotheticalInnerSize.get(m)) {
			it.frozen = true
			it.outerTargetSize.set(m, target+d.mainSum(it.margin))
		}
	}
	if exact {
		return
	}
	used := totalGap
	for _, it := range l.items {
		if it.frozen {
			used += it.outerTargetSize.get(m)
		} else {
			used += it.flexBasis + d.mainSum(it.margin)
		}
	}
	initialFree := or(mSub(inner, used), 0)
	for {
		allFrozen := true
		itemsSpace, sumGrow, sumShrink := float32(0), float32(0), float32(0)
		for _, it := range l.items {
			if it.frozen {
				itemsSpace += it.outerTargetSize.get(m)
			} else {
				allFrozen = false
				itemsSpace += it.flexBasis + d.mainSum(it.margin)
				sumGrow += it.grow
				sumShrink += it.shrink
			}
		}
		if allFrozen {
			break
		}
		usedSpace := totalGap + itemsSpace
		var free float32
		switch {
		case growing && sumGrow < 1:
			free = mMin(initialFree*sumGrow-totalGap, mSub(inner, usedSpace))
		case shrinking && sumShrink < 1:
			free = mMax(initialFree*sumShrink-totalGap, mSub(inner, usedSpace))
		default:
			free = or(mSub(inner, usedSpace), usedFlexFactor-usedSpace)
		}
		if isNormal(free) {
			if growing && sumGrow > 0 {
				for _, it := range l.items {
					if !it.frozen {
						it.targetSize.set(m, it.flexBasis+free*(it.grow/sumGrow))
					}
				}
			} else if shrinking && sumShrink > 0 {
				sumScaled := float32(0)
				for _, it := range l.items {
					if !it.frozen {
						sumScaled += it.innerFlexBasis * it.shrink
					}
				}
				if sumScaled > 0 {
					for _, it := range l.items {
						if !it.frozen {
							scaled := it.innerFlexBasis * it.shrink
							it.targetSize.set(m, it.flexBasis+free*(scaled/sumScaled))
						}
					}
				}
			}
		}
		totalViolation := float32(0)
		for _, it := range l.items {
			if it.frozen {
				continue
			}
			clamped := fmax(mClamp(it.targetSize.get(m), it.resolvedMinimumMainSize, it.maxSize.get(m)), 0)
			it.violation = clamped - it.targetSize.get(m)
			it.targetSize.set(m, clamped)
			it.outerTargetSize.set(m, clamped+d.mainSum(it.margin))
			totalViolation += it.violation
		}
		for _, it := range l.items {
			if it.frozen {
				continue
			}
			switch {
			case totalViolation > 0:
				it.frozen = it.violation > 0
			case totalViolation < 0:
				it.frozen = it.violation < 0
			default:
				it.frozen = true
			}
		}
	}
}

func (t *tree) hypotheticalCrossSize(l *flexLine, c *flexConstants, nodeSize size, avail spaces) {
	d := c.dir
	crossKnown := !c.isWrap && some(nodeSize.get(d.cross()))
	for _, it := range l.items {
		pb := d.crossSum(it.padding.add(it.border))
		if crossKnown && it.isStretched(d) && !it.baselineAligned(d) {
			continue
		}
		availMain := def(fmax(c.containerSize.get(d.main())-d.mainSum(it.margin), 0))
		tMinCross := it.minSize.withAspectRatio(it.aspectRatio).get(d.cross())
		tMaxCross := it.maxSize.withAspectRatio(it.aspectRatio).get(d.cross())
		childCross := mMax(mClamp(it.size.get(d.cross()), tMinCross, tMaxCross), pb)
		if some(it.aspectRatio) && d.crossLength(it.sizeStyle).Kind == computed.Auto {
			// Its cross size follows its flexed main size through the ratio, as
			// Chrome's does, not the main size it had before flexing.
			adj := it.boxSizingAdjustment()
			flexed := noSize.with(d.main(), it.targetSize.get(d.main())-adj.get(d.main())).withAspectRatio(it.aspectRatio)
			childCross = mMax(mClamp(flexed.get(d.cross())+adj.get(d.cross()), tMinCross, tMaxCross), pb)
		}
		availCross := avail.get(d.cross()).mapDefinite(func(v float32) float32 {
			return fmax(c.lineRoom(v)-d.crossSum(it.margin), 0)
		}).mClamp(tMinCross, tMaxCross).mMax(pb)
		stretch := fmax(mSub(c.lineRoom(c.nodeInnerSize.get(d.cross())), d.crossSum(it.margin)), 0)
		if !some(c.nodeInnerSize.get(d.cross())) {
			stretch = none
		}
		if k, s := resolveSizingKeyword(d.crossLength(it.sizeStyle),
			stretch, c.nodeInnerSize.get(d.cross())); k == keywordMeasure {
			availCross = s
		}
		innerCross := childCross
		if !some(innerCross) {
			var known size
			var av spaces
			if c.isRow {
				known = size{it.targetSize.w, childCross}
				av = spaces{availMain, availCross}
			} else {
				known = size{childCross, it.targetSize.h}
				av = spaces{availCross, availMain}
			}
			out := t.computeChild(it.node, input{
				run:             computeSize,
				sizing:          contentSize,
				axis:            requested(d.cross()),
				known:           known,
				knownIsDefinite: itemKnownDefiniteness(c, it),
				parent:          c.nodeInnerSize,
				avail:           av,
			})
			innerCross = fmax(mClamp(out.size.get(d.cross()), tMinCross, tMaxCross), pb)
		}
		it.hypotheticalInnerSize.set(d.cross(), innerCross)
		it.hypotheticalOuterSize.set(d.cross(), innerCross+d.crossSum(it.margin))
	}
}

// childrenBaselines measures the baseline of each baseline-aligned item from its cross-start
// margin edge, its first or its last, where its line holds others sharing it. A column's
// items have none across it, and share one synthesized from their line-left border edges.
func (t *tree) childrenBaselines(nodeSize size, avail spaces, lines []*flexLine, c *flexConstants) {
	for _, l := range lines {
		var counts [2]int
		for _, it := range l.items {
			if it.baselineAligned(c.dir) {
				counts[b2i(it.atCrossEnd(c))]++
			}
		}
		for _, it := range l.items {
			if !it.baselineAligned(c.dir) {
				continue
			}
			if !c.isRow {
				it.baseline = it.margin.l
				continue
			}
			if counts[b2i(it.atCrossEnd(c))] <= 1 {
				continue
			}
			av := spaces{def(c.containerSize.w), spaceOr(nodeSize.h, avail.h)}.mSub(it.margin.sum()).mMax(size{})
			out := t.computeChild(it.node, input{
				run:             performLayout,
				sizing:          contentSize,
				axis:            axisBoth,
				known:           size{it.targetSize.w, it.hypotheticalInnerSize.h},
				knownIsDefinite: itemKnownDefiniteness(c, it),
				parent:          c.nodeInnerSize,
				avail:           av,
			})
			h := out.size.h
			own := childFirstBaseline(out.firstBaseline, h, it.overflow.Height)
			if it.alignSelf == computed.AlignLastBaseline {
				own = childLastAlignedBaseline(out, h, it.overflow.Height)
			}
			it.baseline, it.synthetic = or(own, t.synthesizedBaseline(h, it.node.parent))+it.margin.t, 0
			if !some(own) {
				it.synthetic = h
			}
		}
	}
}

// lineBaselines are the shared baselines of a line's two baseline-sharing groups: the
// farthest baseline from the cross start of those packed there, and the farthest from
// the cross end of those packed at the end.
func lineBaselines(l *flexLine, c *flexConstants) (float32, float32) {
	var start, end float32
	for _, it := range l.items {
		if !it.baselineAligned(c.dir) {
			continue
		}
		if it.atCrossEnd(c) {
			end = fmax(end, it.outerTargetSize.get(c.dir.cross())-it.baseline)
		} else {
			start = fmax(start, it.baseline)
		}
	}
	return start, end
}

func calculateCrossSize(lines []*flexLine, nodeSize size, c *flexConstants) {
	d := c.dir
	if !c.isWrap && some(nodeSize.get(d.cross())) {
		pb := d.crossSum(c.contentBoxInset)
		minCross, maxCross := c.minSize.get(d.cross()), c.maxSize.get(d.cross())
		lines[0].crossSize = or(mMax(mSub(mClamp(nodeSize.get(d.cross()), minCross, maxCross), pb), 0), 0)
		return
	}
	for _, l := range lines {
		maxAbove, maxBelow := float32(0), float32(0)
		for _, it := range l.items {
			switch {
			case !it.baselineAligned(d):
			case it.atCrossEnd(c):
				maxBelow = fmax(maxBelow, it.hypotheticalOuterSize.get(d.cross())-it.baseline)
			default:
				maxAbove = fmax(maxAbove, it.baseline)
			}
		}
		l.crossSize = 0
		for _, it := range l.items {
			v := it.hypotheticalOuterSize.get(d.cross())
			switch {
			case !it.baselineAligned(d):
			case it.atCrossEnd(c):
				v = maxBelow + it.baseline
			default:
				v = maxAbove - it.baseline + v
			}
			l.crossSize = fmax(l.crossSize, v)
		}
	}
	if !c.isWrap {
		pb := d.crossSum(c.contentBoxInset)
		lines[0].crossSize = mClamp(lines[0].crossSize,
			mSub(c.minSize.get(d.cross()), pb), mSub(c.maxSize.get(d.cross()), pb))
	}
}

// alignContentStretch shares the container's free cross space out among
// its lines in Chrome's layout units, 1/64 of a pixel, each the step
// nearest an equal share (the one below where that would leave the last
// less than nothing), the last line taking what the others leave of the
// length as written (40.1, not the float32 40.099998): the lines end
// where a script reads the container end, where eight float32 shares of
// 0.0125 drifted a hair short of it, and a third of 800 is 266.671875,
// nearer floats 33.3333% wide than the step below, whose text moved
// enough to draw otherwise.
// A container with no line, its children all out of flow, has none to
// share among.
func alignContentStretch(lines []*flexLine, nodeSize size, c *flexConstants) {
	if len(lines) == 0 || c.alignContent.keyword != computed.AlignStretch || c.alignContent.safe || c.alignContent.unsafe {
		return
	}
	d := c.dir
	pb := d.crossSum(c.contentBoxInset)
	minCross, maxCross := c.minSize.get(d.cross()), c.maxSize.get(d.cross())
	containerMinInner := or(mMax(mSub(mClamp(or(nodeSize.get(d.cross()), minCross), minCross, maxCross), pb), 0), 0)
	total := sumAxisGaps(c.gap.get(d.cross()), len(lines))
	for _, l := range lines {
		total += l.crossSize
	}
	if total >= containerMinInner {
		return
	}

	free := asWritten(containerMinInner) - float64(total)
	last := len(lines) - 1
	share := math.Round(free/float64(len(lines))*layoutUnits) / layoutUnits
	if share*float64(last) > free {
		share = math.Floor(free/float64(len(lines))*layoutUnits) / layoutUnits
	}
	for _, l := range lines[:last] {
		l.crossSize += float32(share)
	}

	lines[last].crossSize = float32(float64(lines[last].crossSize) + free - share*float64(last))
}

// layoutUnits is how many of Chrome's layout units make a pixel.
const layoutUnits = 64

// asWritten is the length v stands for: the shortest decimal its float32
// reads as, 40.1 for 40.099998.
func asWritten(v float32) float64 {
	written := strconv.FormatFloat(float64(v), 'g', -1, 32)
	read, _ := strconv.ParseFloat(written, 64)

	return read
}

func determineUsedCrossSize(lines []*flexLine, c *flexConstants) {
	d := c.dir
	for _, l := range lines {
		for _, it := range l.items {
			if it.isStretched(d) {
				maxIgnoringRatio := resolveMax(it.node.st.MaxSize, c.nodeInnerSize).mAdd(it.boxSizingAdjustment())
				stretched := fmax(l.crossSize-d.crossSum(it.margin), 0)
				cross := sizedLength(d.crossLength(it.sizeStyle), stretched,
					it.boxSizingAdjustment().get(d.cross()), c.nodeInnerSize.get(d.cross()))
				it.targetSize.set(d.cross(),
					mClamp(cross, it.minSize.get(d.cross()), maxIgnoringRatio.get(d.cross())))
			} else {
				it.targetSize.set(d.cross(), it.sizedCross(d, it.hypotheticalInnerSize.get(d.cross()), c))
			}
			it.outerTargetSize.set(d.cross(), it.targetSize.get(d.cross())+d.crossSum(it.margin))
		}
	}
}

//nolint:gocognit,nestif // Taffy's distribute_remaining_free_space, kept in its shape
func distributeRemainingFreeSpace(lines []*flexLine, c *flexConstants) {
	d := c.dir
	m := d.main()
	for _, l := range lines {
		used := sumAxisGaps(c.gap.get(m), len(l.items))
		for _, it := range l.items {
			used += it.outerTargetSize.get(m)
		}
		free := c.innerContainerSize.get(m) - used
		autos := 0
		for _, it := range l.items {
			if d.autoMainStart(it.marginIsAuto) {
				autos++
			}
			if d.autoMainEnd(it.marginIsAuto) {
				autos++
			}
		}
		if free > 0 && autos > 0 {
			margin := free / float32(autos)
			for _, it := range l.items {
				if d.autoMainStart(it.marginIsAuto) {
					if c.isRow {
						it.margin.l = margin
					} else {
						it.margin.t = margin
					}
				}
				if d.autoMainEnd(it.marginIsAuto) {
					if c.isRow {
						it.margin.r = margin
					} else {
						it.margin.b = margin
					}
				}
			}
			free = 0
		}
		count := len(l.items)
		reverse := d.isReverse()
		mode := applyAlignmentFallback(free, count, c.justifyContent)
		for i := range l.items {
			it := l.items[i]
			idx := i
			if reverse {
				it = l.items[count-1-i]
			}
			if idx == 0 && mode == computed.AlignCenter {
				it.offsetMain = halfOf(free, c.unit)
				continue
			}
			it.offsetMain = computeAlignmentOffset(free, count, c.gap.get(m), mode, reverse, idx == 0)
		}
	}
}

func resolveCrossAutoMargins(lines []*flexLine, c *flexConstants) {
	d := c.dir
	for _, l := range lines {
		maxAbove, maxBelow := lineBaselines(l, c)
		for _, it := range l.items {
			free := l.crossSize - it.outerTargetSize.get(d.cross())
			start, end := d.autoCrossStart(it.marginIsAuto), d.autoCrossEnd(it.marginIsAuto)
			switch {
			case start && end:
				if c.isRow {
					it.margin.t, it.margin.b = halfOf(free, c.unit), halfOf(free, c.unit)
				} else {
					it.margin.l, it.margin.r = halfOf(free, c.unit), halfOf(free, c.unit)
				}
			case start:
				if c.isRow {
					it.margin.t = free
				} else {
					it.margin.l = free
				}
			case end:
				if c.isRow {
					it.margin.b = free
				} else {
					it.margin.r = free
				}
			default:
				it.offsetCross = alignFlexItemCross(it, free, maxAbove, maxBelow, c)
			}
		}
	}
}

func alignFlexItemCross(it *flexItem, free, maxAbove, maxBelow float32, c *flexConstants) float32 {
	self := it.alignSelf
	if it.safe && free < 0 {
		self = computed.AlignStart
	}
	switch self {
	case computed.AlignStart:
		return 0
	case computed.AlignFlexStart, computed.AlignStretch:
		if c.isWrapReverse {
			return free
		}
		return 0
	case computed.AlignEnd:
		return free
	case computed.AlignFlexEnd:
		if c.isWrapReverse {
			return 0
		}
		return free
	case computed.AlignCenter, computed.AlignAnchorCenter:
		return halfOf(free, c.unit)
	case computed.AlignBaseline, computed.AlignLastBaseline:
		if it.atCrossEnd(c) {
			lineCross := free + it.outerTargetSize.get(c.dir.cross())
			return lineCross - maxBelow - it.baseline
		}
		return maxAbove - it.baseline
	case computed.AlignNormal, computed.AlignAuto, computed.AlignSpaceBetween, computed.AlignSpaceAround,
		computed.AlignSpaceEvenly:
	}
	return 0
}

func flexContainerCrossSize(lines []*flexLine, nodeSize size, c *flexConstants) float32 {
	d := c.dir
	totalGap := sumAxisGaps(c.gap.get(d.cross()), len(lines))
	total := float32(0)
	for _, l := range lines {
		total += l.crossSize
	}
	pb := d.crossSum(c.contentBoxInset)
	outer := fmax(mClamp(or(nodeSize.get(d.cross()), total+totalGap+pb),
		c.minSize.get(d.cross()), c.maxSize.get(d.cross())), pb-c.scrollbarGutter.get(d.cross()))
	c.containerSize.set(d.cross(), outer)
	c.innerContainerSize.set(d.cross(), fmax(outer-pb, 0))
	return total
}

func alignLines(lines []*flexLine, c *flexConstants, totalCross float32) {
	n := len(lines)
	gap := c.gap.get(c.dir.cross())
	free := c.innerContainerSize.get(c.dir.cross()) - totalCross - sumAxisGaps(gap, n)
	mode := applyAlignmentFallback(free, n, c.alignContent)
	for i := range lines {
		l := lines[i]
		if c.isWrapReverse {
			l = lines[n-1-i]
		}
		l.offsetCross = computeAlignmentOffset(free, n, gap, mode, c.isWrapReverse, i == 0)
	}
}

// flexItemLayout lays it out and places it, totalMain along its line and totalCross
// across the lines before it: both sums run in float64, rounded once into each place,
// so a line's last item ends on the float32 its container ends on, as Chrome's layout
// units keep them.
func (t *tree) flexItemLayout(it *flexItem, totalMain *float64, totalCross float64,
	lineCross float32, overflow *rect, container overflowContainer, c *flexConstants) {
	d := c.dir
	out := t.computeChild(it.node, input{
		run:             performLayout,
		sizing:          contentSize,
		axis:            axisBoth,
		known:           it.targetSize,
		knownIsDefinite: itemKnownDefiniteness(c, it),
		parent:          c.nodeInnerSize,
		avail: spaces{def(fmax(c.containerSize.w-it.margin.horizontal(), 0)),
			def(fmax(c.containerSize.h-it.margin.vertical(), 0))},
	})
	s := out.size
	mainStart := *totalMain + float64(it.offsetMain) + float64(d.mainStart(it.margin))
	crossStart := totalCross + float64(it.offsetCross) + float64(lineCross) + float64(d.crossStart(it.margin))
	offsetMain := float32(mainStart + float64(it.relativeInset.get(d.main())))
	offsetCross := float32(crossStart + float64(it.relativeInset.get(d.cross())))
	own := childFirstBaseline(out.firstBaseline, s.h, it.overflow.Height)
	inner := or(own, s.h)
	it.synthetic = 0
	if !some(own) {
		it.synthetic = s.h
	}
	last := or(childLastAlignedBaseline(out, s.h, it.overflow.Height), s.h)
	if d.isRow() {
		it.baseline = offsetCross - it.relativeInset.get(d.cross()) + inner
		it.lastBaseline = offsetCross - it.relativeInset.get(d.cross()) + last
	} else {
		it.baseline = float32(mainStart) + inner
		it.lastBaseline = float32(mainStart) + last
	}
	loc := point{offsetCross, offsetMain}
	if d.isRow() {
		loc = point{offsetMain, offsetCross}
	}
	gutter := scrollbarGutter(it.node.st)
	it.node.unrounded = placed{
		order:     it.order,
		size:      s,
		overflow:  out.overflow,
		scrollbar: size{gutter.x, gutter.y},
		location:  loc,
		padding:   it.padding,
		border:    it.border,
		margin:    it.margin,
	}
	it.oof = nil
	if len(out.oof) > 0 {
		it.oof = translateCandidates(out.oof, loc)
	}
	*totalMain += float64(it.offsetMain) + float64(d.mainSum(it.margin)) + float64(s.get(d.main()))
	contributionLoc := point{loc.x - c.paddingBoxInset.l, loc.y - c.paddingBoxInset.t}
	contribution := overflowContribution(contributionLoc, s,
		out.overflow.rect, it.border, it.overflow, it.node, container, it.margin)
	bounds := inFlowBounds(it.node, contributionLoc, s, container, it.margin)
	*overflow = overflow.union(contribution.union(bounds))
}

func (t *tree) flexFinalPass(lines []*flexLine, c *flexConstants) rect {
	d := c.dir
	container := overflowContainer{
		scroll:   c.isScrollContainer,
		padded:   c.paddedOverflow,
		size:     c.containerSize.sub(c.border.sum()).sub(size{c.scrollbarGutter.x, c.scrollbarGutter.y}),
		reversed: c.scrollOriginReversed(),
		padding:  c.padding,
	}
	totalCross := float64(d.crossStart(c.contentBoxInset))
	var overflow rect
	layoutLine := func(l *flexLine) {
		totalMain := float64(d.mainStart(c.contentBoxInset))
		if d.isReverse() {
			for i := len(l.items) - 1; i >= 0; i-- {
				t.flexItemLayout(l.items[i], &totalMain, totalCross, l.offsetCross, &overflow, container, c)
			}
		} else {
			for _, it := range l.items {
				t.flexItemLayout(it, &totalMain, totalCross, l.offsetCross, &overflow, container, c)
			}
		}
		totalCross += float64(l.offsetCross) + float64(l.crossSize)
	}
	if c.isWrapReverse {
		for i := len(lines) - 1; i >= 0; i-- {
			layoutLine(lines[i])
		}
	} else {
		for _, l := range lines {
			layoutLine(l)
		}
	}
	if c.isScrollContainer {
		overflow = overflow.union(rect{
			r: c.contentBoxInset.r - c.border.r - c.gutter.r,
			b: c.contentBoxInset.b - c.border.b - c.gutter.b,
		})
	}
	return overflow
}

//nolint:funlen // Taffy's perform_absolute_layout_on_absolute_children, kept in its shape
func (t *tree) flexOOFCandidates(n *node, c *flexConstants, lines []*flexLine) []oofCandidate {
	var candidates []oofCandidate
	byOrder := map[uint32]*flexItem{}
	for _, l := range lines {
		for _, it := range l.items {
			byOrder[it.order] = it
		}
	}
	d := c.dir
	mainReversed := d.isReverse()
	crossReversed := c.isWrapReverse
	mainArea := span{d.mainStart(c.contentBoxInset), c.containerSize.get(d.main()) - d.mainEnd(c.contentBoxInset)}
	crossArea := span{d.crossStart(c.contentBoxInset), c.containerSize.get(d.cross()) - d.crossEnd(c.contentBoxInset)}
	for i, k := range n.kids {
		st := k.st
		if st.Display == computed.DisplayNone {
			continue
		}
		if !outOfFlow(st.Position) {
			if it := byOrder[uint32(i)]; it != nil {
				candidates = append(candidates, it.oof...)
			}
			continue
		}
		self := st.AlignSelf
		if self == computed.AlignAuto {
			self = c.alignItems
		}
		self = sided(self, k, n, c.dir.cross())
		selfAlign := align(normalToStretch(self))
		var mainEdge staticEdge
		switch k := c.justifyContent.keyword; {
		case k == computed.AlignStart:
			mainEdge = edgeStart
		case k == computed.AlignEnd:
			mainEdge = edgeEnd
		case k == computed.AlignSpaceEvenly || k == computed.AlignSpaceAround || k == computed.AlignCenter:
			mainEdge = edgeCenter
		case (k == computed.AlignFlexEnd) != mainReversed:
			mainEdge = edgeEnd
		default:
			mainEdge = edgeStart
		}
		crossEdge := func(k computed.Align) staticEdge {
			switch k {
			case computed.AlignStart, computed.AlignBaseline:
				return edgeStart
			case computed.AlignEnd, computed.AlignLastBaseline:
				return edgeEnd
			case computed.AlignCenter, computed.AlignAnchorCenter:
				return edgeCenter
			case computed.AlignFlexEnd:
				if crossReversed {
					return edgeStart
				}
				return edgeEnd
			case computed.AlignNormal, computed.AlignAuto, computed.AlignStretch, computed.AlignFlexStart,
				computed.AlignSpaceBetween,
				computed.AlignSpaceAround, computed.AlignSpaceEvenly: // at the flex start
			}
			if crossReversed {
				return edgeEnd
			}
			return edgeStart
		}
		cross := staticPosition{area: crossArea, align: staticAlign{
			keyword:  crossEdge(selfAlign.keyword),
			safe:     selfAlign.safe,
			unsafe:   selfAlign.unsafe,
			fallback: crossEdge(resolveSelfAlignmentSafety(selfAlign, true)),
		}}
		main := staticPosition{area: mainArea, align: alignFromEdge(mainEdge)}
		cand := oofCandidate{node: k, order: uint32(i), position: st.Position, x: main, y: cross}
		if !c.isRow {
			cand.x, cand.y = cross, main
		}
		candidates = append(candidates, cand)
	}
	return candidates
}
