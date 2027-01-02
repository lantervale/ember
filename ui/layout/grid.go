package layout

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// nearlyEqual is how far a grid may be from the sum of its tracks by rounding alone.
const nearlyEqual = 0.01

func gridAlignContent(a computed.Align) alignment {
	if a.Position() == computed.AlignNormal {
		return align(computed.AlignStretch)
	}
	return align(a)
}

// grid lays out a grid container, CSS Grid §12, Taffy's compute_grid_layout.
//
//nolint:cyclop,funlen,gocognit,gocyclo,nestif // Taffy's compute_grid_layout, kept in its shape
func (t *tree) grid(n *node, in input) output {
	st := n.st
	ratio := aspectRatio(st)
	padding := edges(st.Padding, in.parent.w)
	border := n.borders()
	pbSize := padding.add(border).sum()
	adj := boxSizingAdjustment(st, pbSize)
	minSize := stretched(resolveMinSize(st, in.parent).withAspectRatio(ratio).mAdd(adj), st.MinSize, st, in.parent)
	maxSize := stretched(resolveMaxSize(st, in.parent).withAspectRatio(ratio).mAdd(adj), st.MaxSize, st, in.parent)
	preferred := noSize
	if in.sizing == inherentSize {
		preferred = resolveSize(st.Size, in.parent).withAspectRatio(ratio).mAdd(adj)
	}
	g := n.ownGutter()
	ge := mirroredGutterEdges(st, g)
	inset := padding.add(border).add(ge)
	alignContent := gridAlignContent(st.AlignContent)
	justifyContent := gridAlignContent(st.JustifyContent)
	alignItems, justifyItems := st.AlignItems, st.JustifyItems

	sub := n.handed()
	floor := pbSize
	for a, s := range sub {
		if s == nil {
			continue
		}
		floor.set(axis(a), 0)
		minSize.set(axis(a), none)
		maxSize.set(axis(a), none)
		preferred.set(axis(a), none)
		if len(s.tracks) > 0 {
			margin := edgesAlong(edges(st.Margin, in.parent.w), axis(a))
			preferred.set(axis(a), s.tracks[len(s.tracks)-1].end-margin.start-margin.end)
		}
	}
	if sub[horizontal] != nil {
		justifyContent = align(computed.AlignStart)
	}
	if sub[vertical] != nil {
		alignContent = align(computed.AlignStart)
	}
	known := in.known.or(preferred)
	constrained := spaces{spaceOr(known.w, in.avail.w), spaceOr(known.h, in.avail.h)}
	constrained = spaces{constrained.w.mClamp(minSize.w, maxSize.w).mMax(floor.w),
		constrained.h.mClamp(minSize.h, maxSize.h).mMax(floor.h)}
	availGrid := spaces{
		w: constrained.w.mapDefinite(func(v float32) float32 { return v - inset.horizontal() }),
		h: constrained.h.mapDefinite(func(v float32) float32 { return v - inset.vertical() }),
	}
	outer := known.mClamp(minSize, maxSize).mMax(floor)
	if !some(outer.h) {
		// a grid is as high as its rows ask, whatever the room under it
		availGrid.h = maxContentSpace
	}
	innerMin := minSize.mSub(inset.sum())
	inner := size{mSub(outer.w, inset.horizontal()), mSub(outer.h, inset.vertical())}

	if in.run == computeSize {
		if outer.both() {
			return sizeOutput(outer)
		}
		if in.axis == axisHorizontal && some(outer.w) {
			return sizeOutput(size{outer.w, 0})
		}
	}

	autoFit := outer.or(maxSize).or(minSize).mClamp(minSize, maxSize).mMax(floor).mSub(inset.sum())
	p := t.planGrid(n, autoFit, outer.or(maxSize))
	items := p.items
	colLines, rowLines := p.lines[horizontal], p.lines[vertical]
	finalCols, finalRows := p.counts[horizontal], p.counts[vertical]
	basis := or(inner.w, 0)
	gaps := [2]float32{usedGap(n, horizontal, basis), usedGap(n, vertical, basis)}
	columns := p.tracks(n, horizontal, gaps[horizontal], in.parent.w)
	rows := p.tracks(n, vertical, gaps[vertical], in.parent.w)
	if !some(known.w) && in.avail.w.definite() && slices.ContainsFunc(columns, isFlexibleTrack) {
		return t.gridInRoom(n, in)
	}
	colItems := t.sizingItems(n, items, horizontal, gaps, basis)
	rowItems := t.sizingItems(n, items, vertical, gaps, basis)
	resolveItemTrackIndexes(items, finalCols, finalRows)
	resolveItemTrackIndexes(colItems, finalCols, finalRows)
	resolveItemTrackIndexes(rowItems, finalCols, finalRows)
	markCrossings(colItems, columns, rows)
	markCrossings(rowItems, columns, rows)
	markCrossings(items, columns, rows)
	hasBaseline := false
	for _, it := range items {
		if it.baselineAlignedIn(horizontal) || it.baselineAlignedIn(vertical) {
			hasBaseline = true
		}
	}
	byMax := func(tr *gridTrack, parent float32) float32 { return definiteValue(tr.max, parent) }
	byBase := func(tr *gridTrack, _ float32) float32 { return tr.baseSize }
	t.trackSizing(horizontal, none, justifyContent,
		alignContent, availGrid, inner, columns, rows, colItems, byMax, hasBaseline)
	handTracks(items, horizontal, columns, gaps[horizontal], false)
	colSum := sumBaseSizes(columns)
	inner.w = or(inner.w, colSum)
	if in.run == computeSize && in.axis == axisHorizontal {
		w := fmax(mClamp(colSum+inset.horizontal(), minSize.w, maxSize.w), floor.w)
		return sizeOutput(size{w, 0})
	}
	asked := colSum + inset.horizontal()
	limited := fmax(mClamp(asked, minSize.w, maxSize.w), floor.w)
	held := abs(limited-asked) > nearlyEqual
	resolved := slices.ContainsFunc(columns, usesPercentageTrack)
	if !some(outer.w) && (held || resolved || shareAnew(columns, colSum)) {
		return t.gridOfWidth(n, in, limited)
	}
	t.layOutOwners(items, rowItems, columns, rows, inner, byBase)
	for _, it := range rowItems {
		it.areaCache = nil
	}
	rowBaseline := hasBaseline || slices.ContainsFunc(rowItems, (*gridItem).baselineAligned)
	t.trackSizing(vertical, innerMin.h, alignContent,
		justifyContent, availGrid, inner, rows, columns, rowItems, byBase, rowBaseline)
	handTracks(items, vertical, rows, gaps[vertical], false)
	rowSum := sumBaseSizes(rows)
	borderBox := size{
		w: fmax(mClamp(or(known.w, colSum+inset.horizontal()), minSize.w, maxSize.w), floor.w),
		h: fmax(mClamp(or(known.h, rowSum+inset.vertical()), minSize.h, maxSize.h), floor.h),
	}
	contentBox := size{fmax(0, borderBox.w-inset.horizontal()), fmax(0, borderBox.h-inset.vertical())}
	if in.run == computeSize {
		return sizeOutput(borderBox)
	}
	inner = contentBox

	hasPercentRow := slices.ContainsFunc(rows, usesPercentageTrack)
	columnChanged := false
	for _, it := range colItems {
		if !it.crossesIntrinsicColumn {
			continue
		}
		area := it.gridAreaSize(horizontal, columns, rows, inner, byBase)
		v := t.minContentContribution(it, horizontal, area, area.with(horizontal, none))
		if !some(it.minContentCache.w) || v != it.minContentCache.w {
			columnChanged = true
		}
		if it.node != nil && it.node.wrapsColumn() {
			widest := t.maxContentContribution(it, horizontal, area, area.with(horizontal, none))
			columnChanged = columnChanged || widest != it.maxContentCache.w
		}
		it.areaCache = &area
		it.minContentCache.w = v
		it.maxContentCache.w = none
		it.minimumCache.w = none
	}
	rerunRows := !some(outer.h) && hasPercentRow
	rowChanged := false
	if columnChanged {
		t.trackSizing(horizontal, none, justifyContent,
			alignContent, availGrid, inner, columns, rows, colItems, byBase, hasBaseline)
		handTracks(items, horizontal, columns, gaps[horizontal], false)
		t.layOutOwners(items, rowItems, columns, rows, inner, byBase)
		if !rerunRows {
			for _, it := range rowItems {
				if !it.crossesIntrinsicRow {
					continue
				}
				area := it.gridAreaSize(vertical, rows, columns, inner, byBase)
				v := t.minContentContribution(it, vertical, area, area.with(vertical, none))
				if !some(it.minContentCache.h) || v != it.minContentCache.h {
					rowChanged = true
				}
				it.areaCache = &area
				it.minContentCache.h = v
				it.maxContentCache.h = none
				it.minimumCache.h = none
			}
			rerunRows = rowChanged
		}
	}
	switch {
	case some(outer.h):
	case hasPercentRow:
		availGrid.h = def(contentBox.h)
		forgetHeights(rowItems)
	default:
		inner.h = none // the height so far is that of rows beside other columns
	}
	if rerunRows {
		t.trackSizing(vertical, innerMin.h, alignContent,
			justifyContent, availGrid, inner, rows, columns, rowItems, byBase, rowBaseline)
		handTracks(items, vertical, rows, gaps[vertical], false)
	}
	if columnChanged {
		borderBox.w = fmax(mClamp(or(known.w, sumBaseSizes(columns)+inset.horizontal()), minSize.w, maxSize.w), floor.w)
		contentBox.w = fmax(0, borderBox.w-inset.horizontal())
	}
	if rowChanged && !hasPercentRow {
		borderBox.h = fmax(mClamp(or(known.h, sumBaseSizes(rows)+inset.vertical()), minSize.h, maxSize.h), floor.h)
		contentBox.h = fmax(0, borderBox.h-inset.vertical())
	}
	if !some(outer.h) && shareAnew(rows, contentBox.h) {
		inner.h, availGrid.h = contentBox.h, def(contentBox.h)
		forgetHeights(rowItems)
		t.trackSizing(vertical, innerMin.h, alignContent,
			justifyContent, availGrid, inner, rows, columns, rowItems, byBase, rowBaseline)
		handTracks(items, vertical, rows, gaps[vertical], false)
	}

	inlineWithoutScrollbar := fmax(borderBox.w-pbSize.w, 0)
	startGutter := fmin(ge.l, inlineWithoutScrollbar)
	endGutter := fmin(ge.r, inlineWithoutScrollbar-startGutter)
	alignTracks(contentBox.w, span{padding.l + startGutter, padding.r + endGutter}, span{border.l, border.r}, columns,
		justifyContent)
	alignTracks(contentBox.h, span{padding.t, padding.b}, span{border.t, border.b}, rows, alignContent)
	handTracks(items, horizontal, columns, gaps[horizontal], true)
	handTracks(items, vertical, rows, gaps[vertical], true)

	paddingBoxInset := border.add(ge)
	container := overflowContainer{
		scroll:  isScrollContainer(st),
		padded:  paddedOverflow(st),
		size:    size{borderBox.w - paddingBoxInset.horizontal(), 0},
		padding: padding,
	}
	var overflow rect
	for i, it := range items {
		area := rect{
			t: rows[it.rowIndexes.start+1].offset,
			b: rows[it.rowIndexes.end].offset,
			l: columns[it.columnIndexes.start+1].offset,
			r: columns[it.columnIndexes.end].offset,
		}
		contribution, y, h, baseline, last := t.alignAndPositionItem(it, uint32(i), area,
			size{area.r - area.l, area.b - area.t}, alignItems, justifyItems, paddingBoxInset, container)
		it.yPosition, it.height, it.baseline, it.lastBaseline = y, h, baseline, last
		overflow = overflow.union(contribution)
	}

	var candidates []oofCandidate
	order := uint32(len(items)) //nolint:gosec // a grid's item count never nears 2^32
	next := 0
	claimsHere := containingBlockClaims(st)
	for i, k := range n.kids {
		if next < len(items) && items[next].sourceOrder == i {
			candidates = append(candidates, items[next].oof...)
			next++
			continue
		}
		if k.st.Display == computed.DisplayNone {
			k.unrounded = placed{order: order}
			t.performChildLayout(k, noSize, noSize, maxContentSpaces, inherentSize)
			order++
			continue
		}
		if !outOfFlow(k.st.Position) {
			continue
		}
		justify := k.st.JustifySelf
		if justify == computed.AlignAuto {
			justify = justifyItems
		}
		self := k.st.AlignSelf
		if self == computed.AlignAuto {
			self = alignItems
		}
		self, justify = sided(self, k, n, vertical), sided(justify, k, n, horizontal)
		var area rect
		if claimsHere.take(k.st.Position) {
			area = staticGridArea(colLines, rowLines, k.st, finalRows, finalCols, rows, columns, border, ge, borderBox)
		} else {
			area = rect{
				l: border.l + padding.l + ge.l,
				r: borderBox.w - border.r - padding.r - ge.r,
				t: border.t + padding.t,
				b: borderBox.h - border.b - padding.b - g.y,
			}
		}
		candidates = append(candidates, oofCandidate{
			node:     k,
			order:    order,
			position: k.st.Position,
			x:        staticFromAlignment(align(justify), span{area.l, area.r}),
			y:        staticFromAlignment(align(self), span{area.t, area.b}),
		})
		order++
	}
	n.grid = newGridInfo(colLines, finalCols, columns, rowLines, finalRows, rows)
	if st.Dir == computed.RTL {
		n.grid.mirror = borderBox.w
	}
	area := oofArea{size: borderBox.sub(paddingBoxInset.sum()), offset: point{paddingBoxInset.l, paddingBoxInset.t}}
	if paddedOverflow(st) {
		overflow = overflow.union(rect{r: padding.r, b: padding.b})
	}
	port := borderBox.sub(border.sum()).sub(size{g.x, g.y})
	out := output{
		size:          borderBox,
		overflow:      finalizeOverflow(overflow, port, [2]bool{}, isScrollContainer(st)),
		firstBaseline: none,
		lastBaseline:  none,
		oof:           candidates,
		area:          &area,
	}
	if len(items) > 0 {
		firstRow := items[0].rowIndexes.start
		for _, it := range items {
			firstRow = min(firstRow, it.rowIndexes.start)
		}
		var first *gridItem
		for _, it := range items {
			if it.rowIndexes.start != firstRow {
				continue
			}
			if first == nil {
				first = it
				if it.baselineAligned() {
					break
				}
				continue
			}
			if it.baselineAligned() {
				first = it
				break
			}
		}
		out.firstBaseline = first.yPosition + or(first.baseline, first.height)
		if !some(first.baseline) {
			out.synthetic = first.height
		}
		out.lastBaseline = gridLastBaseline(items)
	}
	return out
}

