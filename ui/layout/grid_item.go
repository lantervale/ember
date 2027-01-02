package layout

import "github.com/lantervale/ember/internal/computed"

// gridItem is an in-flow grid item, Taffy's GridItem.
type gridItem struct {
	node                   *node
	st                     *computed.Computed
	sourceOrder            int
	row, column            lineSpan
	alignSelf              computed.Align
	justifySelf            computed.Align
	baseline, lastBaseline float32
	// shim is the more margin baseline alignment gives the item in each axis: before it
	// in a first-baseline group, after it in a last.
	shim                      [2]float32
	rowIndexes, columnIndexes lineSpan

	// turnedBaseline is set on an orthogonal item whose blocks flow against its column:
	// aligned with others, its justify-self's first baseline is its column's last, and its
	// last the first.
	turnedBaseline bool

	crossesFlexibleRow, crossesFlexibleColumn   bool
	crossesIntrinsicRow, crossesIntrinsicColumn bool

	areaCache       *size
	knownCache      *[2]size
	minContentCache size
	minimumCache    size
	maxContentCache size

	yPosition, height float32
	oof               []oofCandidate

	// subgrid is the axes the item takes its grid's tracks in. Sizing a grid's tracks, extra is
	// the more margin an item of a subgrid takes on each side, and loose an axis where its
	// lines are only its subgrid's: local on the tracks of owner, once laid out.
	subgrid [2]bool
	extra   [2]span
	loose   [2]bool
	owner   *node
	local   lineSpan
	// localAxis is the axis of owner's own tracks local is on, and frame the writing mode the
	// item is sized in when it isn't that of its parent's content: a subgrid's item hoisted
	// to a grid of another.
	localAxis axis
	frame     *computed.WritingMode
	hoisted   bool
	// fixed is the extent of local where owner's tracks there are of fixed sizes.
	fixed float32
}

func newGridItem(n *node, alignItems, justifyItems computed.Align, order int) *gridItem {
	st := n.st
	self, justify := st.AlignSelf, st.JustifySelf
	if self == computed.AlignAuto {
		self = alignItems
	}
	if justify == computed.AlignAuto {
		justify = justifyItems
	}
	self, justify = sided(self, n, n.parent, vertical), sided(justify, n, n.parent, horizontal)
	if n.keepsItsSize() {
		// A replaced box keeps its own size where it isn't told to stretch, CSS Box
		// Alignment §6.1.
		self, justify = normalAsStart(self), normalAsStart(justify)
	}
	turned := false
	if n.across && justify.Baseline() {
		_, turned = frameOfGrid(n).from(frameOfGrid(n.parent), horizontal)
	}

	return &gridItem{
		node: n, st: st, sourceOrder: order, alignSelf: self, justifySelf: justify, turnedBaseline: turned,
		baseline: none, lastBaseline: none, minContentCache: noSize, minimumCache: noSize, maxContentCache: noSize,
	}
}

// justifyAligned is the item's justify-self, the other baseline when it shares one
// turned against its column.
func (it *gridItem) justifyAligned() computed.Align {
	if it.turnedBaseline && it.baselineAlignedIn(horizontal) {
		return oppositeBaseline(it.justifySelf)
	}
	return it.justifySelf
}

// oppositeBaseline is the last baseline for the first, and the first for the last.
func oppositeBaseline(a computed.Align) computed.Align {
	if a == computed.AlignLastBaseline {
		return computed.AlignBaseline
	}
	return computed.AlignLastBaseline
}

// baselineFallback is a, or where a is a baseline the alignment it falls back to: start
// for the first, end for the last.
func baselineFallback(a computed.Align) computed.Align {
	if a == computed.AlignLastBaseline {
		return computed.AlignEnd
	}
	if a == computed.AlignBaseline {
		return computed.AlignStart
	}
	return a
}

func normalAsStart(a computed.Align) computed.Align {
	if a == computed.AlignNormal {
		return computed.AlignStart
	}
	return a
}

