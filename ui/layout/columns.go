package layout

import (
	"cmp"
	"math"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// Multi-column layout. A multi-column container lays its content out once, as one column
// of the used column width (the flow), then cuts that flow into columns: nothing is laid
// out again per column, as every column is as wide as the others. Each node keeps one
// layout, in the flow; where the cuts fall gives each box and each line the column it
// shows in, applied when the boxes are placed (keepFlow) and written. Blocks spanning
// the columns (column-span: all) cut the flow in parts, each laid out on its own one
// after the other in the flow: those between them as rows of columns, each balanced
// alone, and the spanners at the container's width, as one column of their own.

// columnEpsilon is the slack in comparing places in the flow, under Chrome's 1/64 px.
const columnEpsilon = 0.01

// columnSet is how a multi-column container's flow is cut: starts[k] is where column k
// starts in the flow, down the container's border box, and places[k] where it shows.
type columnSet struct {
	starts []float32
	places []columnPlace
	// rows are the rows of columns between the spanners, from the first column's top.
	rows []columnRow
	// leads are how far text-box-trim raises what each column shows, past the room
	// above the line it starts with.
	leads []float32
	// top is where the first column starts in the border box; width and gap the used
	// column width and gap, height the height of the columns and spanners down to the
	// end of the last.
	top, width, gap, height float32
	// lanes are where columns cut the boxes side by side in the flow, each its own way.
	lanes map[*node]laneCut
}

// laneCut is how columns cut a box side by side with others: from column first to the
// last of them all, at its own starts, and, stretched to the others, where it ends in
// that last column (none when it isn't). A flex or grid item stretched to the others
// shows in every column they do, the columns past its content (from own on, 0 for
// none) starting at its end. A row's cell whose content ends in its first column while
// a break beside it carries the row on fills that column's part of the row (fills).
type laneCut struct {
	first, last, own int
	starts           []float32
	end              float32
	fills            bool
	// apart is the cut of a box whose content goes on past what follows the box.
	apart bool
}

// lane is the columnSet the content of n, a box side by side with others, shows by, and
// how columns cut n (end none, last -1 when they don't as a lane).
func (c *columnSet) lane(n *node) (*columnSet, laneCut) {
	l, ok := c.lanes[n]
	if !ok {
		return c, laneCut{last: -1, end: none}
	}
	d := *c
	d.starts = slices.Clone(c.starts)
	for k := l.first + 1; k <= l.last && k < len(d.starts); k++ {
		if j := k - l.first; j < len(l.starts) {
			d.starts[k] = l.starts[j]
		} else {
			d.starts[k] = float32(math.Inf(1))
		}
	}
	if l.apart {
		for k := l.last + 1; k < len(d.starts); k++ {
			d.starts[k] = float32(math.Inf(1))
		}
	}
	return &d, l
}

// columnPlace is where a column shows in the container's border box: x from the content
// box's left (the first column's right edge is the content box's under rtl), top and
// bottom down it. A spanner shows as a column at x 0, span set.
type columnPlace struct {
	x, top, bottom float32
	span           bool
}

// columnRow is a row of count columns from the first, top down from the first column's
// top and height high.
type columnRow struct {
	first, count int
	top, height  float32
}

func (c *columnSet) pitch() float32 { return c.width + c.gap }

// lower moves every column and spanner down by offset, as align-content places them in
// their container.
func (c *columnSet) lower(offset float32) {
	c.top += offset
	for i := range c.places {
		c.places[i].top += offset
		c.places[i].bottom += offset
	}
}

// alignContentOffset is how far down align-content puts content with free room below
// it, safe where it says nothing, as a block container's.
func alignContentOffset(a computed.Align, free float32) float32 {
	alignment := align(a)
	alignment.safe = !alignment.unsafe
	k := applyAlignmentFallback(free, 1, alignment)
	return computeAlignmentOffset(free, 1, 0, k, false, true)
}

// at is the column showing the flow at y.
func (c *columnSet) at(y float32) int {
	k := 0
	for k+1 < len(c.starts) && c.starts[k+1] <= y+columnEpsilon {
		k++
	}
	return k
}

// last is the last column showing something of a box that ends at bottom, from column k.
func (c *columnSet) last(k int, bottom float32) int {
	for k+1 < len(c.starts) && c.starts[k+1] < bottom-columnEpsilon {
		k++
	}
	return k
}

// shift is how far column k's part of the flow shows from where the flow has it.
func (c *columnSet) shift(k int) point {
	return point{c.places[k].x, c.places[k].top - c.starts[k] - c.lead(k)}
}

// lead is how far text-box-trim raises what column k shows.
func (c *columnSet) lead(k int) float32 {
	if k < len(c.leads) {
		return c.leads[k]
	}
	return 0
}

// flowFrag is a node's place in the multi-column flow it is laid out in.
type flowFrag struct {
	cols *columnSet
	// y is the border box's top in the flow, col the column its border box's top shows
	// in, and ox and oy the origin from where that column's part shows, all less relative
	// offsets.
	y, ox, oy float32
	col       int
	// pieces are the box's parts when columns cut it, from its origin.
	pieces []geom.Rect
}

// partEnd is where column k, which n at at in the flow and h high goes on from, ends n's part:
// at the column's end, but where only n's own bottom edges are left for the next, where its
// top edges go past it, and where the part of a box in n ends so.
func (c *columnSet) partEnd(n *node, at point, h float32, k int) float32 {
	l := n.unrounded
	end := c.places[k].bottom
	next := c.starts[k+1]
	shown := next + c.shift(k).y
	if abs(shown-end) <= columnEpsilon {
		return end
	}

	below := l.padding.b + l.border.b
	if below > 0 && abs(next-(at.y+h-below)) <= columnEpsilon {
		return shown
	}

	above := l.padding.t + l.border.t
	if above > 0 && abs(next-(at.y+above)) <= columnEpsilon {
		return fmax(end, shown)
	}

	return or(c.kidsEnd(n, at, k), end)
}

// kidsEnd is where the parts in column k of the boxes in n that go on in the next end, the
// lowest of them, n at at in the flow; none when no box goes on.
func (c *columnSet) kidsEnd(n *node, at point, k int) float32 {
	low := none
	for _, kid := range n.kids {
		if kid.st.Display == computed.DisplayNone || outOfFlow(kid.st.Position) || !cuttable(kid) {
			continue
		}

		cs := c
		if _, ok := c.lanes[kid]; ok {
			cs, _ = c.lane(kid)
		}
		top := at.y + kid.unrounded.location.y - relativeShift(kid).y
		h := kid.unrounded.size.h
		if next := cs.starts[k+1]; next <= top+columnEpsilon || next >= top+h-columnEpsilon {
			continue
		}

		end := cs.partEnd(kid, point{at.x, top}, h, k)
		low = fmax(or(low, end), end)
	}

	return low
}

// lineShift is how far a line at y down the node's border box shows from there.
func (f *flowFrag) lineShift(y float32) (float32, float32) {
	k := f.cols.at(f.y + y)
	by := f.cols.shift(k)
	return by.x - f.cols.places[f.col].x - f.ox, by.y + f.y - f.oy
}

// cut gives f, n's, a piece in each column from first to last of a box of size w by h at at in
// the flow, each from the origin it returns: origin moved to the pieces' top-left. ends,
// when not nil, are where the box's content ends in the flow in each column but the last.
func (f *flowFrag) cut(n *node, at point, w, h float32, first, last int, origin point, ends []float32) point {
	cs := f.cols
	for k := first; k <= last; k++ {
		if cs.places[k].span && k > first && k < last {
			// a block round a spanner deeper down shows on either side of it
			continue
		}
		shift := cs.shift(k)
		top := fmax(at.y, cs.starts[k]+cs.lead(k)) + shift.y
		bottom := at.y + h + shift.y
		switch {
		case k == last:
		case ends != nil && some(ends[k-first]):
			bottom = fmin(ends[k-first]+shift.y, cs.places[k].bottom)
		case cs.places[k+1].span:
			// what a spanner cuts ends where its row's flow does
			bottom = fmin(cs.starts[k+1]+shift.y, cs.places[k].bottom)
		default:
			// A box that goes on in the next column fills this one to its end.
			bottom = cs.partEnd(n, at, h, k)
		}
		f.pieces = append(f.pieces, geom.Rect{X: at.x + shift.x, Y: top, W: w, H: fmax(bottom-top, 0)})
	}
	f.pieces = n.heldTo(f.pieces)
	left := origin.x
	for _, p := range f.pieces {
		origin.x, origin.y = fmin(origin.x, p.X), fmin(origin.y, p.Y)
	}
	f.ox = origin.x - left
	for i := range f.pieces {
		f.pieces[i].X -= origin.x
		f.pieces[i].Y -= origin.y
	}
	return origin
}

// heldTo is pieces, the parts columns cut n into, down to where n's own height ends: a
// part that fills its column counts for all of it, so a height or a max-height may be used
// up before the content is, which then overflows, as Chrome's.
func (n *node) heldTo(pieces []geom.Rect) []geom.Rect {
	var grown float32
	for _, p := range pieces {
		grown += p.H
	}
	left := n.cutHeight(grown)
	if left >= grown-columnEpsilon {
		return pieces
	}

	for i := range pieces {
		if i > 0 && left <= columnEpsilon {
			return pieces[:i]
		}
		pieces[i].H = fmin(pieces[i].H, left)
		left -= pieces[i].H
	}

	return pieces
}

// cutHeight is how high n is in all, its parts one under the other, when they would be
// grown high: a height or a max-height of a percentage says nothing here.
func (n *node) cutHeight(grown float32) float32 {
	if n.role != roleNone || wrapsSpanner(n) {
		return grown
	}
	st, laid := n.st, n.unrounded
	basis := size{n.parent.unrounded.size.w, none}
	adj := boxSizingAdjustment(st, laid.padding.add(laid.border).sum())
	if height := resolveSize(st.Size, basis).h; some(height) {
		return laid.size.h
	}

	least := mAdd(resolveMinSize(st, basis).h, adj.h)
	most := mAdd(resolveMaxSize(st, basis).h, adj.h)
	if some(least) && laid.size.h <= least+columnEpsilon {
		grown -= n.roomBelow()
	}

	return mClamp(grown, least, most)
}

// roomBelow is the room between the lowest of n's children in the flow and its own bottom
// edges, 0 for a box of lines.
func (n *node) roomBelow() float32 {
	low := none
	for _, k := range n.kids {
		if k.st.Display == computed.DisplayNone || outOfFlow(k.st.Position) {
			continue
		}
		low = fmax(or(low, negInf), k.unrounded.location.y+k.unrounded.size.h)
	}
	if !some(low) {
		return 0
	}
	laid := n.unrounded

	return fmax(laid.size.h-laid.padding.b-laid.border.b-low, 0)
}

// columnar reports a node laid out as a multi-column container: a block container with
// a column-count or a column-width.
func (n *node) columnar() bool {
	if n.replaced || n.control != noControl || n.role != roleNone || n.st.Display == computed.DisplayNone {
		return false
	}
	c := n.context()
	return c == contextBlock || c == contextLeaf
}

// usedColumns is the used column count and width in a content box of width avail, CSS
// Multi-column's pseudo-algorithm.
func usedColumns(st *computed.Computed, avail, gap float32) (int, float32) {
	count := st.ColumnCount
	if st.ColumnWidth.Kind != computed.Auto {
		fit := max(1, int(math.Floor(float64((avail+gap)/(st.ColumnWidth.Px+gap)))))
		if count == 0 || fit < count {
			count = fit
		}
	}
	count = max(count, 1)
	return count, max(0, (avail+gap)/float32(count)-gap)
}

// columnGap is the used column-gap of a multi-column container: normal is 1em.
func columnGap(st *computed.Computed, avail float32) float32 {
	if st.Gap.Width.Kind == computed.Auto {
		return st.Font.Size
	}
	return max(0, resolveOrZero(st.Gap.Width, or(avail, 0)))
}

// flowStyle is st for laying a multi-column container's content out as one column: the
// same box, sized by the caller alone, whose edges trim the margins as trim says.
func (t *tree) flowStyle(st *computed.Computed, trim computed.MarginTrim) *computed.Computed {
	key := flowKey{st: st, trim: trim}
	if f := t.flowStyles[key]; f != nil {
		return f
	}
	f := st.Clone()
	f.MarginTrim = trim
	f.ColumnCount, f.ColumnWidth = 0, computed.Length{}
	f.Size = computed.Size[computed.Length]{}
	f.MinSize = computed.Size[computed.Length]{}
	f.MaxSize = computed.Size[computed.Length]{Width: computed.Length{Kind: computed.None},
		Height: computed.Length{Kind: computed.None}}
	f.AspectRatio, f.AlignContent = computed.Ratio{}, computed.AlignNormal
	if t.flowStyles == nil {
		t.flowStyles = map[flowKey]*computed.Computed{}
	}
	t.flowStyles[key] = f
	return f
}

// flowKey names the style of a part of a multi-column container of style st.
type flowKey struct {
	st   *computed.Computed
	trim computed.MarginTrim
}

// flow lays n's content out as one column in a border box of width w, or measures the
// width it asks for in avail when w is none. Its edges trim the margins as trim says.
func (t *tree) flow(n *node, in input, w float32, avail space, trim computed.MarginTrim) output {
	st := n.st
	n.st = t.flowStyle(st, trim)
	defer func() { n.st = st }()
	fin := input{
		run:             performLayout,
		sizing:          inherentSize,
		axis:            axisBoth,
		known:           size{w, none},
		knownIsDefinite: bools{true, true},
		parent:          in.parent,
		avail:           spaces{avail, maxContentSpace},
	}
	if !some(w) {
		fin.run, fin.axis = computeSize, axisHorizontal
	}
	if n.context() == contextBlock {
		return t.block(n, fin, nil)
	}
	return t.leaf(n, fin, nil)
}

// columns lays out a multi-column container: its content as one column of the used
// width, cut into columns of one height, balanced unless column-fill or the container's
// height says otherwise; the columns past the used count overflow at its end. Spanners
// cut the content in rows of columns, each balanced, the last filled where it says so.
//
//nolint:funlen // the container's sizes, then its rows and spanners in turn
func (t *tree) columns(n *node, in input) output {
	st := n.st
	ratio := aspectRatio(st)
	padding := edges(st.Padding, in.parent.w)
	border := n.borders()
	gutter := gutterEdges(st, n.ownGutter())
	pbSize := padding.add(border).sum()
	inset := padding.add(border).add(gutter)
	adj := boxSizingAdjustment(st, pbSize)
	minSize := stretched(resolveMinSize(st, in.parent).withAspectRatio(ratio).mAdd(adj), st.MinSize, st, in.parent)
	maxSize := stretched(resolveMaxSize(st, in.parent).withAspectRatio(ratio).mAdd(adj), st.MaxSize, st, in.parent)
	clamped := noSize
	if in.sizing == inherentSize {
		clamped = resolveSize(st.Size, in.parent).withAspectRatio(ratio).mAdd(adj).mClamp(minSize, maxSize)
	}
	minMax := size{definiteMinMax(minSize.w, maxSize.w), definiteMinMax(minSize.h, maxSize.h)}
	styled := in.known.or(minMax).or(clamped).mMax(pbSize)
	if in.run == computeSize && styled.both() {
		return sizeOutput(styled)
	}

	parts := columnParts(n)
	outerW := styled.w
	if !some(outerW) {
		outerW = mMax(mClamp(t.columnsWidth(n, in, inset, parts), minSize.w, maxSize.w), pbSize.w)
	}
	if in.run == computeSize && in.axis == axisHorizontal {
		return sizeOutput(size{outerW, 0})
	}
	content := max(0, outerW-inset.horizontal())
	gap := columnGap(st, content)
	count, width := usedColumns(st, content, gap)

	limit := columnsLimit(styled.h, maxSize.h, inset.vertical())
	cs := &columnSet{top: inset.t, width: width, gap: gap}
	var oof []oofCandidate
	firstBaseline := none
	flowY, y := inset.t, inset.t
	frags := map[*node][]placed{}
	for i, part := range parts {
		w := width
		if part.span {
			w = content
		}
		undo := part.apply(t)
		trim := trimOfPart(st, parts, i)
		inner := t.flowOf(n, part.kids, in, w+inset.horizontal(), def(w), trim)
		off := flowY - inset.t
		for _, k := range part.kids {
			k.unrounded.location.y += off
		}
		oof = append(oof, translateCandidates(inner.oof, point{0, off})...)
		flowH := max(0, inner.size.h-inset.vertical())
		h := flowH
		var starts []float32
		var fill filled
		if !part.span && (part.flows() || len(parts) == 1) {
			units, beside := t.flowUnitsOf(n, part.kids, size{w + inset.horizontal(), inner.size.h}, inset)
			room := none
			if i == len(parts)-1 {
				room = mMax(mSub(limit, y-inset.t), 0)
			}
			switch {
			case !st.ColumnFillAuto || i < len(parts)-1:
				h = mMin(balancedHeight(units, beside, flowY, flowH, count), room)
			case some(room):
				h = filledHeight(room, flowH, some(styled.h))
			}
			fill = fillBeside(units, beside, flowY, h)
			starts = fill.starts
			cs.addLanes(fill.lanes, len(cs.starts))
		}
		part.record(frags)
		undo()
		if k := len(cs.starts); starts != nil {
			for j, start := range starts {
				x := float32(j) * cs.pitch()
				if st.Dir == computed.RTL {
					x = content - width - x
				}
				cs.starts = append(cs.starts, start)
				cs.leads = append(cs.leads, fill.leads[j])
				cs.places = append(cs.places, columnPlace{x: x, top: y, bottom: y + h})
			}
			cs.rows = append(cs.rows, columnRow{first: k, count: len(starts), top: y - inset.t, height: h})
		} else {
			cs.starts = append(cs.starts, flowY)
			cs.leads = append(cs.leads, 0)
			cs.places = append(cs.places, columnPlace{top: y, bottom: y + h, span: part.span})
		}
		if !some(firstBaseline) && some(inner.firstBaseline) {
			at := inner.firstBaseline + off
			firstBaseline = at + cs.shift(cs.at(at)).y
		}
		flowY += flowH
		y += h
	}
	cs.height = y - inset.t
	placeWrappers(n, point{}, frags)

	final := size{outerW, mMax(or(styled.h, mClamp(cs.height+inset.vertical(), minSize.h, maxSize.h)), pbSize.h)}
	if st.AlignContent != computed.AlignNormal {
		free := final.h - inset.vertical() - cs.height
		offset := alignContentOffset(st.AlignContent, free)
		cs.lower(offset)
		oof = translateCandidates(oof, point{0, offset})
		if some(firstBaseline) {
			firstBaseline += offset
		}
	}
	scroll := isScrollContainer(st)
	reach := cs.reach(padding, scroll, content, len(parts) > 1, st.Dir == computed.RTL)
	areaInset := border.add(gutter)
	out := output{
		size:          final,
		overflow:      finalizeOverflow(reach, final.sub(areaInset.sum()), fromEnd(st), scroll),
		firstBaseline: firstBaseline,
		lastBaseline:  none,
		topMargin:     marginFrom(resolveOrZero(st.Margin.Top, in.parent.w)),
		bottomMargin:  marginFrom(resolveOrZero(st.Margin.Bottom, in.parent.w)),
		area:          &oofArea{size: final.sub(areaInset.sum()), offset: point{areaInset.l, areaInset.t}},
	}
	if in.run != performLayout {
		return out
	}
	n.columns = cs
	t.touchFlow(n)
	out.oof = cs.positioned(oof)
	return out
}

// columnPart is a run of a multi-column container's children laid out together: the
// blocks spanning the columns side by side (span), or what is between them, with the
// blocks round a spanner deeper down as the part holds them (views).
type columnPart struct {
	kids  []*node
	span  bool
	views []wrapView
}

// wrapView is a block round a spanner as a part of the flow holds it: the children it
// holds there, with its top edges in its first part (first), its bottom ones in its last.
type wrapView struct {
	n           *node
	kids        []*node
	first, last bool
}

// flows reports a part with something in the flow, which makes a row of columns.
func (p columnPart) flows() bool {
	return slices.ContainsFunc(p.kids, func(k *node) bool {
		return k.st.Display != computed.DisplayNone && !outOfFlow(k.st.Position)
	})
}

// apply has the blocks round a spanner hold what p holds of them, cut at the spanners as
// Chrome slices them: no bottom edges above a spanner, no top ones below. It returns what
// undoes it.
func (p columnPart) apply(t *tree) func() {
	if len(p.views) == 0 {
		return func() {}
	}
	type was struct {
		kids []*node
		st   *computed.Computed
	}
	saved := make([]was, len(p.views))
	for i, v := range p.views {
		saved[i] = was{v.n.kids, v.n.st}
		v.n.kids, v.n.st = v.kids, t.sliced(v.n.st, v.first, v.last)
		v.n.cache.clear()
	}
	return func() {
		for i, v := range p.views {
			v.n.kids, v.n.st = saved[i].kids, saved[i].st
			v.n.cache.clear()
		}
	}
}

// sliced is st without its top margin, border and padding unless first, nor its bottom
// ones unless last.
func (t *tree) sliced(st *computed.Computed, first, last bool) *computed.Computed {
	if first && last {
		return st
	}
	f := st.Clone()
	if !first {
		f.Margin.Top, f.Padding.Top, f.Border.Top = computed.Length{}, computed.Length{}, 0
	}
	if !last {
		f.Margin.Bottom, f.Padding.Bottom, f.Border.Bottom = computed.Length{}, computed.Length{}, 0
	}
	return f
}

// record notes where the blocks round a spanner show in p's flow, laid out, and moves
// what they hold there to its place in the flow.
func (p columnPart) record(frags map[*node][]placed) {
	views := map[*node]bool{}
	for _, v := range p.views {
		views[v.n] = true
	}
	var walk func(w *node, at point)
	walk = func(w *node, at point) {
		l := w.unrounded
		l.location = point{at.x + l.location.x, at.y + l.location.y}
		frags[w] = append(frags[w], l)
		for _, k := range w.kids {
			switch {
			case views[k]:
				walk(k, l.location)
			case k.st.Display != computed.DisplayNone:
				k.unrounded.location.x += l.location.x
				k.unrounded.location.y += l.location.y
			}
		}
	}
	for _, k := range p.kids {
		if views[k] {
			walk(k, point{})
		}
	}
}

// placeWrappers lays each block round a spanner under p out round its parts in the flow,
// frags: from the top of its first to the bottom of its last, at its first's left, with
// its first's top edges and its last's bottom ones, what it holds placed from it.
func placeWrappers(p *node, at point, frags map[*node][]placed) {
	for _, w := range p.kids {
		fs, ok := frags[w]
		if !ok {
			continue
		}
		first, last := fs[0], fs[len(fs)-1]
		abs := first.location
		l := last
		l.location = point{abs.x - at.x, abs.y - at.y}
		l.size = size{first.size.w, last.location.y + last.size.h - abs.y}
		l.overflow = newOverflowRect(rect{r: l.size.w, b: l.size.h}, [2]bool{})
		l.padding.t, l.border.t, l.margin.t = first.padding.t, first.border.t, first.margin.t
		w.unrounded = l
		for _, k := range w.kids {
			if _, wraps := frags[k]; !wraps && k.st.Display != computed.DisplayNone {
				k.unrounded.location.x -= abs.x
				k.unrounded.location.y -= abs.y
			}
		}
		placeWrappers(w, abs, frags)
	}
}

// spans reports a child of a multi-column container spanning its columns: a block-level
// box in the flow with column-span: all.
func spans(k *node) bool {
	st := k.st
	return st.ColumnSpanAll && st.Float == computed.FloatNone && !outOfFlow(st.Position) &&
		(st.Display == computed.Block || st.Display == computed.FlexDisplay || st.Display == computed.GridDisplay)
}

// wrapsSpanner reports a block holding a spanner (column-span: all) a multi-column
// container's spanner cuts, as Chrome: one that starts no formatting context, nor
// positions any box.
func wrapsSpanner(k *node) bool {
	st := k.st
	if st.Display != computed.Block || k.role != roleNone || k.context() != contextBlock || st.KeepsFloats() ||
		st.Position != computed.Static || st.Float != computed.FloatNone || st.ColumnSpanAll {
		return false
	}
	positions := slices.ContainsFunc(k.kids, func(c *node) bool {
		return outOfFlow(c.st.Position) && c.st.Display != computed.DisplayNone
	})
	return !positions && slices.ContainsFunc(k.kids, func(c *node) bool { return spans(c) || wrapsSpanner(c) })
}

// partsWalk cuts a multi-column container's children at its spanners, those deeper down
// included: open are the blocks round a spanner the walk is in, outermost first, resume
// set after a spanner until the part after it starts.
type partsWalk struct {
	parts  []columnPart
	open   []*node
	resume bool
}

// columnParts cuts n's children at its spanners, every part in the flow's order; without
// a spanner the one part is all of them. A part with nothing in the flow between two
// spanners goes with the spanners after it, so their margins collapse.
func columnParts(n *node) []columnPart {
	w := &partsWalk{parts: []columnPart{{}}}
	w.walk(n.kids)
	var parts []columnPart
	for i, p := range w.parts {
		if last := len(parts) - 1; last >= 0 && parts[last].span && !p.span && !p.flows() &&
			i+1 < len(w.parts) && w.parts[i+1].span {
			parts[last].kids = append(parts[last].kids, p.kids...)
			continue
		}
		if last := len(parts) - 1; last >= 0 && parts[last].span && p.span {
			parts[last].kids = append(parts[last].kids, p.kids...)
			continue
		}
		parts = append(parts, p)
	}
	return parts
}

func (w *partsWalk) walk(kids []*node) {
	for _, k := range kids {
		switch {
		case spans(k):
			w.span(k)
		case wrapsSpanner(k):
			w.add(k)
			p := w.part()
			p.views = append(p.views, wrapView{n: k, first: true})
			w.open = append(w.open, k)
			w.walk(k.kids)
			w.view(k).last = true
			w.open = w.open[:len(w.open)-1]
		default:
			w.add(k)
		}
	}
}

// part is the part the walk adds to, the part after a spanner started with the blocks
// still open round it.
func (w *partsWalk) part() *columnPart {
	if w.resume {
		w.resume = false
		w.parts = append(w.parts, columnPart{})
		p := &w.parts[len(w.parts)-1]
		for i, o := range w.open {
			if i == 0 {
				p.kids = append(p.kids, o)
			} else {
				v := &p.views[len(p.views)-1]
				v.kids = append(v.kids, o)
			}
			p.views = append(p.views, wrapView{n: o})
		}
	}
	return &w.parts[len(w.parts)-1]
}

// view is the view of the open block o in the part the walk adds to.
func (w *partsWalk) view(o *node) *wrapView {
	p := w.part()
	for i := range p.views {
		if p.views[i].n == o {
			return &p.views[i]
		}
	}
	panic("layout: no view of an open block round a spanner")
}

func (w *partsWalk) add(k *node) {
	if len(w.open) == 0 {
		p := w.part()
		p.kids = append(p.kids, k)
		return
	}
	v := w.view(w.open[len(w.open)-1])
	v.kids = append(v.kids, k)
}

func (w *partsWalk) span(k *node) {
	if !w.resume {
		if p := &w.parts[len(w.parts)-1]; len(p.kids) == 0 {
			// nothing before it
			w.parts = w.parts[:len(w.parts)-1]
		}
	}
	w.parts = append(w.parts, columnPart{kids: []*node{k}, span: true})
	w.resume = true
}

// flowOf is flow with n holding kids alone.
func (t *tree) flowOf(
	n *node,
	kids []*node,
	in input,
	w float32,
	avail space,
	trim computed.MarginTrim,
) output {
	all := n.kids
	n.kids = kids
	defer func() { n.kids = all }()
	return t.flow(n, in, w, avail, trim)
}

// flowUnitsOf is flowUnits with n holding kids alone.
func (t *tree) flowUnitsOf(n *node, kids []*node, s size, inset rect) ([]flowUnit, []lane) {
	all := n.kids
	n.kids = kids
	defer func() { n.kids = all }()
	return t.flowUnits(n, s, inset)
}

// columnsLimit is the height a container's own height, else its max-height, leaves its
// columns: none without either.
func columnsLimit(height, maxHeight, inset float32) float32 {
	limit := mSub(height, inset)
	if !some(limit) {
		limit = mSub(maxHeight, inset)
	}
	return mMax(limit, 0)
}

// filledHeight is the height of columns filled one after the other under limit: the
// flow's when it is shorter, unless the container's own height is fixed.
func filledHeight(limit, flowH float32, fixed bool) float32 {
	if fixed {
		return limit
	}
	return fmin(limit, flowH)
}

// reach is how far the columns go from the padding box's corner, right and down, or left
// and down under rtl, the spanners as wide as the content box when there are some
// (spanned), the padding after them counted where the container scrolls.
func (c *columnSet) reach(padding rect, scroll bool, content float32, spanned, rtl bool) rect {
	reach := rect{l: padding.l, r: padding.l, b: padding.t + c.height}
	if spanned || rtl {
		reach.r += content
	}
	for _, row := range c.rows {
		w := float32(row.count)*c.pitch() - c.gap
		if rtl {
			reach.l = fmin(reach.l, padding.l+content-w)
		} else {
			reach.r = fmax(reach.r, padding.l+w)
		}
	}
	if scroll {
		reach.l -= padding.l
		reach.r += padding.r
		reach.b += padding.b
	}
	return reach
}

// positioned are the flow's positioned boxes where the columns put them: one with no
// inset of its own starts where the flow shows its place, its line's column, or between
// blocks the column of what comes before it.
func (c *columnSet) positioned(flow []oofCandidate) []oofCandidate {
	out := make([]oofCandidate, len(flow))
	for i, o := range flow {
		k := c.at(o.y.area.start)
		if !o.inline {
			k = c.last(0, o.y.area.start)
		}
		by := c.shift(k)
		o.x.area.start += by.x
		o.x.area.end += by.x
		o.y.area.start += by.y
		o.y.area.end += by.y
		out[i] = o
	}
	return out
}

// columnsWidth is the border box's width a multi-column container asks for when nothing
// gives it one: its columns as wide as the content asks, or as column-width when wider,
// and its spanners as wide as they ask, no wider than the room when there is some.
func (t *tree) columnsWidth(n *node, in input, inset rect, parts []columnPart) float32 {
	st := n.st
	avail := in.avail.w
	measure := maxContentSpace
	if avail.kind == minContent {
		measure = minContentSpace
	}
	var spanners []*node
	var column float32
	for _, p := range parts {
		if p.span {
			spanners = append(spanners, p.kids...)
			continue
		}
		undo := p.apply(t)
		column = max(column, t.flowOf(n, p.kids, in, none, measure, 0).size.w-inset.horizontal())
		undo()
	}
	if st.ColumnWidth.Kind != computed.Auto {
		column = max(column, st.ColumnWidth.Px)
	}
	count := float32(max(st.ColumnCount, 1))
	w := count*column + (count-1)*columnGap(st, none) + inset.horizontal()
	if len(spanners) > 0 {
		w = max(w, t.flowOf(n, spanners, in, none, measure, 0).size.w)
	}
	if avail.kind == definite {
		w = fmin(w, fmax(avail.v, column+inset.horizontal()))
	}
	return w
}

// touchFlow marks the boxes columns may cut, under n, as laid out in this layout: a
// retained layout writes their text and children again, where the columns now put them.
func (t *tree) touchFlow(n *node) {
	for _, k := range n.kids {
		k.performed = t.gen
		if breaksInside(k) {
			t.touchFlow(k)
			t.touchPositioned(k)
		}
	}
}

// touchPositioned is touchFlow for the positioned boxes n cuts with the flow.
func (t *tree) touchPositioned(n *node) {
	for _, h := range n.hoisted {
		if h.st.Position == computed.Absolute {
			h.performed = t.gen
			if cuttable(h) {
				t.touchFlow(h)
				t.touchPositioned(h)
			}
		}
	}
}

// breaksInside reports a box columns may cut: a block container in the flow, a float too, that holds
// blocks or lines, a flex container between its lines and inside its items, a table or
// a row group between its rows. The others go into one column whole, as Chrome keeps
// monolithic boxes, every form control of HTML but a fieldset among them; so do a row, a grid
// container and a nested multi-column container, which Chrome would cut.
func breaksInside(n *node) bool { return !outOfFlow(n.st.Position) && cuttable(n) }

// cuttable is breaksInside whatever n's position: an absolutely positioned box whose
// containing block is in the flow is cut with it.
func cuttable(n *node) bool {
	st := n.st
	if n.atomic || n.replaced || n.control != noControl || n.keptWhole() ||
		st.Display != computed.Block && st.Display != computed.FlexDisplay && st.Display != computed.GridDisplay ||
		st.BreakInsideAvoid && !forcesBreak(n) || st.Multicol() || isScrollContainer(st) {
		return false
	}
	switch c := n.context(); n.role {
	case roleTable:
		return c == contextTable
	case roleGroup, roleCaption:
		return true
	case roleNone:
		return c == contextBlock || c == contextLeaf || c == contextFlex || c == contextGrid
	case roleRow:
		return c == contextBlock
	case roleColumn, roleColumnGroup:
	}
	return false
}

// trailingSpacing is the border-spacing below a table's last row, which Chrome cuts at the
// end of the column holding the last part of a table columns cut, and balances the columns
// without: 0 for any other box, a table collapsing its
// borders, and one with a caption below.
func trailingSpacing(n *node) float32 {
	st := n.st
	if n.role != roleTable || st.BorderCollapse || slices.ContainsFunc(n.captions(), func(c *node) bool {
		return c.st.CaptionSide == computed.CaptionBottom
	}) {
		return 0
	}
	return st.BorderSpacing[1]
}

// forcesBreak reports a box holding a block that forces a column break before or after
// it: break-inside: avoid gives way to it, as Chrome's.
func forcesBreak(n *node) bool {
	for _, k := range n.kids {
		st := k.st
		if st.Display == computed.DisplayNone || outOfFlow(st.Position) {
			continue
		}
		if st.BreakBefore == computed.BreakColumn || st.BreakAfter == computed.BreakColumn || forcesBreak(k) {
			return true
		}
	}
	return false
}

// relativeShift is how far position: relative moves n from its place in the flow.
func relativeShift(n *node) point {
	st := n.st
	if st.Position != computed.Relative {
		return point{}
	}
	w := none
	switch p := n.parent; {
	case p == nil:
	case p.columns != nil:
		w = p.columns.width
	default:
		w = p.unrounded.size.w - p.unrounded.padding.horizontal() - p.unrounded.border.horizontal()
	}
	l, r := resolve(st.Inset.Left, w), resolve(st.Inset.Right, w)
	tp, b := resolve(st.Inset.Top, none), resolve(st.Inset.Bottom, none)
	dir := st.Dir
	if n.parent != nil {
		dir = n.parent.st.Dir
	}
	return point{relativeX(l, r, dir), or(tp, or(-b, 0))}
}

// Appeals of a break, Chrome's: one that breaks no rule, one leaving fewer lines than
// orphans or widows ask, one where break-before, break-after says avoid.
const (
	appealAvoid int8 = iota + 1
	appealLines
	appealPerfect
)

// flowUnit is a stretch of the flow columns never cut, or one of empty room they cut
// anywhere (space): a line, a monolithic box, the edges of a block with what they hold,
// or boxes side by side (lanes), which columns cut each where its own content allows.
type flowUnit struct {
	top, bottom float32
	// space is empty room, room that below the content of a box side by side with others,
	// which it may be stretched to and which ends with the lowest of them, stretch when it
	// is a flex or grid item's stretched to the others' content: columns never start for it.
	space, room, stretch bool
	// whole marks room that is cut only from where a column starts with it: where it does not
	// fit, it goes to the next, and balanced columns do not grow for it.
	whole bool
	// forced starts a column before the unit, keep being the margin kept above it then;
	// appeal is that of a break before it, a later line's worked out as columns fill;
	// breaks marks boxes side by side one of which forces a break inside.
	forced, breaks bool
	keep           float32
	appeal         int8
	// para is the block whose line the unit is (0 for none), line its index among
	// lines, with the block's orphans and widows.
	para, line, lines int
	orphans, widows   int
	// pushed marks its block's first line where a float pushed it down: columns start with
	// it where it does not fit, but do not come back to it from a later line, as in Chrome.
	pushed bool
	lanes  []lane
	// apart marks a box whose own height, its bottom's place, does not depend on where
	// columns break its content, the one lane: what follows starts after the box, beside
	// what is left of the content.
	apart bool
	// lead and tail are what text-box-trim takes off a line's top when it starts a
	// column, and off its bottom when it ends one.
	lead, tail float32
	// head is how much of it is the top edges of the boxes it starts, and edges the bottom
	// edges of those it ends: no column ends in them.
	head, edges float32
	// seams are where those edges meet, in the flow: a unit taller than a column is cut there.
	seams []float32
}

// lane is one of boxes side by side in the flow, a flex or grid row's item, a row's cell
// or a line of a column flex container, whose items come one after the other: the boxes,
// the units of their flow and the lowest border box's bottom.
type lane struct {
	boxes  []*node
	units  []flowUnit
	bottom float32
	// line marks the items of a column flex container, which nothing stretches down.
	line bool
	// beside are the positioned boxes in a box laid apart.
	beside []lane
}

type unitWalk struct {
	t *tree
	// root is the multi-column container, whose positioned boxes columns never cut.
	root  *node
	units []flowUnit
	// top is the edge the next unit starts at, a block's border top above its first
	// content, and pending the strongest break-before or break-after since the last unit.
	top float32
	// seams are where the top edges since then meet, those of boxes that start one another.
	seams   []float32
	pending computed.Break
	keep    float32
	paras   int
	sorted  bool
	// sides counts the boxes side by side walked into, whose lines no column trims.
	sides int
	// positioned are the positioned boxes beside the flow, walked apart: columns cut each
	// where its own content allows, as Chrome, once the flow has set their height.
	positioned []lane
	// item is set for the walk of a flex or grid row's item, itself a lane.
	item bool
}

func (w *unitWalk) emit(u flowUnit) {
	w.crown(&u)
	u.appeal = appealPerfect
	switch w.pending {
	case computed.BreakColumn:
		u.forced, u.keep = true, w.keep
	case computed.BreakAvoid:
		u.appeal = appealAvoid
	case computed.BreakAuto:
	}
	w.pending, w.keep = computed.BreakAuto, 0
	w.add(u)
}

// crown gives u the top edges of the boxes it is the first content of.
func (w *unitWalk) crown(u *flowUnit) {
	if !some(w.top) {
		return
	}
	if over := u.top - w.top; over > 0 {
		u.seams = append(u.seams, w.seams...)
		u.seams = append(u.seams, u.top)
		u.top = w.top
		u.head += over
	}
	w.top, w.seams = none, w.seams[:0]
}

func (w *unitWalk) add(u flowUnit) {
	if len(w.units) > 0 && u.top < w.units[len(w.units)-1].top {
		w.sorted = false
	}
	w.units = append(w.units, u)
}

func (w *unitWalk) ask(b computed.Break) {
	if b > w.pending {
		w.pending = b
	}
}

// flowUnits are the units of n's flow, in its border box of size s with inset, and the
// positioned boxes beside it, each with its own.
func (t *tree) flowUnits(n *node, s size, inset rect) ([]flowUnit, []lane) {
	w := &unitWalk{t: t, root: n, top: none, sorted: true}
	w.content(n, 0, s, inset)
	return w.settle(), w.positioned
}

// settle is what w walked, in the flow's order: a box laid apart that another lies beside,
// such as a float, is cut with the flow again.
func (w *unitWalk) settle() []flowUnit {
	units := w.units
	for i, u := range units {
		beside := func(o flowUnit) bool {
			return !o.space && o.top < u.bottom-columnEpsilon && o.bottom > u.top+columnEpsilon
		}
		if u.apart && (slices.ContainsFunc(units[:i], beside) || slices.ContainsFunc(units[i+1:], beside)) {
			units = w.together(units)
			break
		}
	}

	return settled(units, w.sorted)
}

// together is units with those of each box laid apart in its place.
func (w *unitWalk) together(units []flowUnit) []flowUnit {
	var out []flowUnit
	for _, u := range units {
		if !u.apart {
			out = append(out, u)
			continue
		}
		w.sorted = false
		w.positioned = append(w.positioned, u.lanes[0].beside...)
		out = append(out, w.together(u.lanes[0].units)...)
	}

	return out
}

// settled puts units in the flow's order and makes those that overlap one: a float and the
// lines beside it can't be cut apart. Empty room, as an empty float's, is cut round the
// content beside it instead, which takes what of the room it overlaps.
func settled(units []flowUnit, sorted bool) []flowUnit {
	if !sorted {
		slices.SortStableFunc(units, func(a, b flowUnit) int { return cmp.Compare(a.top, b.top) })
	}
	var rooms []flowUnit
	content := units[:0]
	for _, u := range units {
		if u.space && !u.forced && len(u.lanes) == 0 {
			rooms = append(rooms, u)
			continue
		}
		content = append(content, u)
	}
	content = overlapped(content)
	if len(rooms) == 0 {
		return content
	}
	out := slices.Clone(content)
	for _, r := range rooms {
		for _, c := range content {
			if c.bottom <= r.top+columnEpsilon || c.top >= r.bottom-columnEpsilon {
				continue
			}
			if c.top > r.top+columnEpsilon {
				piece := r
				piece.bottom, piece.edges = c.top, 0
				out = append(out, piece)
			}
			r.top, r.head = c.bottom, 0
		}
		if r.bottom > r.top+columnEpsilon {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b flowUnit) int { return cmp.Compare(a.top, b.top) })
	return overlapped(out)
}

// overlapped makes the units of sorted units that overlap one.
func overlapped(units []flowUnit) []flowUnit {
	out := units[:0]
	for _, u := range units {
		if last := len(out) - 1; last >= 0 && u.top < out[last].bottom-columnEpsilon && !u.forced {
			p := &out[last]
			p.merge(u)
			p.space = p.space && u.space
			p.lanes = nil
			continue
		}
		out = append(out, u)
	}
	return out
}

// content walks what n holds, its border box at y in the flow, and the boxes it
// positions, which columns cut with that flow.
func (w *unitWalk) content(n *node, y float32, s size, inset rect) {
	if c := n.inline; c != nil {
		w.paras++
		ls := tallLines(c.shownLines(s.w - inset.horizontal()))
		at := y + w.t.textTop(n, ls, inset.t, s.h-inset.vertical())
		for i, l := range ls {
			lh, lb := w.t.lineBox(c, l)
			if l.push > columnEpsilon {
				// the room beside the float that pushed the line down is cut as the float is
				w.emit(flowUnit{
					top:    at,
					bottom: at + l.push,
					space:  true,
				})
			}
			at += l.push
			lead, tail := w.trims(c, lh, lb)
			w.emit(flowUnit{
				top:     at,
				bottom:  at + lh,
				para:    w.paras,
				line:    i,
				lines:   len(ls),
				orphans: n.st.Orphans,
				widows:  n.st.Widows,
				lead:    lead,
				tail:    tail,
				pushed:  i == 0 && l.push > columnEpsilon,
			})
			at += lh
		}
	} else {
		kids := slices.DeleteFunc(slices.Clone(n.kids), func(k *node) bool {
			return k.st.Display == computed.DisplayNone || outOfFlow(k.st.Position) || k.role == roleColumn ||
				k.role == roleColumnGroup
		})
		if n.role == roleTable {
			// a caption at the bottom comes after the rows in the flow
			slices.SortStableFunc(kids, func(a, b *node) int {
				return cmp.Compare(a.unrounded.location.y, b.unrounded.location.y)
			})
		}
		switch c := n.context(); {
		case c == contextFlex && flexDir(n.st.Flex.Direction).isColumn():
			w.side(flexLines(kids), y, true)
		case n.role == roleRow || c == contextFlex || c == contextGrid:
			w.side(alone(kids), y, false)
		default:
			for _, k := range kids {
				w.kid(k, y)
			}
		}
	}
	if n == w.root {
		return
	}
	for _, h := range n.hoisted {
		switch {
		case h.st.Position != computed.Absolute || h.st.Display == computed.DisplayNone:
		case w.sides > 0:
			w.box(h, y)
		default:
			w.beside(h, y)
		}
	}
}

// beside walks h, a positioned box whose containing block's border box is at y in the
// flow, apart from the flow, as a lane of its own.
func (w *unitWalk) beside(h *node, y float32) {
	held, pending, keep, outer, sorted := w.top, w.pending, w.keep, w.units, w.sorted
	w.units, w.sorted, w.top, w.pending, w.keep = nil, true, none, computed.BreakAuto, 0
	w.box(h, y)
	units := w.settle()
	w.top, w.pending, w.keep, w.units, w.sorted = held, pending, keep, outer, sorted
	if len(units) > 0 {
		l := h.unrounded
		w.positioned = append(w.positioned, lane{
			boxes:  []*node{h},
			units:  units,
			bottom: y + l.location.y + l.size.h,
		})
	}
}

// trims are what the multi-column container's text-box-trim takes off a line of c, lh
// high with its baseline lb down, where it starts a column and where it ends one: Chrome
// trims each column's first and last lines, not those of boxes side by side.
func (w *unitWalk) trims(c *inlineContent, lh, lb float32) (float32, float32) {
	trim, e := w.root.st.TextBoxTrim, w.root.st.TextBoxEdge
	if trim == computed.TrimNone || w.sides > 0 {
		return 0, 0
	}
	m := w.t.metricsOf(c, c.owner.st)
	var lead, tail float32
	if trim == computed.TrimStart || trim == computed.TrimBoth {
		lead = lb - overEdge(m, e)
	}
	if trim == computed.TrimEnd || trim == computed.TrimBoth {
		tail = lh - lb - underEdge(m, e)
	}
	return lead, tail
}

// kid walks k, a child in the flow whose parent's border box is at y, with the breaks
// asked before and after it.
func (w *unitWalk) kid(k *node, y float32) {
	st := k.st
	w.ask(st.BreakBefore)
	if w.pending == computed.BreakColumn {
		w.keep = fmax(k.unrounded.margin.t, 0)
	}
	w.box(k, y)
	w.ask(st.BreakAfter)
}

// walked is a child walked apart: its lane, the break it asks after it and the margin a
// forced break before it keeps.
type walked struct {
	lane
	after    computed.Break
	keep, at float32
}

// alone is a group for each of kids.
func alone(kids []*node) [][]*node {
	groups := make([][]*node, len(kids))
	for i := range kids {
		groups[i] = kids[i : i+1]
	}

	return groups
}

// flexLines groups the items of a column flex container by line, down the flow: an item
// that isn't past the one before it, whichever way they go, starts a line.
func flexLines(items []*node) [][]*node {
	var lines [][]*node
	var line []*node
	up := false
	for _, k := range items {
		if len(line) > 0 {
			last := line[len(line)-1].unrounded
			at := k.unrounded
			below := at.location.y >= last.location.y+last.size.h-columnEpsilon
			above := at.location.y+at.size.h <= last.location.y+columnEpsilon && !below
			if len(line) == 1 {
				up = above && flexDir(k.parent.st.Flex.Direction).isReverse()
			}
			if up && !above || !up && !below {
				lines = append(lines, line)
				line = nil
			}
		}
		line = append(line, k)
	}
	if len(line) > 0 {
		lines = append(lines, line)
	}

	for _, l := range lines {
		slices.SortStableFunc(l, func(a, b *node) int {
			return cmp.Compare(a.unrounded.location.y, b.unrounded.location.y)
		})
	}

	return lines
}

// side walks groups of children of a box that may lay them side by side, whose border box
// is at y in the flow: each group apart, as a lane, then those whose units overlap as one
// unit, the others one after the other. The groups are the lines of a column flex
// container (lines), else one child each.
func (w *unitWalk) side(groups [][]*node, y float32, lines bool) {
	held, pending, keep, outer, sorted := w.top, w.pending, w.keep, w.units, w.sorted
	ws := make([]walked, 0, len(groups))
	w.sides++
	for _, boxes := range groups {
		w.units, w.sorted, w.top, w.pending, w.keep = nil, true, none, computed.BreakAuto, 0
		at, bottom := none, negInf
		for _, k := range boxes {
			w.item = !lines
			w.kid(k, y)
			top := y + k.unrounded.location.y - relativeShift(k).y
			at = fmin(or(at, top), top)
			bottom = fmax(bottom, top+k.unrounded.size.h)
		}
		units := w.settle()
		if n := len(units); n > 0 {
			at = units[0].top
			units[n-1].room = !lines && n > 1 && units[n-1].space
		}
		ws = append(ws, walked{
			lane: lane{
				boxes:  boxes,
				units:  units,
				bottom: bottom,
				line:   lines,
			},
			after: w.pending,
			keep:  fmax(boxes[0].unrounded.margin.t, 0),
			at:    at,
		})
	}
	w.sides--
	w.top, w.pending, w.keep, w.units, w.sorted = held, pending, keep, outer, sorted
	if !lines && len(groups) > 0 && groups[0][0].parent.role != roleRow {
		stretch(ws)
	}
	slices.SortStableFunc(ws, func(a, b walked) int { return cmp.Compare(a.at, b.at) })
	for i := 0; i < len(ws); {
		if len(ws[i].units) == 0 {
			w.ask(ws[i].after)
			i++
			continue
		}
		j, low := i+1, ws[i].units[len(ws[i].units)-1].bottom
		for ; j < len(ws) && (len(ws[j].units) == 0 || ws[j].units[0].top < low-columnEpsilon); j++ {
			if u := ws[j].units; len(u) > 0 {
				low = fmax(low, u[len(u)-1].bottom)
			}
		}
		var lanes []lane
		after := computed.BreakAuto
		for _, s := range ws[i:j] {
			if len(s.units) > 0 {
				lanes = append(lanes, s.lane)
			}
			after = max(after, s.after)
		}
		if len(lanes) == 1 {
			w.splice(lanes[0].units, ws[i].keep)
		} else {
			breaks := slices.ContainsFunc(lanes, func(l lane) bool { return forcedIn(l.units) })
			w.emit(flowUnit{top: lanes[0].units[0].top, bottom: low, lanes: lanes, breaks: breaks})
		}
		w.ask(after)
		i = j
	}
}

// forcedIn reports units that force a break between them or inside boxes side by side.
func forcedIn(units []flowUnit) bool {
	for i, u := range units {
		if u.forced && i > 0 || u.breaks {
			return true
		}
	}
	return false
}

// stretch marks the room below the content of the flex or grid items in ws that ends no
// lower than the content of another: the item is stretched to it.
func stretch(ws []walked) {
	ends := make([]float32, len(ws))
	for i, s := range ws {
		ends[i] = negInf
		if n := len(s.units); n > 0 {
			ends[i] = s.units[n-1].bottom
			if s.units[n-1].room {
				ends[i] = s.units[n-2].bottom
			}
		}
	}
	for i, s := range ws {
		n := len(s.units)
		if n == 0 || !s.units[n-1].room {
			continue
		}
		for j, e := range ends {
			if j != i && s.units[n-1].bottom <= e+columnEpsilon {
				// its bottom edges end its content, in whichever column that ends
				l := s.boxes[0].unrounded
				edges := l.padding.b + l.border.b
				s.units[n-2].bottom += edges
				if !s.units[n-2].space {
					s.units[n-2].edges += edges
				}
				s.units[n-1].top += edges
				s.units[n-1].stretch = true
				break
			}
		}
	}
}

// splice puts units, walked apart, in the flow: the first takes the edge above it and the
// break asked before it, a forced one keeping margin.
func (w *unitWalk) splice(units []flowUnit, margin float32) {
	u := &units[0]
	w.crown(u)
	switch w.pending {
	case computed.BreakColumn:
		if !u.forced {
			u.forced, u.keep = true, margin
		}
	case computed.BreakAvoid:
		u.appeal = min(u.appeal, appealAvoid)
	case computed.BreakAuto:
	}
	w.pending, w.keep = computed.BreakAuto, 0
	for _, u := range units {
		w.add(u)
	}
}

// box walks k, a box whose parent's border box is at y in the flow: one unit when
// columns never cut it, else what it holds between its edges.
func (w *unitWalk) box(k *node, y float32) {
	l := k.unrounded
	top := y + l.location.y - relativeShift(k).y
	bottom := top + l.size.h
	item := w.item
	w.item = false
	if !cuttable(k) {
		if l.size.h > 0 {
			w.emit(flowUnit{top: top, bottom: bottom})
		}
		return
	}
	held := some(w.top)
	switch {
	case !held:
		w.top, w.seams = top, w.seams[:0]
	case top > w.top:
		w.seams = append(w.seams, top)
	}
	before, positioned := len(w.units), len(w.positioned)
	w.content(k, top, l.size, l.padding.add(l.border))
	if k.st.BreakInsideAvoid {
		w.join(before)
	}
	if len(w.units) == before {
		if !held {
			w.top = none
		}
		if l.size.h > 0 {
			w.emit(flowUnit{
				top:    top,
				bottom: bottom,
				space:  true,
				head:   l.padding.t + l.border.t,
				edges:  l.padding.b + l.border.b,
				seams:  ownSeams(top, bottom, l.padding.add(l.border)),
			})
		}
		return
	}
	first := &w.units[before]
	switch {
	case k.context() == contextGrid:
		// Chrome cuts a grid's own top edges
		first.head = fmin(first.head, top-first.top)
	case lowersItems(k):
		first.head = fmin(first.head, top+l.padding.t+l.border.t-first.top)
	case captionedAlone(k):
		w.partCaption(k, top, before)
	}
	// Positioned boxes lie beside the rest: the lowest unit ends the content.
	low := len(w.units) - 1
	for j := before; j < len(w.units); j++ {
		if w.units[j].bottom > w.units[low].bottom {
			low = j
		}
	}
	if end := w.units[low].bottom; !item && w.apart(k, end-bottom) {
		w.lay(k, before, positioned, bottom, end)
		return
	}
	bottom -= trailingSpacing(k)
	edges := l.padding.b + l.border.b
	if end := w.units[low].bottom; bottom-end > edges+heldMargin(k)+columnEpsilon {
		w.emit(flowUnit{top: end, bottom: bottom, space: true})
	} else {
		if bottom > end+columnEpsilon {
			// the box's edges below its last line end the column there
			w.units[low].tail = 0
		}
		w.units[low].bottom = fmax(end, bottom)
		if over := w.units[low].bottom - end; over > 0 {
			w.units[low].edges += over
			w.units[low].seams = append(w.units[low].seams, fmax(end, bottom-edges))
		}
	}
}

// ownSeams are where the edges of an empty box from top to bottom in the flow meet its room.
func ownSeams(top, bottom float32, edges rect) []float32 {
	if edges.vertical() <= 0 {
		return nil
	}

	return []float32{top + edges.t, bottom - edges.b}
}

// lowersItems reports a flex container whose items start below its top edges and their margins,
// as justify-content and align-items put them: columns end in that room.
func lowersItems(k *node) bool {
	if k.context() != contextFlex {
		return false
	}

	above := k.unrounded.padding.t + k.unrounded.border.t
	room := none
	for _, c := range k.kids {
		if c.st.Display == computed.DisplayNone || outOfFlow(c.st.Position) {
			continue
		}

		over := c.unrounded.location.y - c.unrounded.margin.t - above
		room = fmin(or(room, over), over)
	}

	return some(room) && room > columnEpsilon
}

// partCaption parts the unit at place first, the first of the table k at top in the flow, in two: the
// room above its caption, and the caption.
func (w *unitWalk) partCaption(k *node, top float32, first int) {
	caption := &w.units[first]
	below := none
	for _, c := range k.kids {
		y := top + c.unrounded.location.y
		below = fmin(or(below, y), y)
	}

	room := flowUnit{
		top:    caption.top,
		bottom: below,
		space:  true,
		whole:  true,
		forced: caption.forced,
		keep:   caption.keep,
		appeal: caption.appeal,
		head:   fmin(caption.head, top+k.unrounded.padding.t+k.unrounded.border.t-caption.top),
	}
	for _, y := range caption.seams {
		if y < below-columnEpsilon {
			room.seams = append(room.seams, y)
		}
	}

	caption.top = below
	caption.head = 0
	caption.seams = slices.DeleteFunc(slices.Clone(caption.seams), func(y float32) bool {
		return y <= below+columnEpsilon
	})
	caption.forced, caption.keep, caption.appeal = false, 0, appealPerfect
	w.units = slices.Insert(w.units, first, room)
}

// captionedAlone reports a table of a height that holds no row, its captions at its bottom.
func captionedAlone(k *node) bool {
	if k.role != roleTable || len(k.kids) == 0 {
		return false
	}

	above := k.unrounded.padding.t + k.unrounded.border.t
	return !slices.ContainsFunc(k.kids, func(c *node) bool {
		return c.role != roleCaption || c.unrounded.location.y <= above+columnEpsilon
	})
}

// heldMargin is the margin below the last block in k that k's bottom edges keep in it, where
// columns end no more than in those edges.
func heldMargin(k *node) float32 {
	if k.context() != contextBlock || k.unrounded.padding.b+k.unrounded.border.b <= 0 {
		return 0
	}
	for _, c := range slices.Backward(k.kids) {
		if c.st.Display == computed.DisplayNone || outOfFlow(c.st.Position) || c.st.Float != computed.FloatNone {
			continue
		}

		return fmax(c.unrounded.margin.b, 0)
	}

	return 0
}

// apart reports that the bottom of k, a box columns cut, does not move with what breaks
// inside it: its height is given, or its content goes over past its bottom.
func (w *unitWalk) apart(k *node, over float32) bool {
	if k.role != roleNone || wrapsSpanner(k) || outOfFlow(k.st.Position) || w.root.st.TextBoxTrim != computed.TrimNone {
		return false
	}
	if letsFloatsOut(k) {
		return false
	}
	basis := size{k.parent.unrounded.size.w, none}
	height := resolveSize(k.st.Size, basis).h

	return some(height) || over > columnEpsilon && k.st.TextBoxTrim == computed.TrimNone
}

// letsFloatsOut reports a box in the flow with floats what follows it may have to clear.
func letsFloatsOut(k *node) bool {
	if k.context() != contextBlock && k.context() != contextLeaf || k.st.KeepsFloats() {
		return false
	}

	return slices.ContainsFunc(k.kids, func(c *node) bool {
		if c.st.Display == computed.DisplayNone || outOfFlow(c.st.Position) {
			return false
		}

		return c.st.Float != computed.FloatNone || letsFloatsOut(c)
	})
}

// lay makes the units from the first on, those of k, one laid apart: k ends at bottom and
// its content at end, and the positioned boxes it holds are those from positioned on.
func (w *unitWalk) lay(k *node, first, positioned int, bottom, end float32) {
	outer := w.units[:first:first]
	sorted := w.sorted
	w.units = slices.Clone(w.units[first:])
	units := w.settle()
	l := k.unrounded
	// columns cut the bottom edges its content goes over
	below := fmax(fmin(l.padding.b+l.border.b, bottom-end), 0)
	if bottom > end+columnEpsilon {
		rest := flowUnit{
			top:    end,
			bottom: bottom,
			space:  true,
			appeal: appealPerfect,
		}
		if below > 0 {
			rest.edges = below
			rest.seams = []float32{bottom - below}
		}
		units = append(units, rest)
	}
	beside := slices.Clone(w.positioned[positioned:])
	w.positioned = w.positioned[:positioned]
	w.units, w.sorted = outer, sorted

	head := units[0]
	w.add(flowUnit{
		head:   head.head,
		edges:  below,
		top:    head.top,
		bottom: bottom,
		forced: head.forced,
		keep:   head.keep,
		appeal: head.appeal,
		breaks: forcedIn(units) || end > bottom+columnEpsilon || len(beside) > 0,
		apart:  true,
		lanes: []lane{{
			boxes:  []*node{k},
			units:  units,
			bottom: bottom,
			beside: beside,
		}},
	})
}

// join makes the units from the first on one, but where a break is forced: those of a
// box with break-inside: avoid.
func (w *unitWalk) join(first int) {
	out := w.units[:first:first]
	for _, u := range w.together(w.units[first:]) {
		if last := len(out) - 1; last >= first && !u.forced {
			o := &out[last]
			o.merge(u)
			o.space = o.space && u.space
			o.lanes = nil
			continue
		}
		out = append(out, u)
	}
	w.units = out
}

// merge makes u part of v, which takes u's trims where u's edges are its own.
func (v *flowUnit) merge(u flowUnit) {
	if u.top < v.top {
		v.top, v.lead, v.head = u.top, u.lead, u.head
	}
	if u.bottom > v.bottom {
		v.bottom, v.tail, v.edges = u.bottom, u.tail, u.edges
	}
}

// appealOf is the appeal of a break before unit i in a column that starts with unit
// first: between lines it leaves at least orphans lines of the block in this column and
// takes at least widows to the next, or as many as orphans leave.
func appealOf(units []flowUnit, i, first int) int8 {
	u := &units[i]
	if u.line == 0 {
		return u.appeal
	}
	start := 0
	if f := &units[first]; f.para == u.para {
		start = f.line
	}
	// Widows give way where taking them along would leave this column fewer lines than
	// orphans.
	widows := min(u.widows, max(u.lines-start-u.orphans, 1))
	if u.line-start >= u.orphans && u.lines-u.line >= widows {
		return appealPerfect
	}
	return appealLines
}

// filled is a flow of units cut into columns: where each column starts in the flow and
// how far a trim raises what it shows (by column, none for most), the least room one
// more unit would have asked of a column, the least appeal of the breaks taken, how far
// down its column the content of the last goes, and how the boxes side by side it cut
// are cut, their columns counted from the first.
type filled struct {
	starts   []float32
	leads    map[int]float32
	shortage float32
	appeal   int8
	used     float32
	lanes    map[*node]laneCut
	// beyond is how many columns the content laid apart takes.
	beyond int
	// tall is how much of the flow a column takes, by column, where what columns never
	// cut makes it more than the column's height.
	tall map[int]float32
	// tight is whether a box is too tall under the margin above it, first in its column:
	// balanced columns grow to hold both, those of a given height stay.
	tight bool
}

// takes records that the last column takes used of the flow, past its height h.
func (f *filled) takes(used, h float32) {
	if used <= h+columnEpsilon {
		return
	}
	if f.tall == nil {
		f.tall = map[int]float32{}
	}
	f.tall[len(f.starts)-1] = used
}

// columns is how many columns f takes.
func (f *filled) columns() int { return max(len(f.starts), f.beyond) }

// filling is a flow of units being cut into columns of height h.
type filling struct {
	filled
	units []flowUnit
	h     float32
	// s is where the column's room starts in the flow, below what a trim raises past it,
	// and first the unit it starts with.
	s     float32
	first int
	// best is the unit after the best break the column offers, -1 for none.
	best       int
	bestAppeal int8
}

// fillColumns cuts the flow of units, which starts at top, into columns of height h: each
// column takes the units that fit, and breaks before the first that doesn't, or earlier
// where a break appeals more, as Chrome's does. Boxes side by side that don't fit are cut
// each where its own content allows, unless one has no room for its first unit where
// something comes before them in the column.
func fillColumns(units []flowUnit, top, h float32) filled {
	f := &filling{
		filled: filled{
			starts:   []float32{top},
			shortage: float32(math.Inf(1)),
			appeal:   appealPerfect,
		},
		units: units,
		h:     h,
		s:     top,
		best:  -1,
	}
	if h <= 0 {
		return f.filled
	}
	for i := 0; i < len(units); {
		i = f.unit(i)
	}

	return f.filled
}

// unit puts unit i in the column, or starts another where it has no room, and returns the
// unit to go on with.
func (f *filling) unit(i int) int {
	u := &f.units[i]
	// a break where the column starts gives a unit no more room
	start := i == f.first || u.top <= f.s+columnEpsilon
	edged := u.edged(f.s, f.h)
	if !start && !edged && u.sideCut(f.s, f.h) {
		var shortage float32
		if start, shortage = lanesStart(u.lanes, f.s, f.h); !start {
			f.shortage = fmin(f.shortage, shortage)
		}
	}
	used := u.bottom - u.tail - f.s
	switch {
	case u.forced && i > f.first:
		f.start(i, u.top-u.keep)
		return i
	case used <= f.h+columnEpsilon && !u.breaks:
		f.offer(i)
		f.take(u)
	case u.apart && start:
		f.offer(i)
		f.goPast(i)
	case u.lanes != nil && start:
		if end := f.side(u, f.s, f.h); end != f.s {
			f.s, f.first, f.best = end, i, -1
			f.used = u.bottom - end
		} else {
			f.take(u)
		}
	case u.stretch:
	case start && some(u.seam(f.s, f.h)):
		seam := u.seam(f.s, f.h)
		f.lacks(u, used)
		f.takes(seam-f.s, f.h)
		// balanced columns grow rather than end between the edges of boxes
		f.tight = true
		f.start(i, seam)
		return i
	case u.space && (start || !u.whole) && !edged && u.top < f.s+f.h-columnEpsilon:
		f.lacks(u, used)
		f.start(i, f.s+f.h)
		return i
	case start:
		f.lacks(u, used)
		if edged || u.top > f.s+columnEpsilon {
			f.tight = true
		}
		f.takes(used, f.h)
		f.take(u)
	case u.whole:
		return f.back(i)
	default:
		f.lacks(u, used)
		return f.back(i)
	}

	return i + 1
}

// lacks records the room the column lacks for u, which goes used down it: for what u
// holds, where more than its bottom edges has none.
func (f *filling) lacks(u *flowUnit, used float32) {
	short := used - f.h
	holds := u.bottom-u.top > u.head+u.edges+columnEpsilon
	if held := short - u.edges; holds && held > columnEpsilon {
		short = held
	}
	f.shortage = fmin(f.shortage, short)
}

// start starts a column at y in the flow with unit i.
func (f *filling) start(i int, y float32) {
	f.s, f.first, f.best = f.column(&f.units[i], y), i, -1
}

// offer keeps a break before unit i for a later one that has no room.
func (f *filling) offer(i int) {
	if i == f.first || f.units[i].top <= f.s+columnEpsilon || f.units[i].pushed {
		return
	}
	if a := appealOf(f.units, i, f.first); f.best < 0 || a >= f.bestAppeal {
		f.best, f.bestAppeal = i, a
	}
}

func (f *filling) take(u *flowUnit) {
	if !u.room {
		f.used = fmax(f.used, u.bottom-u.tail-f.s)
	}
}

// back breaks before unit i, which has no room, or at the best break before it, and
// returns the unit the next column starts with.
func (f *filling) back(i int) int {
	appeal := appealOf(f.units, i, f.first)
	if f.best >= 0 && f.bestAppeal > appeal {
		i, appeal = f.best, f.bestAppeal
	}
	f.appeal = min(f.appeal, appeal)
	f.start(i, f.units[i].top)

	return i
}

// goPast cuts unit i, a box laid apart: its content on its own, and the flow where the box
// fills each column.
func (f *filling) goPast(i int) {
	u := &f.units[i]
	tall := f.apart(&u.lanes[0], f.s, f.h)
	room := fmax(f.h, tall[0])
	for j := 1; u.bottom-f.s > room+columnEpsilon; j++ {
		f.takes(room, f.h)
		next := f.s + room
		if seam := u.bottom - u.edges; u.edges > 0 && seam > f.s+columnEpsilon {
			next = fmin(next, seam)
		}
		f.start(i, next)
		room = fmax(f.h, tall[j])
	}
	f.take(u)
}

// column starts a column at y in the flow with unit u, and returns where its room starts:
// below the room a trim takes off u's top when the column starts with u.
func (f *filled) column(u *flowUnit, y float32) float32 {
	f.used = 0
	at := len(f.starts)
	f.starts = append(f.starts, y)
	if u.lead == 0 || y != u.top {
		return y
	}
	if f.leads == nil {
		f.leads = map[int]float32{}
	}
	f.leads[at] = u.lead
	return y + u.lead
}

// seam is where a column of height h from s, which v starts or goes on in and has no room
// in, is cut so that no edge is: at the last seam it has room for, else at the first, past
// its end. none where v has no seam there, or the column ends in room v may be cut in.
func (v *flowUnit) seam(s, h float32) float32 {
	at, next := none, none
	for _, y := range v.seams {
		switch {
		case y <= s+columnEpsilon || y >= v.bottom-columnEpsilon:
		case y <= s+h+columnEpsilon:
			at = fmax(or(at, y), y)
		default:
			next = fmin(or(next, y), y)
		}
	}
	end := s + h
	if v.space && end > v.top+v.head+columnEpsilon && end < v.bottom-v.edges-columnEpsilon {
		return none
	}

	return or(at, next)
}

// edged reports that a column of height h from s ends in the edges of the boxes v starts or
// ends, which Chrome never cuts.
func (v *flowUnit) edged(s, h float32) bool {
	end := s + h
	if end <= v.top+columnEpsilon || end >= v.bottom-columnEpsilon {
		return false
	}

	atTop := v.head > 0 && end <= v.top+v.head+columnEpsilon
	atBottom := v.edges > 0 && end >= v.bottom-v.edges-columnEpsilon

	return atTop || atBottom
}

// sideCut reports boxes side by side, or one laid apart, that start in the column of height
// h from s and that it cuts.
func (v *flowUnit) sideCut(s, h float32) bool {
	if v.lanes == nil || v.top >= s+h-columnEpsilon {
		return false
	}

	return v.breaks || v.bottom-s > h+columnEpsilon
}

// lanesStart reports boxes side by side that each have room for their first unit in a
// column of height h starting at s in the flow, and break where no rule is broken, as
// Chrome pushes a row to the next column rather than leave too few lines of an item; and
// when they don't, the least room more any of them would ask.
func lanesStart(lanes []lane, s, h float32) (bool, float32) {
	ok, shortage := true, float32(math.Inf(1))
	for _, l := range lanes {
		f := fillColumns(l.units, s, h)
		shortage = fmin(shortage, f.shortage)
		if u := l.units[0]; !u.space && u.bottom-s > h+columnEpsilon || u.edged(s, h) ||
			f.appeal != appealPerfect {
			ok = false
		}
	}
	return ok, shortage
}

// apart cuts the content of l, a box laid apart, in columns of height h from the one
// starting at s in the flow, with the positioned boxes in it, and returns what tall is of
// them.
func (f *filled) apart(l *lane, s, h float32) map[int]float32 {
	fill := fillColumns(l.units, s, h)
	count := fill.columns()
	for _, b := range l.beside {
		count = max(count, fill.beside(b, h))
	}
	f.shortage = fmin(f.shortage, fill.shortage)
	f.appeal = min(f.appeal, fill.appeal)
	f.tight = f.tight || fill.tight

	base := len(f.starts) - 1
	f.beyond = max(f.beyond, base+count)
	f.lane(l.boxes[0], laneCut{
		last:   count - 1,
		starts: fill.starts,
		end:    none,
		apart:  true,
	}, base)
	f.nested(fill.lanes, base)

	return fill.tall
}

// side cuts u, boxes side by side, in columns of height h from the one starting at s in
// the flow, each where its own content allows. It returns where the flow after them starts
// in the column they end in, as far above their end as they show there; s when they all
// fit in this one.
func (f *filled) side(u *flowUnit, s, h float32) float32 {
	fills := make([]filled, len(u.lanes))
	count, low := 1, negInf
	for i, l := range u.lanes {
		units := l.units
		if u.top < s+h-columnEpsilon {
			units = reached(units, s, h)
		}
		fills[i] = fillColumns(units, s, h)
		count = max(count, len(fills[i].starts))
		low = fmax(low, l.bottom)
		f.shortage = fmin(f.shortage, fills[i].shortage)
		f.appeal = min(f.appeal, fills[i].appeal)
		f.tight = f.tight || fills[i].tight
	}
	base := len(f.starts) - 1
	for _, fl := range fills {
		f.beyond = max(f.beyond, base+fl.columns())
	}
	if count == 1 {
		for _, fl := range fills {
			f.nested(fl.lanes, base)
		}
		return f.tail(u, s, low, h)
	}
	// how far down the last column the lanes there go, the lowest stretching the others
	var used float32
	for _, fl := range fills {
		if len(fl.starts) == count {
			used = fmax(used, fl.used)
		}
	}
	end := low - used
	for j := 1; j < count; j++ {
		start := end
		if j < count-1 {
			for _, fl := range fills {
				if j < len(fl.starts) {
					start = fmin(start, fl.starts[j])
				}
			}
		}
		f.starts = append(f.starts, fmax(start, f.starts[len(f.starts)-1]))
	}
	end = f.tail(u, end, low, h)
	cells := u.lanes[0].boxes[0].parent.role == roleRow
	for i, l := range u.lanes {
		st := fills[i].starts
		c := laneCut{first: base, last: base + count - 1, starts: st, end: none}
		if l.bottom >= low-columnEpsilon && len(st) < count && !cells && !l.line {
			if !l.units[len(l.units)-1].stretch {
				// its own height ends with its content: what stretches it is the break
				c.own = len(st)
			}
			st = slices.Clone(st)
			for len(st) < count {
				st = append(st, l.units[len(l.units)-1].bottom)
			}
			c.starts = st
		}
		if len(st) == count && l.bottom >= low-columnEpsilon && !l.line {
			c.end = st[count-1] + used
		}
		c.fills = cells && len(st) == 1 && count > 1 && l.bottom >= low-columnEpsilon
		for _, n := range l.boxes {
			f.lane(n, c, 0)
		}
		f.nested(fills[i].lanes, base)
	}
	return end
}

// reached is units with the empty room above them, from s, when a column of height h ends
// in it.
func reached(units []flowUnit, s, h float32) []flowUnit {
	head := units[0]
	if head.top < s+h-columnEpsilon {
		return units
	}
	room := flowUnit{
		top:    s,
		bottom: head.top,
		space:  true,
		appeal: appealPerfect,
	}

	return slices.Insert(slices.Clone(units), 0, room)
}

// fillBeside is fillColumns with the positioned boxes beside the flow filled after it: the
// columns past the flow's end show them and what boxes laid apart hold alone, so nothing of
// the flow starts there.
func fillBeside(units []flowUnit, beside []lane, top, h float32) filled {
	f := fillColumns(units, top, h)
	cols := f.columns()
	for _, b := range beside {
		cols = max(cols, f.beside(b, h))
	}
	for len(f.starts) < cols {
		f.starts = append(f.starts, float32(math.Inf(1)))
	}
	return f
}

// beside cuts b, a positioned box beside the flow, in columns of height h from the one
// its top shows in, where its own content allows. It returns how many columns the flow
// would need to show it.
func (f *filled) beside(b lane, h float32) int {
	k := 0
	for k+1 < len(f.starts) && f.starts[k+1] <= b.units[0].top+columnEpsilon {
		k++
	}
	fill := fillColumns(b.units, f.starts[k], h)
	f.shortage = fmin(f.shortage, fill.shortage)
	f.appeal = min(f.appeal, fill.appeal)
	f.tight = f.tight || fill.tight
	f.lane(b.boxes[0], laneCut{first: 0, last: len(fill.starts) - 1, starts: fill.starts, end: none}, k)
	f.nested(fill.lanes, k)
	return k + fill.columns()
}

// tail is where the flow after boxes side by side in u starts, end where it does in their
// last column, of height h: the edges of their container below them, from low, go to the
// next column when that one has no room for them.
func (f *filled) tail(u *flowUnit, end, low, h float32) float32 {
	if over := u.bottom - end - h; over > columnEpsilon {
		f.shortage = fmin(f.shortage, over)
		f.starts = append(f.starts, low)
		return low
	}
	return end
}

// lane records how columns cut n, its columns from first counted off columns on.
func (f *filled) lane(n *node, c laneCut, off int) {
	if f.lanes == nil {
		f.lanes = map[*node]laneCut{}
	}
	c.first, c.last = c.first+off, c.last+off
	f.lanes[n] = c
}

// nested records lanes, cut in a fill of their own that starts at column off.
func (f *filled) nested(lanes map[*node]laneCut, off int) {
	for n, l := range lanes {
		f.lane(n, l, off)
	}
}

// addLanes records lanes, cut from the first of the columns from first on.
func (c *columnSet) addLanes(lanes map[*node]laneCut, first int) {
	for n, l := range lanes {
		if c.lanes == nil {
			c.lanes = map[*node]laneCut{}
		}
		l.first, l.last = l.first+first, l.last+first
		c.lanes[n] = l
	}
}

// balancedHeight is the least column height that puts the flow of units, flowH high
// from top, and the positioned boxes beside it in count columns, found as Chrome finds
// it: from the flow's height shared among the columns, no less than its content runs ask
// where breaks are forced nor than the tallest unit, grown by the least shortage a fill
// reports until the columns are few enough, no break they take breaks a rule and no box is
// too tall under its margin.
func balancedHeight(units []flowUnit, beside []lane, top, flowH float32, count int) float32 {
	steps := unitCount(units) + 1
	for _, b := range slices.Concat(beside, besideIn(units)) {
		flowH = fmax(flowH, b.bottom-top)
		steps += unitCount(b.units)
	}
	h := fmax(fmax(flowH/float32(count), tallest(units)), runsHeight(contentRuns(units, top), count))
	for range steps {
		f := fillColumns(units, top, h)
		cols := f.columns()
		for _, b := range beside {
			cols = max(cols, f.beside(b, h))
		}
		fits := cols <= count && f.appeal == appealPerfect && !f.tight
		if fits || math.IsInf(float64(f.shortage), 1) {
			break
		}
		h += f.shortage
	}
	return h
}

// besideIn are the positioned boxes in the boxes of units laid apart.
func besideIn(units []flowUnit) []lane {
	var out []lane
	for _, u := range units {
		for _, l := range u.lanes {
			out = append(out, l.beside...)
			out = append(out, besideIn(l.units)...)
		}
	}

	return out
}

// contentRuns are the spans of the flow of units from top between its forced breaks,
// Chrome's content runs: each goes as far down as what comes before the next break, boxes
// side by side holding none of their own wholly in the run they start in, and their
// container's edges below them in the last.
func contentRuns(units []flowUnit, top float32) []span {
	out := []span{{top, top}}
	for i, u := range units {
		if u.forced && i > 0 {
			out = append(out, span{u.top - u.keep, u.top - u.keep})
		}
		cur := len(out) - 1
		if u.breaks {
			low := negInf
			for _, l := range u.lanes {
				low = fmax(low, l.bottom)
			}
			for _, l := range u.lanes {
				rs := contentRuns(l.units, out[cur].start)
				rs[len(rs)-1].end = fmax(rs[len(rs)-1].end, l.bottom)
				for j, r := range rs {
					// each run ends with the container's bottom edges below them
					r.end += u.bottom - low
					if k := cur + j; k == len(out) {
						out = append(out, r)
					} else {
						out[k].start = fmin(out[k].start, r.start)
						out[k].end = fmax(out[k].end, r.end)
					}
				}
			}
		}
		last := &out[len(out)-1]
		last.end = fmax(last.end, u.bottom)
	}
	return out
}

// runsHeight is the column height Chrome starts balancing from where forced breaks cut the
// flow in runs: count less the runs more breaks shared out, each to the run then tallest
// per column; 0 without a forced break.
func runsHeight(runs []span, count int) float32 {
	if len(runs) < 2 {
		return 0
	}
	breaks := make([]int, len(runs))
	per := func(j int) float32 { return (runs[j].end - runs[j].start) / float32(breaks[j]+1) }
	for range count - len(runs) {
		tall := 0
		for j := range runs {
			if per(j) > per(tall) {
				tall = j
			}
		}
		breaks[tall]++
	}
	var h float32
	for j := range runs {
		h = fmax(h, per(j))
	}
	return h
}

// tallest is the height of the tallest of units columns never cut, those of boxes side
// by side included.
func tallest(units []flowUnit) float32 {
	var h float32
	for _, u := range units {
		switch {
		case u.lanes != nil:
			for _, l := range u.lanes {
				h = fmax(h, tallest(l.units))
			}
		case !u.space:
			h = fmax(h, u.bottom-u.top)
		}
	}
	return h
}

// unitCount is how many units there are, those of boxes side by side included.
func unitCount(units []flowUnit) int {
	n := len(units)
	for _, u := range units {
		for _, l := range u.lanes {
			n += unitCount(l.units)
		}
	}
	return n
}

// keepColumns places what the multi-column container m holds, as keepIn does: its flow
// where the columns show it, the boxes it is the containing block of where it put them.
func (t *tree) keepColumns(m *node) {
	cs := m.columns
	if m.frag == nil {
		m.frag = &flowFrag{}
	}
	*m.frag = flowFrag{cols: cs, pieces: m.frag.pieces[:0]}
	if len(cs.places) > 0 {
		// its own lines show where each column is, its origin standing where it is
		m.frag.ox = -cs.places[0].x
	}
	for _, c := range m.kids {
		if !outOfFlow(c.st.Position) || c.st.Display == computed.DisplayNone {
			t.keepFlow(c, m, cs, point{}, point{})
		}
	}
	for _, c := range m.hoisted {
		t.keepIn(c, m.absolute)
		t.strayUnder(m, c)
	}
}

// lostSpacing is how much of the spacing below the last row of n, which ends at bottom in
// the flow, has no room in column last: it gives way at the column's end, as a margin.
func lostSpacing(n *node, cs *columnSet, last int, bottom float32) float32 {
	tail := trailingSpacing(n)
	if tail <= 0 {
		return 0
	}
	end := bottom - tail + cs.shift(last).y
	room := fmax(cs.places[last].bottom-end, 0)

	return tail - fmin(room, tail)
}

// keepFlow places n, a box of m's flow whose parent's border box is at flow there, less
// the relative offsets above it, which add up to moved, cut by the columns cs.
func (t *tree) keepFlow(n, m *node, cs *columnSet, flow, moved point) {
	if n.st.Display == computed.DisplayNone {
		t.keepIn(n, n.parent.absolute)
		return
	}
	n.moved()
	cs, lc := cs.lane(n)
	n.final = n.laid()
	n.final.scrollbar = n.barRoom(n.final.scrollbar)
	rel := relativeShift(n)
	moved = point{moved.x + rel.x, moved.y + rel.y}
	at := point{flow.x + n.unrounded.location.x - rel.x, flow.y + n.unrounded.location.y - rel.y}
	if n.frag == nil {
		n.frag = &flowFrag{}
	}
	f := n.frag
	breaks := cuttable(n)
	h := n.unrounded.size.h
	first := cs.at(at.y)
	last := first
	if breaks {
		last = lastColumn(cs, lc, first, at.y+h-trailingSpacing(n))
	}
	lost := lostSpacing(n, cs, last, at.y+h)
	h -= lost
	if last == first {
		n.final.size.h -= lost
	}
	if some(lc.end) && last > first {
		// stretched to the boxes beside it, it ends where the lowest of them does
		h = lc.end - at.y
	}
	by := cs.shift(first)
	if lc.fills && last == first {
		n.final.size.h = fmax(n.final.size.h, cs.places[first].bottom-by.y-at.y)
	}
	origin := point{at.x + by.x, at.y + by.y}
	if clip := cs.starts[first] + cs.lead(first) - at.y; cs.lead(first) > 0 && clip > 0 && last == first {
		// a box starting with the line a column's trim raises keeps its top at the column's
		origin.y += clip
		n.final.size.h -= clip
	}
	*f = flowFrag{cols: cs, y: at.y, col: first, pieces: f.pieces[:0]}
	if last > first {
		origin = f.cut(n, at, n.unrounded.size.w, h, first, last, origin, cutEnds(n, cs, lc, at, first, last))
	}
	f.oy = origin.y
	n.absolute = point{m.absolute.x + origin.x + moved.x, m.absolute.y + origin.y + moved.y}
	switch {
	case n.columns != nil:
		t.keepColumns(n)
		return
	case breaks:
		for _, c := range n.kids {
			if !outOfFlow(c.st.Position) || c.st.Display == computed.DisplayNone {
				t.keepFlow(c, m, cs, at, moved)
			}
		}
	default:
		for _, c := range n.kids {
			if !outOfFlow(c.st.Position) || c.st.Display == computed.DisplayNone {
				t.keepIn(c, n.absolute)
			}
		}
	}
	t.keepPositioned(n, m, cs, at, moved, breaks)
}

// contentEnds are where a box, its border box at at in the flow, ends in each column from
// first to last but the last, as Chrome ends it: a table's row group below the spacing
// after the last row it shows there, a block round a spanner below the last box ending
// there; nil for any other box.
func contentEnds(n *node, cs *columnSet, at point, first, last int) []float32 {
	var after float32
	switch table := n.parent; {
	case n.role == roleGroup && table != nil && table.role == roleTable:
		if !table.st.BorderCollapse {
			after = table.st.BorderSpacing[1]
		}
	case wrapsSpanner(n):
	default:
		return nil
	}
	ends := make([]float32, last-first)
	for i := range ends {
		ends[i] = none
	}
	for _, k := range n.kids {
		if k.st.Display == computed.DisplayNone || outOfFlow(k.st.Position) {
			continue
		}
		top := at.y + k.unrounded.location.y
		bottom := top + k.unrounded.size.h
		from := cs.at(top) - first
		to := cs.last(from+first, bottom) - first
		for c := max(from, 0); c < min(to, len(ends)); c++ {
			// a box cut fills the columns before its last
			ends[c] = float32(math.Inf(1))
		}
		if to >= 0 && to < len(ends) {
			ends[to] = fmax(or(ends[to], negInf), bottom+after)
		}
	}
	return ends
}

// lastColumn is the last column showing something of a box columns cut as a lane as l,
// from column first, its content ending at bottom: the last of the row when stretched.
func lastColumn(cs *columnSet, l laneCut, first int, bottom float32) int {
	last := cs.last(first, bottom)
	if some(l.end) {
		last = max(last, l.last)
	}
	return last
}

// cutEnds are where n, cut as a lane as l, ends in each column from first to last but
// the last, as contentEnds or stretchEnds have it.
func cutEnds(n *node, cs *columnSet, l laneCut, at point, first, last int) []float32 {
	if l.own > 0 {
		return stretchEnds(n, cs, l, first, last)
	}
	return contentEnds(n, cs, at, first, last)
}

// stretchEnds are where a flex or grid item stretched past its content by a break beside
// it, cut by columns cs as l, ends in each of its parts from first to last but the last:
// short of the column's end by its bottom edges, which go to its last part, as Chrome
// slices it.
func stretchEnds(n *node, cs *columnSet, l laneCut, first, last int) []float32 {
	ends := make([]float32, last-first)
	edges := n.unrounded.padding.b + n.unrounded.border.b
	for i := range ends {
		ends[i] = none
		if k := first + i; i >= l.own-1 {
			ends[i] = cs.places[k].bottom - cs.shift(k).y - edges
		}
	}
	return ends
}

// keepPositioned places the boxes n positions: when columns cut n, an absolutely
// positioned one through the flow, at flow less the relative offsets moved, as keepFlow
// does; the others as keepIn.
func (t *tree) keepPositioned(n, m *node, cs *columnSet, flow, moved point, cut bool) {
	for _, c := range n.hoisted {
		if cut && c.st.Position == computed.Absolute {
			t.keepFlow(c, m, cs, flow, moved)
		} else {
			t.keepIn(c, n.absolute)
		}
		t.strayUnder(n, c)
	}
}

// writeColumns writes n's place among columns into its box: its parts when columns cut
// it, their union as its size, and a multi-column container's columns.
func (n *node) writeColumns() {
	b := n.box
	if f := n.frag; f != nil && len(f.pieces) > 0 {
		b.Fragments = append(b.Fragments[:0], f.pieces...)
		b.Broken = true
		var u geom.Rect
		for i, p := range f.pieces {
			u = unionRect(u, p, i > 0)
		}
		b.Size = geom.Vec2{X: u.W, Y: u.H}
	} else if b.Broken {
		b.Fragments, b.Broken = b.Fragments[:0], false
	}
	if cs := n.columns; cs != nil {
		if b.Columns == nil {
			b.Columns = &box.Columns{}
		}
		c := b.Columns
		c.Width, c.Gap, c.Rows = cs.width, cs.gap, c.Rows[:0]
		for _, r := range cs.rows {
			c.Rows = append(c.Rows, box.ColumnRow{Count: r.count, Top: r.top, Height: r.height})
		}
	} else {
		b.Columns = nil
	}
}