// gridLastBaseline is a grid's last baseline: that of the items of its last row on their
// last baseline, else the last baseline of the last item there.
func gridLastBaseline(items []*gridItem) float32 {
	lastRow := 0
	for _, it := range items {
		lastRow = max(lastRow, it.rowIndexes.end)
	}
	var last *gridItem
	for _, it := range items {
		if it.rowIndexes.end != lastRow {
			continue
		}
		if it.baselineAligned() && it.lastIn(vertical) {
			last = it
			break
		}
		if last == nil || it.columnIndexes.start >= last.columnIndexes.start {
			last = it
		}
	}
	return last.yPosition + or(last.lastBaseline, last.height)
}

func sumBaseSizes(tracks []gridTrack) float32 {
	s := float32(0)
	for i := range tracks {
		s += tracks[i].baseSize
	}
	return s
}

func alignTracks(contentBox float32, padding, border span, tracks []gridTrack, a alignment) {
	used := sumBaseSizes(tracks)
	free := contentBox - used
	origin := padding.start + border.start
	count := 0
	for i := 1; i < len(tracks); i += 2 {
		if !tracks[i].collapsed {
			count++
		}
	}
	k := applyAlignmentFallback(free, count, a)
	emptyOffset := float32(0)
	if count == 0 {
		emptyOffset = computeAlignmentOffset(free, count, 0, k, false, true)
	}
	total := origin + emptyOffset
	seen := false
	for i := range tracks {
		tr := &tracks[i]
		gutter := i%2 == 0
		nonCollapsed := !gutter && !tr.collapsed
		offset := float32(0)
		if nonCollapsed {
			offset = computeAlignmentOffset(free, count, 0, k, false, !seen)
			seen = true
		}
		tr.offset = total + offset
		total += offset + tr.baseSize
	}
}