func (it *gridItem) hasAutoBlockMargin() bool {
	return it.st.Margin.Top.Kind == computed.Auto || it.st.Margin.Bottom.Kind == computed.Auto
}

func (it *gridItem) baselineAligned() bool { return it.baselineAlignedIn(vertical) }

// baselineAlignedIn reports whether the item shares a baseline with others in axis a: with
// its row by align-self, or its column by justify-self.
func (it *gridItem) baselineAlignedIn(a axis) bool {
	if a == horizontal {
		m := it.st.Margin
		cyclic := hasPercent(it.st.Size.Width) && (it.crossesIntrinsicColumn || it.crossesFlexibleColumn)
		return it.justifySelf.Baseline() && m.Left.Kind != computed.Auto && m.Right.Kind != computed.Auto && !cyclic
	}
	cyclic := hasPercent(it.st.Size.Height) && (it.crossesIntrinsicRow || it.crossesFlexibleRow)
	return it.alignSelf.Baseline() && !it.hasAutoBlockMargin() && !cyclic && !it.subgrid[vertical]
}

// sharesItsGrids reports whether the item, of a subgrid of rows, aligned on its baseline with
// the grid round it, hoisted there: it keeps the shim it took there.
func (it *gridItem) sharesItsGrids() bool {
	k := it.node
	return !it.hoisted && k != nil && k.sharing && it.baselineAligned() && k.parent.handed()[vertical] != nil
}

// lastIn reports whether the item aligns on its last baseline in a.
func (it *gridItem) lastIn(a axis) bool {
	if a == horizontal {
		return it.justifySelf == computed.AlignLastBaseline != it.turnedBaseline
	}
	return it.alignSelf == computed.AlignLastBaseline
}

// shimSpan is the item's shim in a before and after it.
func (it *gridItem) shimSpan(a axis) span {
	if it.lastIn(a) {
		return span{0, it.shim[a]}
	}
	return span{it.shim[a], 0}
}

func (it *gridItem) placement(a axis) lineSpan {
	if a == horizontal {
		return it.column
	}
	return it.row
}

func (it *gridItem) setPlacement(a axis, l lineSpan) {
	if a == horizontal {
		it.column = l
	} else {
		it.row = l
	}
}

func (it *gridItem) indexes(a axis) lineSpan {
	if a == horizontal {
		return it.columnIndexes
	}
	return it.rowIndexes
}

// trackRange is the indexes of the tracks the item spans, gutters between them included.
func (it *gridItem) trackRange(a axis) (int, int) {
	ix := it.indexes(a)
	return ix.start + 1, ix.end
}

func (it *gridItem) spansTrack(a axis, tracks []gridTrack, pred func(*gridTrack) bool) bool {
	from, to := it.trackRange(a)
	for i := from; i < to; i++ {
		if pred(&tracks[i]) {
			return true
		}
	}
	return false
}

func (it *gridItem) span(a axis) int { return it.placement(a).span() }

func (it *gridItem) crossesFlexible(a axis) bool {
	if a == horizontal {
		return it.crossesFlexibleColumn
	}
	return it.crossesFlexibleRow
}

func (it *gridItem) crossesIntrinsic(a axis) bool {
	if a == horizontal {
		return it.crossesIntrinsicColumn
	}
	return it.crossesIntrinsicRow
}

func (it *gridItem) spannedLimit(a axis, tracks []gridTrack,
	parent float32, f func(computed.Length, float32) float32) float32 {
	from, to := it.trackRange(a)
	sum := float32(0)
	for i := from; i < to; i++ {
		v := f(tracks[i].max, parent)
		if !some(v) {
			return none
		}
		sum += v
	}
	return sum
}

func (it *gridItem) paddingBorderSize(basis float32) size {
	if it.node == nil {
		return size{}
	}
	if it.frame != nil {
		return edges(it.st.Padding, basis).add(borders(it.st)).sum()
	}
	return edges(it.st.Padding, basis).add(it.node.borders()).sum()
}

func isSelfStretch(a computed.Align) bool {
	return a == computed.AlignStretch || a == computed.AlignNormal
}

func (it *gridItem) knownDimensions(area size) size {
	if it.knownCache != nil && sameSize(it.knownCache[0], area) {
		return it.knownCache[1]
	}
	k := it.computeKnownDimensions(area)
	it.knownCache = &[2]size{area, k}
	return k
}

func sameSize(a, b size) bool {
	eq := func(x, y float32) bool { return x == y || (!some(x) && !some(y)) }
	return eq(a.w, b.w) && eq(a.h, b.h)
}

func (it *gridItem) computeKnownDimensions(area size) size {
	st := it.st
	margins := it.marginSums(area.w)
	ratio := ratioOf(it.node, st)
	pbSize := it.paddingBorderSize(area.w)
	adj := boxSizingAdjustment(st, pbSize)
	through := ratioInset(st, pbSize)
	inherent := ratioThrough(resolveSize(st.Size, area).mAdd(adj), ratio, through)
	minSize, maxSize := itemLimits(it.node, st, ratio, area, adj, pbSize)
	inner := area.mSub(margins).mMax(size{})
	w := inherent.w
	if !some(w) {
		switch {
		case st.Size.Width.Kind == computed.Stretch:
			w = inner.w
		case isSizingKeyword(st.Size.Width):
		case st.Margin.Left.Kind != computed.Auto && st.Margin.Right.Kind != computed.Auto && isSelfStretch(it.justifySelf):
			w = inner.w
		}
	}
	s := ratioThrough(size{w, inherent.h}, ratio, through)
	if !some(s.h) {
		switch {
		case st.Size.Height.Kind == computed.Stretch:
			s.h = inner.h
		case isSizingKeyword(st.Size.Height):
		case st.Margin.Top.Kind != computed.Auto && st.Margin.Bottom.Kind != computed.Auto && isSelfStretch(it.alignSelf):
			s.h = inner.h
		}
	}
	s = ratioThrough(s, ratio, through).mClamp(minSize, maxSize)
	for a, on := range it.subgrid {
		if on {
			s.set(axis(a), inner.get(axis(a)))
		}
	}
	return s
}

// gridAreaSize is the size of the item's grid area where its tracks are known.
func (it *gridItem) gridAreaSize(a axis, tracks, other []gridTrack,
	avail size, estimate func(*gridTrack, float32) float32) size {
	s := noSize
	from, to := it.trackRange(a)
	sum := float32(0)
	for i := from; i < to; i++ {
		t := &tracks[i]
		lo, hi := definiteValue(t.min, avail.get(a)), definiteValue(t.max, avail.get(a))
		if !some(lo) || !some(hi) || lo != hi {
			sum = none
			break
		}
		sum += t.baseSize
	}
	s.set(a, sum)
	if it.loose[a.other()] {
		switch {
		case some(it.fixed):
			s.set(a.other(), it.fixed)
		case it.owner != nil && it.owner.grid != nil:
			s.set(a.other(), it.owner.grid.axis(it.localAxis).extent(it.local))
		}
		return s
	}
	from, to = it.trackRange(a.other())
	sum = 0
	for i := from; i < to; i++ {
		v := estimate(&other[i], avail.get(a.other()))
		if !some(v) {
			sum = none
			break
		}
		sum += v + other[i].contentAlignmentAdjustment
	}
	s.set(a.other(), sum)
	return s
}

func (it *gridItem) gridAreaSizeCached(a axis, tracks, other []gridTrack,
	avail size, estimate func(*gridTrack, float32) float32) size {
	if it.areaCache != nil {
		return *it.areaCache
	}
	s := it.gridAreaSize(a, tracks, other, avail, estimate)
	it.areaCache = &s
	return s
}

func (it *gridItem) marginSums(innerWidth float32) size {
	m := it.st.Margin
	return size{
		w: resolveOrZero(m.Left, 0) + resolveOrZero(m.Right, 0) + it.extra[horizontal].start + it.extra[horizontal].end +
			it.shim[horizontal],
		h: resolveOrZero(m.Top, innerWidth) + it.shim[vertical] + resolveOrZero(m.Bottom, innerWidth) +
			it.extra[vertical].start + it.extra[vertical].end,
	}
}