// alignAndPositionItem sizes a grid item in its area and aligns it, Taffy's
// align_and_position_item.
//
//nolint:cyclop,funlen,gocognit,gocyclo // Taffy's align_and_position_item, kept in its shape
func (t *tree) alignAndPositionItem(it *gridItem, order uint32, area rect, cb size, _, _ computed.Align,
	paddingBoxInset rect, container overflowContainer) (rect, float32, float32, float32, float32) {
	n := it.node
	st := n.st
	areaSize := size{area.r - area.l, area.b - area.t}
	ratio := n.styledRatio()
	justify, self := it.justifyAligned(), it.alignSelf
	pos := st.Position
	insetH := span{resolve(st.Inset.Left, cb.w), resolve(st.Inset.Right, cb.w)}
	insetV := span{resolve(st.Inset.Top, cb.h), resolve(st.Inset.Bottom, cb.h)}
	padding := edges(st.Padding, cb.w)
	border := n.borders()
	pbSize := padding.add(border).sum()
	adj := boxSizingAdjustment(st, pbSize)
	through := ratioInset(st, pbSize)
	inherent := ratioThrough(resolveSize(st.Size, cb).mAdd(adj), ratio, through)
	minSize, maxSize := itemLimits(n, st, ratio, cb, adj, pbSize)
	if it.subgrid[horizontal] {
		justify, inherent.w, minSize.w, maxSize.w = computed.AlignStretch, none, none, none
	}
	if it.subgrid[vertical] {
		self, inherent.h, minSize.h, maxSize.h = computed.AlignStretch, none, none, none
	}
	hAlign := justify
	if hAlign == computed.AlignNormal {
		if some(inherent.w) || isSizingKeyword(st.Size.Width) {
			hAlign = computed.AlignStart
		} else {
			hAlign = computed.AlignStretch
		}
	}
	vAlign := self
	if vAlign == computed.AlignNormal {
		// an item of an aspect ratio stretches in one axis, its other following: across, unless
		// it fills its row or has a width
		if some(inherent.h) || isSizingKeyword(st.Size.Height) ||
			some(ratio) && (hAlign == computed.AlignStretch || some(inherent.w) || n.replaced) {
			vAlign = computed.AlignStart
		} else {
			vAlign = computed.AlignStretch
		}
	}
	margin := optionalEdges(st.Margin, cb.w)
	inner := size{
		w: fmax(mSub(mSub(areaSize.w, margin.l), margin.r)-it.shim[horizontal], 0),
		h: fmax(mSub(mSub(areaSize.h, margin.t), margin.b)-it.shim[vertical], 0),
	}
	kw, kwSpace := keywordNone, space{}
	if !some(inherent.w) && !it.subgrid[horizontal] {
		kw, kwSpace = resolveSizingKeyword(st.Size.Width, inner.w, cb.w)
	}
	kh, khSpace := keywordNone, space{}
	if !some(inherent.h) && !it.subgrid[vertical] {
		kh, khSpace = resolveSizingKeyword(st.Size.Height, inner.h, cb.h)
	}
	keywordMeasured := noSize
	if kw == keywordMeasure && kh == keywordMeasure && !outOfFlow(pos) {
		keywordMeasured = t.measureChildSizeBoth(n, noSize, cb, spaces{kwSpace, khSpace}, inherentSize)
	}
	w := inherent.w
	if !some(w) {
		switch {
		case outOfFlow(pos) && some(insetH.start) && some(insetH.end):
			w = fmax(inner.w-insetH.start-insetH.end, 0)
		case kw == keywordExact:
			w = kwSpace.v
		case kw == keywordMeasure:
			w = keywordMeasured.w
			if !some(w) {
				w = t.measureChildSize(n, noSize, cb, spaces{kwSpace, def(inner.h)}, inherentSize, horizontal, [2]bool{})
			}
		case it.subgrid[horizontal]:
			w = inner.w
		case some(margin.l) && some(margin.r) && hAlign == computed.AlignStretch && !outOfFlow(pos):
			w = inner.w
		}
	}
	s := ratioThrough(size{w, inherent.h}, ratio, through)
	if !some(s.h) {
		switch {
		case outOfFlow(pos) && some(insetV.start) && some(insetV.end):
			s.h = fmax(inner.h-insetV.start-insetV.end, 0)
		case kh == keywordExact:
			s.h = khSpace.v
		case kh == keywordMeasure:
			s.h = keywordMeasured.h
			if !some(s.h) {
				wSpace := def(inner.w)
				if some(s.w) {
					wSpace = def(s.w)
				}
				s.h = t.measureChildSize(n, size{s.w, none}, cb, spaces{wSpace, khSpace}, inherentSize, vertical, [2]bool{})
			}
		case it.subgrid[vertical]:
			s.h = inner.h
		case some(margin.t) && some(margin.b) && vAlign == computed.AlignStretch && !outOfFlow(pos):
			s.h = inner.h
		}
	}
	if !outOfFlow(pos) {
		s = t.sizedGridItem(n, s, inner, cb, adj, kh == keywordMeasure)
	}
	s = ratioThrough(s, ratio, through).mClamp(minSize, maxSize)
	if !outOfFlow(pos) {
		s = t.heldByRatio(n, s, cb, spaces{def(inner.w), maxContentSpace}).mClamp(minSize, maxSize)
	}
	innerSpaces := spaces{def(inner.w), def(inner.h)}
	if outOfFlow(pos) && !s.both() {
		s = t.measureChildSizeBoth(n, s, cb, innerSpaces, inherentSize)
	}
	out := t.performChildLayout(n, s, cb, innerSpaces, inherentSize)
	final := s.or(out.size).mClamp(minSize, maxSize)
	if hasContentLimit(st) {
		// its content-keyword min and max sizes are kept by its own layout
		final = out.size
	}
	if n.role == roleTable {
		// A table is as big as it lays itself out: narrowed by its collapsed columns, shortened
		// by its collapsed rows.
		final = out.size
	}
	x, xMargin := alignItemWithinArea(span{area.l, area.r},
		align(hAlign), final.w, pos, insetH, span{margin.l, margin.r}, it.shimSpan(horizontal))
	y, yMargin := alignItemWithinArea(span{area.t, area.b}, align(vAlign),
		final.h, pos, insetV, span{margin.t, margin.b}, it.shimSpan(vertical))
	x += gridRelativeOffset(pos, insetH)
	yWithout := y
	y += gridRelativeOffset(pos, insetV)
	gutter := scrollbarGutter(st)
	resolvedMargin := rect{l: xMargin.start, r: xMargin.end, t: yMargin.start, b: yMargin.end}
	it.oof = nil
	if len(out.oof) > 0 {
		it.oof = translateCandidates(out.oof, point{x, y})
	}
	n.unrounded = placed{
		order:     order,
		location:  point{x, y},
		size:      final,
		overflow:  out.overflow,
		scrollbar: size{gutter.x, gutter.y},
		padding:   padding,
		border:    border,
		margin:    resolvedMargin,
	}
	at := point{x - paddingBoxInset.l, y - paddingBoxInset.t}
	contribution := overflowContribution(at, final, out.overflow.rect, border, st.Overflow, n, container,
		resolvedMargin)
	contribution = contribution.union(inFlowBounds(n, at, final, container, resolvedMargin))
	return contribution, yWithout, final.h, childFirstBaseline(out.firstBaseline, final.h, st.Overflow.Height),
		childLastAlignedBaseline(out, final.h, st.Overflow.Height)
}