func (it *gridItem) availMinusMargins(area, avail size) size {
	if !some(avail.w) && !some(avail.h) {
		return avail
	}
	margin := edges(it.st.Margin, area.w).add(rect{
		l: it.extra[horizontal].start, r: it.extra[horizontal].end,
		t: it.extra[vertical].start, b: it.extra[vertical].end,
	})
	return size{
		w: mMax(mSub(mSub(avail.w, margin.horizontal()), it.shim[horizontal]), 0),
		h: mMax(mSub(mSub(avail.h, margin.vertical()), it.shim[vertical]), 0),
	}
}

func (it *gridItem) keywordAdjustedSpace(area size, avail spaces) spaces {
	st := it.st
	if !isSizingKeyword(st.Size.Width) && !isSizingKeyword(st.Size.Height) {
		return avail
	}
	margins := it.marginSums(area.w)
	for _, a := range []axis{horizontal, vertical} {
		l := st.Size.Width
		if a == vertical {
			l = st.Size.Height
		}
		if !isSizingKeyword(l) {
			continue
		}
		stretch := mMax(mSub(area.get(a), margins.get(a)), 0)
		if k, s := resolveSizingKeyword(l, stretch, area.get(a)); k == keywordMeasure {
			avail = avail.with(a, s)
		}
	}
	return avail
}

// itemLimits are the smallest and the largest border box of n, a grid item of style st in area, a side that its
// min or max sizes leave open given by ratio. A subgrid's stand-in has no node.
func itemLimits(n *node, st *computed.Computed, ratio float32, area, adj, pbSize size) (size, size) {
	inset := ratioInset(st, pbSize)

	ownMin := resolveMinSize(st, area).mAdd(adj)
	least := heldOpen(st, ownMin, ratioThrough(ownMin, ratio, inset), area)
	least = stretched(least, st.MinSize, st, area).or(pbSize).mMax(pbSize)

	ownMax := resolveMaxSize(st, area).mAdd(adj)
	through := maxThrough(st, ratio, ownMax, inset)
	if n != nil && n.replaced {
		through = ratioThrough(ownMax, ratio, inset)
	}
	most := heldOpen(st, ownMax, through, area)
	most = stretched(most, st.MaxSize, st, area)

	return least, most
}

// heldOpen is through, the limits own with a side given by the ratio of st, but for a side that st sets a size
// of: a limit that comes by the ratio holds an auto size alone.
func heldOpen(st *computed.Computed, own, through, area size) size {
	if some(resolve(st.Size.Width, area.w)) {
		through.w = own.w
	}
	if some(resolve(st.Size.Height, area.h)) {
		through.h = own.h
	}

	return through
}

// heldByRatio is known, the sides found for n, an item with an aspect-ratio in an area, held to what n
// holds, as CSS Sizing 4 has it: no lower than its content is at its width, and no narrower than its content
// may be for a height of its own, unless a min size says otherwise. A height in percent of a row not sized yet
// is the ratio's, whatever the content, as in Chrome.
func (t *tree) heldByRatio(n *node, known, area size, room spaces) size {
	st := n.st
	ratio := aspectRatio(st)
	if n.replaced || !some(ratio) || isScrollContainer(st) {
		return known
	}

	givenWidth := some(resolve(st.Size.Width, area.w)) || isSizingKeyword(st.Size.Width)
	givenHeight := some(resolve(st.Size.Height, area.h)) || isSizingKeyword(st.Size.Height)

	if givenHeight {
		if !givenWidth && st.MinSize.Width.Kind == computed.Auto && some(known.w) {
			narrowest := spaces{minContentSpace, maxContentSpace}
			least := t.measureChildSize(n, noSize, area, narrowest, contentSize, horizontal, [2]bool{})
			known.w = fmax(known.w, least)
		}

		return known
	}

	if !some(known.w) {
		known.w = t.measureChildSize(n, noSize, area, room, inherentSize, horizontal, [2]bool{})
	}
	if st.Size.Height.Kind != computed.Auto || st.MinSize.Height.Kind != computed.Auto {
		return ratioThrough(known, ratio, ratioInset(st, edges(st.Padding, area.w).add(n.borders()).sum()))
	}
	known.h = t.measureChildSize(n, size{known.w, none}, area, room, inherentSize, vertical, [2]bool{})

	return known
}