func alignItemWithinArea(area span, a alignment, s float32,
	pos computed.Position, inset, margin, shim span) (float32, span) {
	nonAuto := span{or(margin.start, 0) + shim.start, or(margin.end, 0) + shim.end}
	areaSize := fmax(area.end-area.start, 0)
	free := fmax(areaSize-s-nonAuto.start-nonAuto.end, 0)
	autos := 0
	if !some(margin.start) {
		autos++
	}
	if !some(margin.end) {
		autos++
	}
	autoSize := float32(0)
	if autos > 0 {
		autoSize = free / float32(autos)
	}
	resolved := span{or(margin.start, autoSize) + shim.start, or(margin.end, autoSize) + shim.end}
	overflows := s+nonAuto.start+nonAuto.end > areaSize
	var offset float32
	switch resolveSelfAlignmentSafety(a, overflows) {
	case computed.AlignEnd, computed.AlignFlexEnd, computed.AlignLastBaseline:
		offset = areaSize - s - resolved.end
	case computed.AlignCenter, computed.AlignAnchorCenter:
		offset = (areaSize - s + resolved.start - resolved.end) / 2
	case computed.AlignNormal, computed.AlignAuto, computed.AlignStretch, computed.AlignStart, computed.AlignFlexStart,
		computed.AlignBaseline, computed.AlignSpaceBetween, computed.AlignSpaceAround, computed.AlignSpaceEvenly:
		offset = resolved.start
	}
	if outOfFlow(pos) {
		switch {
		case some(inset.start):
			offset = inset.start + nonAuto.start
		case some(inset.end):
			offset = areaSize - inset.end - s - nonAuto.end
		}
	}
	return area.start + offset, resolved
}

func gridRelativeOffset(pos computed.Position, inset span) float32 {
	if pos != computed.Relative {
		return 0
	}
	return or(inset.start, or(-inset.end, 0))
}

func staticGridArea(colLines, rowLines gridLines, st *computed.Computed, rowCounts, colCounts trackCounts,
	rows, columns []gridTrack, border, gutter rect, borderBox size) rect {
	axisIndexes := func(p ozLines, counts trackCounts) (int, int, bool, bool) {
		s, e, okS, okE := p.resolveAbsolute()
		var si, ei int
		if okS {
			si, okS = counts.trackVecIndex(s)
		}
		if okE {
			ei, okE = counts.trackVecIndex(e)
		}
		return si, ei, okS, okE
	}
	startEdge := func(tracks []gridTrack, i int) float32 {
		if i+1 < len(tracks) {
			return tracks[i+1].offset
		}
		return tracks[i].offset
	}
	endEdge := func(tracks []gridTrack, i int) float32 {
		if i == 0 {
			if len(tracks) > 1 {
				return tracks[1].offset
			}
			return tracks[0].offset
		}
		return tracks[i].offset
	}
	cs, ce, okCS, okCE := axisIndexes(colLines.placement(st.Column), colCounts)
	rs, re, okRS, okRE := axisIndexes(rowLines.placement(st.Row), rowCounts)
	r := rect{l: border.l + gutter.l, r: borderBox.w - border.r - gutter.r,
		t: border.t, b: borderBox.h - border.b - gutter.b}
	if okCS {
		r.l = startEdge(columns, cs)
	}
	if okCE {
		r.r = endEdge(columns, ce)
	}
	if okRS {
		r.t = startEdge(rows, rs)
	}
	if okRE {
		r.b = endEdge(rows, re)
	}
	return r
}