func (t *tree) gridContribution(it *gridItem, a axis, area, avail size, fallback space) float32 {
	if it.node == nil {
		return 0
	}
	if a == horizontal && fallback.kind == minContent && it.asksNoWidth() {
		return it.node.leastWidth(area.w)
	}
	known := it.knownDimensions(area)
	if hasContentLimit(it.st) {
		lo, hi := t.withContentLimits(it.node, noSize, noSize, area)
		known = known.mClamp(lo, hi)
	}
	if it.frame == nil && (a == vertical || some(known.w)) {
		room := it.availMinusMargins(area, avail)
		known = t.heldByRatio(it.node, known, area, spaces{spaceOr(room.w, fallback), maxContentSpace})
	}
	if v := known.get(a); some(v) {
		return v
	}
	if a == vertical && it.st.Size.Width.Sized && !some(known.w) && some(area.w) {
		known.w = t.sizedWidthIn(it, area)
	}
	am := it.availMinusMargins(area, avail)
	space := spaces{spaceOr(am.w, fallback), spaceOr(am.h, fallback)}
	if it.frame != nil {
		defer t.reframe(it.node, *it.frame)()
	}
	measured := t.measureChildSize(it.node, known, area, it.keywordAdjustedSpace(area, space), inherentSize, a, [2]bool{})
	if a != horizontal || !it.st.Size.Width.Sized {
		return measured
	}
	adj := boxSizingAdjustment(it.st, it.paddingBorderSize(area.w))

	return sizedLength(it.st.Size.Width, measured, adj.w, area.w)
}

// sizedWidthIn is the width a grid item of a calc-size() width has in an
// area: its basis's width there, worked through the calculation, the
// width its height is measured at.
func (t *tree) sizedWidthIn(it *gridItem, area size) float32 {
	room := mMax(mSub(area.w, it.marginSums(area.w).w), 0)
	avail := it.keywordAdjustedSpace(area, spaces{def(room), maxContentSpace})
	basis := t.measureChildSize(it.node, noSize, area, avail, inherentSize, horizontal, [2]bool{})
	adj := boxSizingAdjustment(it.st, it.paddingBorderSize(area.w))

	return sizedLength(it.st.Size.Width, basis, adj.w, area.w)
}

func (t *tree) minContentContribution(it *gridItem, a axis, area, avail size) float32 {
	return t.gridContribution(it, a, area, avail, minContentSpace)
}

func (t *tree) maxContentContribution(it *gridItem, a axis, area, avail size) float32 {
	return t.gridContribution(it, a, area, avail, maxContentSpace)
}

func (t *tree) minContentContributionCached(it *gridItem, a axis, area, avail size) float32 {
	if v := it.minContentCache.get(a); some(v) {
		return v
	}
	v := t.minContentContribution(it, a, area, avail)
	it.minContentCache.set(a, v)
	return v
}

func (t *tree) maxContentContributionCached(it *gridItem, a axis, area, avail size) float32 {
	if v := it.maxContentCache.get(a); some(v) {
		return v
	}
	v := t.maxContentContribution(it, a, area, avail)
	it.maxContentCache.set(a, v)
	return v
}

// asksNoWidth reports a picture as wide as a share of its track, or no wider than one: it asks the
// track for no width at its narrowest, CSS Sizing 3 (compressible replaced elements).
func (it *gridItem) asksNoWidth() bool {
	if it.node == nil || !it.node.replaced {
		return false
	}

	return hasPercent(it.st.Size.Width) || hasPercent(it.st.MaxSize.Width)
}