// gridAxisInfo keeps one axis of a laid-out grid for its absolutely positioned children.
type gridAxisInfo struct {
	lines     gridLines
	counts    trackCounts
	positions []span
	// sizes are every track's, a collapsed one's zero.
	sizes     []float32
	collapsed [][2]int
	emptyLine float32
}

// gridInfo is a grid container's tracks after layout, Taffy's DetailedGridInfo. A right to
// left grid's columns are laid out in its mirror image, mirror its border box's width.
type gridInfo struct {
	columns, rows gridAxisInfo
	mirror        float32
}

func newGridAxisInfo(lines gridLines, counts trackCounts, tracks []gridTrack) gridAxisInfo {
	info := gridAxisInfo{lines: lines, counts: counts, emptyLine: none}
	for i := range tracks {
		tr := &tracks[i]
		if tr.kind != trackTrack {
			continue
		}
		if tr.collapsed {
			idx := len(info.positions)
			if n := len(info.collapsed); n > 0 && info.collapsed[n-1][1] == idx {
				info.collapsed[n-1][1]++
			} else {
				info.collapsed = append(info.collapsed, [2]int{idx, idx + 1})
			}
		}
		info.positions = append(info.positions, span{tr.offset, tr.offset + tr.baseSize})
		info.sizes = append(info.sizes, tr.baseSize)
	}
	if len(info.positions) == 0 && len(tracks) > 0 {
		info.emptyLine = tracks[0].offset
	}
	return info
}

func newGridInfo(colLines gridLines, colCounts trackCounts, columns []gridTrack,
	rowLines gridLines, rowCounts trackCounts, rows []gridTrack) *gridInfo {
	return &gridInfo{
		columns: newGridAxisInfo(colLines, colCounts, columns),
		rows:    newGridAxisInfo(rowLines, rowCounts, rows),
	}
}

// tracks is the axis as a box reports it.
func (g *gridAxisInfo) tracks() box.GridAxis {
	return box.GridAxis{Sizes: g.sizes, Implicit: g.counts.negative, Names: g.lines.listed}
}

func (g *gridInfo) axis(a axis) *gridAxisInfo {
	if a == horizontal {
		return &g.columns
	}
	return &g.rows
}

// extent is how far the tracks between lines l reach, none where the grid has no such tracks.
func (g *gridAxisInfo) extent(l lineSpan) float32 {
	s, okS := g.counts.trackVecIndex(l.start)
	e, okE := g.counts.trackVecIndex(l.end)
	if !okS || !okE || s >= e || e/2 > len(g.positions) {
		return none
	}
	return g.positions[e/2-1].end - g.positions[s/2].start
}

func (g *gridAxisInfo) trackEdge(index int, isStart bool) float32 {
	track := g.positions[index]
	for _, c := range g.collapsed {
		if index >= c[0] && index < c[1] {
			var adjacent int
			if isStart {
				adjacent = c[1]
			} else {
				adjacent = c[0] - 1
			}
			if adjacent >= 0 && adjacent < len(g.positions) {
				track = g.positions[adjacent]
			}
			break
		}
	}
	if isStart {
		return track.start
	}
	return track.end
}