// ownThrough is the border box that an item of style st asks for in area, a height it leaves open given by ratio
// for the width that its limits leave.
func ownThrough(st *computed.Computed, ratio float32, area, adj, pbSize size) size {
	own := resolveSize(st.Size, area).mAdd(adj)
	inset := ratioInset(st, pbSize)
	through := ratioThrough(own, ratio, inset)
	if some(own.h) || !some(own.w) {
		return through
	}

	least, most := resolveMinSize(st, area).mAdd(adj), resolveMaxSize(st, area).mAdd(adj)
	held := size{mClamp(own.w, least.w, most.w), none}
	through.h = ratioThrough(held, ratio, inset).h

	return through
}

// minimumContribution is the item's automatic minimum size in a, Taffy's
// minimum_contribution.
func (t *tree) minimumContribution(it *gridItem, a axis, tracks []gridTrack, area, inner size) float32 {
	if a == horizontal && it.asksNoWidth() {
		return it.node.leastWidth(area.w)
	}
	st := it.st
	ratio := ratioOf(it.node, st)
	pbSize := it.paddingBorderSize(area.w)
	adj := boxSizingAdjustment(st, pbSize)
	sizeStyle, minStyle, maxStyle := st.Size.Width, st.MinSize.Width, st.MaxSize.Width
	if a == vertical {
		sizeStyle, minStyle, maxStyle = st.Size.Height, st.MinSize.Height, st.MaxSize.Height
	}
	if v := ownThrough(st, ratio, area, adj, pbSize).get(a); some(v) {
		if minStyle.Kind == computed.Auto && (maxStyle.Kind == computed.Auto || maxStyle.Kind == computed.None) {
			return v
		}
		basis := area.get(a)
		lo := mAdd(resolve(minStyle, basis), adj.get(a))
		hi := mAdd(resolve(maxStyle, basis), adj.get(a))
		return mClamp(v, lo, hi)
	}
	if isSizingKeyword(sizeStyle) {
		return t.minContentContributionCached(it, a, area, area)
	}
	// a keyword min-width is the content size it names, whatever tracks the item spans; a min-height asks
	// for nothing, as in Chrome
	if a == vertical && isSizingKeyword(minStyle) {
		return pbSize.h
	}
	if a == horizontal {
		switch minStyle.Kind {
		case computed.MinContent, computed.FitContent:
			return t.minContentContributionCached(it, a, area, area)
		case computed.MaxContent:
			return t.maxContentContributionCached(it, a, area, area)
		case computed.Auto, computed.Fixed, computed.Fr, computed.None, computed.Stretch:
		}
	}
	if v := ratioThrough(resolveMinSize(st, area.or(size{})).mAdd(adj), ratio, ratioInset(st, pbSize)).get(a); some(v) {
		return fmax(v, pbSize.get(a))
	}
	if v := automaticMinSize(st.Overflow).get(a); some(v) {
		return fmax(v, pbSize.get(a))
	}
	from, to := it.trackRange(a)
	spansAuto, anyFr := false, false
	for i := from; i < to; i++ {
		if behavesAsAuto(tracks[i].min, inner.get(a)) {
			spansAuto = true
		}
		if tracks[i].max.Kind == computed.Fr {
			anyFr = true
		}
	}
	if !spansAuto || (to-from != 1 && anyFr) {
		return pbSize.get(a)
	}
	if it.node != nil && it.node.isSvg() {
		return pbSize.get(a)
	}
	contribution := t.minContentContributionCached(it, a, area, area)
	limit := it.spannedLimit(a, tracks, inner.get(a), definiteValue)
	margins := it.marginSums(area.w)
	if some(limit) {
		contribution = fmin(contribution, fmax(limit-margins.get(a), pbSize.get(a)))
	}
	return contribution
}

func (t *tree) minimumContributionCached(it *gridItem, a axis, tracks []gridTrack, area, inner size) float32 {
	if v := it.minimumCache.get(a); some(v) {
		return v
	}
	v := t.minimumContribution(it, a, tracks, area, inner)
	it.minimumCache.set(a, v)
	return v
}