func (g *gridAxisInfo) resolve(lines [2]computed.GridLine, paddingStart, paddingEnd float32) span {
	minLine, maxLine := -g.counts.negative, g.counts.explicit+g.counts.positive
	s, e, okS, okE := g.lines.placement(lines).resolveAbsolute()
	toIndex := func(l int, ok bool) (int, bool) {
		if !ok || l < minLine || l > maxLine {
			return 0, false
		}
		i, ok := g.counts.trackVecIndex(l)
		return i / 2, ok
	}
	si, okS := toIndex(s, okS)
	ei, okE := toIndex(e, okE)
	start := paddingStart
	if okS {
		switch {
		case si < len(g.positions):
			start = g.trackEdge(si, true)
		case len(g.positions) > 0:
			start = g.positions[len(g.positions)-1].end
		case some(g.emptyLine):
			start = g.emptyLine
		}
	}
	end := paddingEnd
	if okE {
		switch {
		case ei >= 1 && ei-1 < len(g.positions):
			end = g.trackEdge(ei-1, false)
		case len(g.positions) > 0:
			end = g.positions[0].start
		case some(g.emptyLine):
			end = g.emptyLine
		}
	}
	return span{start, fmax(start, end)}
}

// absoluteArea is the containing block an absolutely positioned child's grid lines give it
// inside the padding box.
func (g *gridInfo) absoluteArea(st *computed.Computed, paddingBox rect) rect {
	var c span
	if w := g.mirror; w > 0 {
		c = g.columns.resolve(st.Column, w-paddingBox.r, w-paddingBox.l)
		c = span{w - c.end, w - c.start}
	} else {
		c = g.columns.resolve(st.Column, paddingBox.l, paddingBox.r)
	}
	r := g.rows.resolve(st.Row, paddingBox.t, paddingBox.b)
	return rect{l: c.start, r: c.end, t: r.start, b: r.end}
}

// sizedGridItem is s, the size a grid item's basis keywords give it in an
// area of inner, with each calc-size() of its width and height worked on
// that basis: a width measured first where the basis leaves it to the
// content, a height so left, or measured, to the item's own layout, which
// works it.
func (t *tree) sizedGridItem(n *node, s, inner, cb, adj size, heightMeasured bool) size {
	st := n.st
	if st.Size.Width.Sized {
		if !some(s.w) {
			s.w = t.measureChildSize(n, noSize, cb, spaces{def(inner.w), def(inner.h)},
				inherentSize, horizontal, [2]bool{})
		}
		s.w = sizedLength(st.Size.Width, s.w, adj.w, cb.w)
	}
	if st.Size.Height.Sized && some(s.h) && !heightMeasured {
		s.h = sizedLength(st.Size.Height, s.h, adj.h, cb.h)
	}
	return s
}

// forgetHeights has items measured anew for the rows, in the columns as they are now.
func forgetHeights(items []*gridItem) {
	for _, it := range items {
		it.areaCache = nil
		it.minContentCache.h, it.maxContentCache.h, it.minimumCache.h = none, none, none
	}
}

func isFlexibleTrack(tr gridTrack) bool { return tr.isFlexible() }

func usesPercentageTrack(tr gridTrack) bool { return tr.usesPercentage() }

// shareAnew reports whether flexible tracks, sized for their content, share out the size of their grid once it
// is known: where their fr come to less than one, or to nothing, and leave some of it to the auto tracks or to
// none, or where its limits hold the grid smaller or larger than they are.
func shareAnew(tracks []gridTrack, size float32) bool {
	fr, flexible := float32(0), false
	for i := range tracks {
		if tracks[i].isFlexible() {
			fr += tracks[i].flexFactor()
			flexible = true
		}
	}

	return flexible && (fr < 1 || abs(sumBaseSizes(tracks)-size) > nearlyEqual)
}

// gridInRoom lays out n, a grid with flexible columns and no width of its own, in the room it is
// given: held between its narrowest and its widest, as any box that shrinks to fit. Its columns
// share that width, and not what they ask for where the room is no matter.
func (t *tree) gridInRoom(n *node, in input) output {
	widthIn := func(room space) float32 {
		return t.measureChildSize(n, in.known, in.parent, in.avail.with(horizontal, room), in.sizing, horizontal, [2]bool{})
	}
	narrowest, widest := widthIn(minContentSpace), widthIn(maxContentSpace)
	width := fmax(fmin(widest, in.avail.w.v), narrowest)
	if in.run == computeSize && in.axis == axisHorizontal {
		return sizeOutput(size{width, 0})
	}

	return t.gridOfWidth(n, in, width)
}

// gridOfWidth lays out n, a grid with no width of its own, in the width it comes to: its columns share that
// one out, and not what they asked for.
func (t *tree) gridOfWidth(n *node, in input, width float32) output {
	in.known.w = width
	in.knownIsDefinite.w = true

	return t.grid(n, in)
}
