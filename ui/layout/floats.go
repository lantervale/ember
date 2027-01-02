package layout

import (
	"math"
	"slices"
	"sort"

	"github.com/lantervale/ember/internal/computed"
)

// fitTolerance absorbs rounding where a box is checked against the room beside floats:
// percentages summing to exactly 100% must not wrap.
const fitTolerance = 0.001

var negInf = float32(math.Inf(-1)) //nolint:gochecknoglobals // infinity is never a constant

// floatSide is the side a float goes to, and the index of that side's values.
type floatSide uint8

const (
	floatLeft floatSide = iota
	floatRight
)

func sideOf(f computed.Float) floatSide {
	if f == computed.FloatRight {
		return floatRight
	}
	return floatLeft
}

// segment is a band of a block formatting context, the same room across it for its
// whole height: insets is how far the floats (and the block that placed them) reach in
// from each side, hasFloat whether a float is what reaches.
type segment struct {
	top, bottom float32
	insets      [2]float32
	hasFloat    [2]bool
}

// placedFloat is a float's margin box in its context: inset from the side it floats to.
type placedFloat struct {
	width, height float32
	inset, y      float32
}

// floatContext places the floats of one block formatting context, Taffy's FloatContext.
type floatContext struct {
	width float32
	has   bool
	// placed counts the floats placed so far: a block whose layout
	// moved it placed floats of its own.
	placed   int
	floats   [2][]placedFloat
	segments []segment
	// flat are the bands of the floats of no height, which take none of segments: they
	// hold back what crosses them.
	flat []segment
	// latest is the lowest segment a float starts in: no later float starts above it.
	latest int
	// clearBottoms is the bottom of each side's lowest float, none before its first;
	// ceiling the top of the lowest-starting float, which no later float goes above.
	clearBottoms [2]float32
	ceiling      float32
}

func newFloatContext() *floatContext {
	return &floatContext{clearBottoms: [2]float32{none, none}, ceiling: none}
}

// active reports floats reaching below minY.
func (c *floatContext) active(minY float32) bool {
	return c.has && len(c.segments) > 0 && c.segments[len(c.segments)-1].bottom > minY
}

func (c *floatContext) subdivide(i int, at float32) {
	old := &c.segments[i]
	next := *old
	next.top = at
	old.bottom = at
	c.segments = append(c.segments, segment{})
	copy(c.segments[i+2:], c.segments[i+1:])
	c.segments[i+1] = next
}

// floatFits reports whether a float of that width fits between the insets: in the room the
// floats leave its containing block, or whatever its width where none of them reaches into
// the block, as in Chrome. One that takes no width fits where there is no room.
func floatFits(width, bfcWidth float32, floatInsets, cbInsets [2]float32) bool {
	reaches := func(side floatSide) bool { return floatInsets[side] > cbInsets[side]+fitTolerance }
	if width <= 0 || !reaches(floatLeft) && !reaches(floatRight) {
		return true
	}
	left := fmax(floatInsets[0], cbInsets[0])
	right := fmax(floatInsets[1], cbInsets[1])

	return left+width <= bfcWidth-right+fitTolerance
}

// clearedThreshold is the bottom of the lowest float clearing goes below, none without one.
func (c *floatContext) clearedThreshold(clearing computed.Clear) float32 {
	l, r := c.clearBottoms[0], c.clearBottoms[1]
	switch clearing {
	case computed.ClearLeft:
		return l
	case computed.ClearRight:
		return r
	case computed.ClearBoth:
		if some(l) && some(r) {
			return fmax(l, r)
		}
		return or(l, r)
	case computed.ClearNone:
	}
	return none
}

// segmentFrom is the first segment from index from on that ends below minY, len(segments)
// for none.
func (c *floatContext) segmentFrom(from int, minY float32) int {
	for i := min(from, len(c.segments)); i < len(c.segments); i++ {
		if c.segments[i].bottom > minY {
			return i
		}
	}
	return len(c.segments)
}

// floatInsets is how far the floats of s reach from each side, past no edge for a side
// without one: the box that made the segment may have stood further in than the one placed.
func (s segment) floatInsets() [2]float32 {
	in := [2]float32{negInf, negInf}
	for side := range in {
		if s.hasFloat[side] {
			in[side] = s.insets[side]
		}
	}

	return in
}

// narrows reports whether a float of s reaches into a block with those insets.
func (s segment) narrows(cbInsets [2]float32) bool {
	in := s.floatInsets()

	return in[0] > cbInsets[0]+fitTolerance || in[1] > cbInsets[1]+fitTolerance
}

// place puts a float's margin box in the context, at or below minY, and returns its
// top-left corner.
func (c *floatContext) place(box size, minY float32, cbInsets [2]float32, side floatSide,
	clearing computed.Clear) point {
	c.has = true
	c.placed++
	p := c.placeInner(box, minY, cbInsets, side, clearing)
	bottom := p.y + p.height
	c.clearBottoms[side] = fmax(or(c.clearBottoms[side], bottom), bottom)
	c.ceiling = fmax(or(c.ceiling, p.y), p.y)
	c.floats[side] = append(c.floats[side], p)
	if side == floatRight {
		return point{c.width - p.inset - p.width, p.y}
	}
	return point{p.inset, p.y}
}

//nolint:funlen,gocognit // Taffy's place_floated_box_inner, kept in its shape
func (c *floatContext) placeInner(box size, minY float32, cbInsets [2]float32, side floatSide,
	clearing computed.Clear) placedFloat {
	slot := int(side)
	minY = fmax(minY, fmax(or(c.ceiling, negInf), or(c.clearedThreshold(clearing), negInf)))

	// what it clears ends above minY, so the bands from there on are all it may stand in
	start := c.segmentFrom(c.latest, minY)
	startY := minY
	end := start
	found, foundEnd := false, false
	var inset float32
	// how far the other side's floats reach: a right float of no width stops at their edge
	across := cbInsets[1-slot]
outer:
	for {
		if start >= len(c.segments) {
			inset = cbInsets[slot]
			break
		}
		first := c.segments[start]
		if !floatFits(box.w, c.width, first.floatInsets(), cbInsets) {
			start++
			end = max(end, start)
			continue
		}
		startY = fmax(startY, first.top)
		height := float64(first.bottom - startY)
		insets := first.floatInsets()
		for {
			if end >= len(c.segments) {
				found, inset = true, fmax(insets[slot], cbInsets[slot])
				across = fmax(insets[1-slot], across)
				break outer
			}
			last := c.segments[end]
			more := last.floatInsets()
			insets = [2]float32{fmax(insets[0], more[0]), fmax(insets[1], more[1])}
			if !floatFits(box.w, c.width, insets, cbInsets) {
				start++
				end = max(end, start)
				continue outer
			}
			if end != start {
				height += float64(last.bottom - last.top)
			}
			if height < float64(box.h) {
				end++
				continue
			}
			found, foundEnd, inset = true, true, fmax(insets[slot], cbInsets[slot])
			across = fmax(insets[1-slot], across)
			break outer
		}
	}

	lastEnd := negInf
	if n := len(c.segments); n > 0 {
		lastEnd = c.segments[n-1].bottom
	}
	gap := !found && startY > lastEnd
	if !found {
		startY = fmax(lastEnd, startY)
	}

	stands := inset
	if side == floatRight {
		stands = fmin(inset, c.width-across)
	}

	// A float without height takes no segment; one without width still does, its edge
	// one no box that avoids floats goes past.
	if box.h == 0 {
		c.addFlat(startY, side, inset+box.w, box.w > 0)
		return placedFloat{width: box.w, y: startY, inset: stands}
	}

	if !found {
		if gap {
			c.segments = append(c.segments, segment{top: lastEnd, bottom: startY})
		}
		s := segment{top: startY, bottom: startY + box.h, insets: cbInsets}
		s.insets[slot] += box.w
		s.hasFloat[slot] = box.w > 0
		c.segments = append(c.segments, s)
		c.latest = len(c.segments) - 1
		return placedFloat{width: box.w, height: box.h, y: startY, inset: cbInsets[slot]}
	}

	if startY != c.segments[start].top {
		c.subdivide(start, startY)
		start++
		if foundEnd {
			end++
		}
	}
	endY := startY + box.h
	if !foundEnd {
		if endY > lastEnd {
			c.segments = append(c.segments, segment{top: lastEnd, bottom: endY, insets: cbInsets})
		}
		end = len(c.segments) - 1
	} else {
		for end > start && endY <= c.segments[end].top {
			end--
		}
		if c.segments[end].top < endY && endY < c.segments[end].bottom {
			c.subdivide(end, endY)
		}
	}
	for i := start; i <= end; i++ {
		band := &c.segments[i]
		if band.hasFloat[slot] && box.w < 0 {
			continue
		}
		band.insets[slot] = inset + box.w
		band.hasFloat[slot] = band.hasFloat[slot] || box.w > 0
	}
	c.latest = max(c.latest, start)
	return placedFloat{width: box.w, height: box.h, y: startY, inset: stands}
}

// bfcSlot is room beside the floats for a box that must not overlap them: one that
// establishes its own formatting context, a table, a replaced element. x and y are its
// border box's corner, borderWidth the room for the border box, stretchWidth what an auto
// width fills; segment is the band it starts in, -1 below every float.
type bfcSlot struct {
	segment                   int
	x, y                      float32
	borderWidth, stretchWidth float32
	// edge is where the floats and the block leave room from, whatever the margin.
	edge float32
}

// findBFCSlot is the first band at or below minY, after the band after, for such a box
// with those left and right margins; the caller checks its width and asks again past a
// band too narrow.
func (c *floatContext) findBFCSlot(minY float32, cbInsets, margins [2]float32, clearing computed.Clear,
	after int) bfcSlot {
	marginInsets := [2]float32{cbInsets[0] + margins[0], cbInsets[1] + margins[1]}
	free := c.width - marginInsets[0] - marginInsets[1]
	open := bfcSlot{segment: -1, x: marginInsets[0], y: minY, borderWidth: free, stretchWidth: free, edge: cbInsets[0]}
	if !c.active(minY) {
		return open
	}
	minY = fmax(minY, or(c.clearedThreshold(clearing), negInf))
	i := c.segmentFrom(after+1, minY)
	if i >= len(c.segments) {
		open.y = fmax(c.segments[len(c.segments)-1].bottom, minY)
		return open
	}
	s := c.segments[i]
	if s.narrows(cbInsets) {
		// beside a float the room ends at the block's edges, as in Chrome
		marginInsets[0] = fmax(marginInsets[0], cbInsets[0])
		marginInsets[1] = fmax(marginInsets[1], cbInsets[1])
	} else {
		// a float that only touches the block is none to it
		s.hasFloat = [2]bool{}
	}
	var fit, stretch [2]float32
	fit[0] = marginInsets[0]
	if s.hasFloat[0] {
		fit[0] = fmax(s.insets[0], marginInsets[0])
	}
	stretch[0] = fit[0]
	if s.hasFloat[1] {
		fit[1] = fmax(s.insets[1], cbInsets[1])
		stretch[1] = fmax(s.insets[1], marginInsets[1])
	} else {
		fit[1] = fmin(marginInsets[1], cbInsets[1])
		stretch[1] = marginInsets[1]
	}
	y := fmax(s.top, minY)

	return bfcSlot{
		segment:      i,
		x:            fit[0],
		y:            y,
		borderWidth:  c.borderRoom(s, y, cbInsets, fit),
		stretchWidth: c.width - stretch[0] - stretch[1],
		edge:         s.leftEdge(cbInsets),
	}
}

// leftEdge is how far the floats of s, or the block's own edge, reach in from the left.
func (s segment) leftEdge(cbInsets [2]float32) float32 {
	return fmax(s.floatInsets()[0], cbInsets[0])
}

// borderRoom is the room between fit in the band s at y. Floats of one side alone that leave
// none, or reach past the block's other edge, leave room for a box of no width, as in
// Chrome. A left margin may reach past the block's own edge, but not past a float's.
func (c *floatContext) borderRoom(s segment, y float32, cbInsets, fit [2]float32) float32 {
	left := s.leftEdge(cbInsets)
	edge := c.width - fit[1]
	crossed := left > edge
	if crossed && c.holdsEmptyLine(y) {
		edge = left
	}
	room := edge - fit[0]
	if crossed || s.hasFloat[1] {
		return room
	}

	return fmax(room, 0)
}

// lineSlot is the room a line box of that height has at y between the floats and the
// block's own edges: where it starts and how wide it is, and, when a float narrows it,
// where the room next changes below y (none otherwise). The room is less than none beside a
// float that reaches past the block's other edge.
func (c *floatContext) lineSlot(y, height float32, cbInsets [2]float32) (float32, float32, float32) {
	insets := cbInsets
	next := none
	if c.active(y) {
		bottom := y + fmax(height, 0)
		first := none
		for _, s := range c.segments {
			if s.bottom <= y {
				continue
			}
			if s.top > y && s.top >= bottom {
				break
			}
			if !some(first) {
				first = s.bottom
			}
			for side := range 2 {
				if s.hasFloat[side] && s.insets[side] > insets[side] {
					insets[side] = s.insets[side]
					next = first
				}
			}
		}
	}
	for _, s := range c.flat {
		if s.top <= y || s.top >= y+height {
			continue
		}
		for side := range 2 {
			if s.hasFloat[side] && s.insets[side] > insets[side] {
				insets[side] = s.insets[side]
				next = fmin(or(next, s.top), s.top)
			}
		}
	}
	return insets[0], c.width - insets[0] - insets[1], next
}

// addFlat keeps the place of a float of no height, which one without width leaves free.
func (c *floatContext) addFlat(y float32, side floatSide, inset float32, wide bool) {
	if !wide {
		return
	}
	s := segment{top: y, bottom: y}
	s.insets[side], s.hasFloat[side] = inset, true
	c.flat = append(c.flat, s)
}

// holdsEmptyLine reports whether a line that needs no room stands at y whatever room it has:
// beside floats of one side alone, as in Chrome, none of the other reaching below y.
func (c *floatContext) holdsEmptyLine(y float32) bool {
	return c.reachesBelow(floatLeft, y) != c.reachesBelow(floatRight, y)
}

// reachesBelow reports whether a float of side reaches below y, one of no height included but
// none of no width, as Chrome counts them.
func (c *floatContext) reachesBelow(side floatSide, y float32) bool {
	return slices.ContainsFunc(c.floats[side], func(f placedFloat) bool {
		return f.width > 0 && f.y+f.height > y
	})
}

// floatWidths sums what a block's floats add to its intrinsic width: side by side under
// max-content or a width to fit in, the widest alone under min-content. run is the floats
// since the last block in the flow.
type floatWidths struct {
	avail        space
	run          []floatWidth
	contribution float32
	widest       float32
}

// floatWidth is the room a float takes, in the lines after it where among is set.
type floatWidth struct {
	width    float32
	side     floatSide
	clearing computed.Clear
	among    *lineFloat
}

func (f *floatWidths) add(w floatWidth) {
	w.width = fmax(w.width, 0)
	f.run = append(f.run, w)
	f.widest = fmax(f.widest, w.width)
}

// standAlone ends the run at a block or at the last child: its floats stand beside no line.
func (f *floatWidths) standAlone() {
	if f.avail.kind != minContent {
		f.contribution = fmax(f.contribution, sideBySide(f.run))
	}
	f.run = f.run[:0]
}

// standBeside ends the run at c, whose lines its floats stand on, and returns how wide
// they are together.
func (f *floatWidths) standBeside(c *inlineContent) float32 {
	wide := c.wideWith(f.run)
	f.run = f.run[:0]

	return wide
}

func (f *floatWidths) result() float32 {
	f.standAlone()
	if f.avail.definite() {
		return fmax(fmin(f.contribution, f.avail.v), f.widest)
	}

	return fmax(f.contribution, f.widest)
}

// sideBySide is how wide floats between blocks stand: a float that clears a side starts
// that side again.
func sideBySide(floats []floatWidth) float32 {
	var sides [2]float32
	var wide float32
	for _, f := range floats {
		if f.clearing == computed.ClearLeft || f.clearing == computed.ClearBoth {
			sides[floatLeft] = 0
		}
		if f.clearing == computed.ClearRight || f.clearing == computed.ClearBoth {
			sides[floatRight] = 0
		}
		sides[f.side] += f.width
		wide = fmax(wide, sides[floatLeft]+sides[floatRight])
	}

	return wide
}

// wideOnLine is how wide floats on one line stand: one that clears the side of the float
// before it starts a new row, as in Chrome, which does not ask about those further back.
func wideOnLine(floats []floatWidth) float32 {
	var row, wide float32
	for i, f := range floats {
		if i > 0 && clearsSide(f.clearing, floats[i-1].side) {
			row = 0
		}
		row += f.width
		wide = fmax(wide, row)
	}

	return wide
}

func clearsSide(c computed.Clear, side floatSide) bool {
	switch c {
	case computed.ClearBoth:
		return true
	case computed.ClearLeft:
		return side == floatLeft
	case computed.ClearRight:
		return side == floatRight
	case computed.ClearNone:
	}

	return false
}

// blockFormattingContext is what the blocks of one formatting context share: its floats.
type blockFormattingContext struct {
	floats *floatContext
}

// blockContext is one block's place in its formatting context, Taffy's BlockContext: nil
// stands for the root of a new one.
type blockContext struct {
	bfc *blockFormattingContext
	// y is the block's border top below the context's, insets its border box's sides in
	// from the context's, contentInsets its content box's.
	y             float32
	insets        [2]float32
	contentInsets [2]float32
	// floatHeight is how far down the floats under the block reach, from its border top.
	floatHeight float32
	root        bool
	// adjoining marks, by side, a float placed while the margins round it still collapse,
	// so its place may move with them: an element that clears it gets clearance whatever
	// its own place. topAdjoining is adjoining when the block's first content settled.
	adjoining       [2]bool
	topAdjoining    [2]bool
	hasTopAdjoining bool
}

func newRootContext() *blockContext {
	return &blockContext{bfc: &blockFormattingContext{floats: newFloatContext()}, floatHeight: negInf, root: true}
}

// sub makes child the context of a block under c: its border top y below c's, its sides
// insets further in, in c's formatting context.
func (c *blockContext) sub(child *blockContext, y float32, insets [2]float32) {
	in := [2]float32{c.insets[0] + insets[0], c.insets[1] + insets[1]}

	*child = blockContext{bfc: c.bfc, y: c.y + y, insets: in, contentInsets: in, floatHeight: negInf,
		adjoining: c.adjoining}
}

func (c *blockContext) setContentInset(l, r float32) {
	c.contentInsets = [2]float32{c.insets[0] + l, c.insets[1] + r}
}

func (c *blockContext) hasFloats() bool { return c.bfc.floats.has }

// floatsSeen is what a block's layout can read of its formatting
// context's floats from where it stands: the context's width and the
// block's insets in it, the floats adjoining, how far below its top each
// side's floats clear to, where cleared is set (a float still moving with
// the margins counts wherever it is, since clearing it is forced) and the
// segments reaching below where its content starts, measured from its top.
// A block that places no float lays out the same among the same.
type floatsSeen struct {
	width                 float32
	insets, contentInsets [2]float32
	adjoining             [2]bool
	cleared               [2]bool
	clears                [2]float32
	segments              []seenSegment
}

// seenSegment is a segment of the float context from a block's top.
type seenSegment struct {
	top, bottom float32
	insets      [2]float32
	hasFloat    [2]bool
}

// seenFrom is what a block laid out in c can read of the context's floats, its content
// reaching up to reach below its top: above it when its margins collapse through its
// top or it overflows there (reachOf). The floats are measured from the block's top.
func (c *blockContext) seenFrom(reach float32) *floatsSeen {
	f := c.bfc.floats
	from := c.y + reach
	s := &floatsSeen{width: f.width, insets: c.insets, contentInsets: c.contentInsets, adjoining: c.adjoining}
	for side := range 2 {
		bottom := f.clearBottoms[side]
		if some(bottom) && (bottom > from || c.adjoining[side]) {
			s.cleared[side] = true
			s.clears[side] = bottom - c.y
		}
	}
	s.see(f.segments, from, c.y)
	s.see(f.flat, from, c.y)

	return s
}

// see adds the bands that reach below from, measured from top.
func (s *floatsSeen) see(bands []segment, from, top float32) {
	for _, band := range bands {
		// a band ending above its own top, a float whose margins leave it less than
		// nothing tall, lies at its top: seen from there
		if band.bottom < from && band.top < from {
			continue
		}
		s.segments = append(s.segments, seenSegment{
			top:      band.top - top,
			bottom:   band.bottom - top,
			insets:   band.insets,
			hasFloat: band.hasFloat,
		})
	}
}

// same reports whether s and o see the same floats; nil sees none.
func (s *floatsSeen) same(o *floatsSeen) bool {
	if s == nil || o == nil {
		return s == o
	}
	if s.width != o.width || s.insets != o.insets || s.contentInsets != o.contentInsets ||
		s.adjoining != o.adjoining || s.cleared != o.cleared || s.clears != o.clears {
		return false
	}

	return slices.Equal(s.segments, o.segments)
}

func (c *blockContext) active(minY float32) bool { return c.bfc.floats.active(minY + c.y) }

func (c *blockContext) place(box size, minY float32, side floatSide, clearing computed.Clear, adjoins bool) point {
	if adjoins {
		c.adjoining[side] = true
	}
	p := c.bfc.floats.place(box, minY+c.y, c.contentInsets, side, clearing)
	p.y -= c.y
	p.x -= c.insets[0]
	c.floatHeight = fmax(c.floatHeight, p.y+box.h)
	return p
}

func (c *blockContext) findBFCSlot(minY float32, margins [2]float32, clearing computed.Clear, after int) bfcSlot {
	s := c.bfc.floats.findBFCSlot(minY+c.y, c.contentInsets, margins, clearing, after)
	s.y -= c.y
	s.x -= c.insets[0]
	s.edge -= c.insets[0]
	return s
}

// slotDown is slot narrowed to the room the floats leave all the way down a box h tall
// from its top: the bands below its own that start above the box's bottom narrow it too.
func (c *blockContext) slotDown(slot bfcSlot, h float32, margins [2]float32, clearing computed.Clear) bfcSlot {
	if slot.segment < 0 || !some(h) || h <= 0 {
		return slot
	}
	segments := c.bfc.floats.segments
	for i := slot.segment + 1; i < len(segments) && segments[i].top-c.y < slot.y+h; i++ {
		below := c.findBFCSlot(segments[i].top-c.y, margins, clearing, i-1)
		if below.segment < 0 {
			continue
		}
		slot.stretchWidth = fmin(slot.stretchWidth, below.stretchWidth)
		slot = c.narrowed(slot, below.x, below.edge, below.x+below.borderWidth)
	}

	return c.slotBesideFlat(slot, h)
}

// narrowed is slot held between left and right, where edge is left without the margin. One that
// had room keeps room for a box of no width beside floats of one side alone (borderRoom).
func (c *blockContext) narrowed(slot bfcSlot, left, edge, right float32) bfcSlot {
	slot.edge = fmax(slot.edge, edge)
	right = fmin(slot.x+slot.borderWidth, right)
	if slot.borderWidth >= 0 && c.bfc.floats.holdsEmptyLine(slot.y+c.y) {
		right = fmax(right, slot.edge)
	}
	slot.x = fmax(slot.x, left)
	slot.borderWidth = right - slot.x

	return slot
}

// slotBesideFlat is slot narrowed by the floats of no height that a box h tall would cross.
func (c *blockContext) slotBesideFlat(slot bfcSlot, h float32) bfcSlot {
	floats := c.bfc.floats
	for _, s := range floats.flat {
		if at := s.top - c.y; at <= slot.y || at >= slot.y+h {
			continue
		}
		in := s.floatInsets()
		left := in[0] - c.insets[0]
		slot = c.narrowed(slot, left, left, floats.width-in[1]-c.insets[0])
		slot.stretchWidth = fmin(slot.stretchWidth, slot.borderWidth)
	}

	return slot
}

// lineSlot is the float context's, from the block's border box.
func (c *blockContext) lineSlot(y, height float32) (float32, float32, float32) {
	x, w, next := c.bfc.floats.lineSlot(y+c.y, height, c.contentInsets)
	return x - c.insets[0], w, next - c.y
}

// roomToNeed is room, a line's at y, as far as what the line needs is held to it: none rather
// than less where an empty line stands there.
func (c *blockContext) roomToNeed(room, y float32) float32 {
	if room < 0 && c.bfc.floats.holdsEmptyLine(y+c.y) {
		return 0
	}

	return room
}

func (c *blockContext) clearedThreshold(clearing computed.Clear) float32 {
	return c.bfc.floats.clearedThreshold(clearing) - c.y
}

// pushesDown reports whether a float of that clear would start below y, where it clears a
// float that reaches lower or follows one that starts there.
func (c *blockContext) pushesDown(y float32, clearing computed.Clear) bool {
	floats := c.bfc.floats
	top := fmax(or(floats.ceiling, negInf), or(floats.clearedThreshold(clearing), negInf))

	return top-c.y > y+fitTolerance
}

// last is where the float placed last on side starts and ends, none without one.
func (c *blockContext) last(side floatSide) (float32, float32) {
	placed := c.bfc.floats.floats[side]
	if len(placed) == 0 {
		return none, none
	}
	last := placed[len(placed)-1]

	return last.y - c.y, last.y + last.height - c.y
}

func (c *blockContext) hasAdjoining(clearing computed.Clear) bool {
	switch clearing {
	case computed.ClearLeft:
		return c.adjoining[0]
	case computed.ClearRight:
		return c.adjoining[1]
	case computed.ClearBoth:
		return c.adjoining[0] || c.adjoining[1]
	case computed.ClearNone:
	}
	return false
}

// commitStrut notes content settled in the block: the floats before it no longer move
// with the margins after it.
func (c *blockContext) commitStrut() {
	if !c.hasTopAdjoining {
		c.topAdjoining, c.hasTopAdjoining = c.adjoining, true
	}
	c.adjoining = [2]bool{}
}

func (c *blockContext) topAdjoiningFloats() [2]bool {
	if c.hasTopAdjoining {
		return c.topAdjoining
	}
	return c.adjoining
}

// clone is a copy of the context that placing floats in leaves c as it was.
func (c *floatContext) clone() *floatContext {
	d := *c
	d.segments = slices.Clone(c.segments)
	d.flat = slices.Clone(c.flat)
	d.floats = [2][]placedFloat{slices.Clone(c.floats[0]), slices.Clone(c.floats[1])}
	return &d
}

// lineFloat is a float after content in a block's lines: placed as its lines are broken,
// on the line its place in the text falls on where it fits beside what stands before it
// there, below that line otherwise.
type lineFloat struct {
	node *node
	// run is the run the float stands before in its content's runs.
	run int
	// pending is set while its block's layout places it among the lines, with its margin
	// box and the context the lines start from; at is then its margin box's corner from
	// the lines' block, line the line it stands on, their number after them all, and
	// first marks one on their first line.
	pending  bool
	box      size
	side     floatSide
	clearing computed.Clear
	placed   bool
	at       point
	line     int
	first    bool
}

// floatsFrom is what the floats of the context were before the lines of a block whose
// pending floats they place: each breaking of its lines starts from it again.
type floatsFrom struct {
	floats      *floatContext
	floatHeight float32
}

// pendingFloats reports floats placed among c's lines.
func (c *inlineContent) pendingFloats() bool {
	return c != nil && len(c.lineFloats) > 0 && c.lineFloats[0].pending
}

// wideWith is how wide c wants to be with floats on its lines: each counts with the line it
// stands on, up to the next forced break, and those before any content with the first.
func (c *inlineContent) wideWith(floats []floatWidth) float32 {
	wide := c.allWide
	for from := 0; from < len(floats); {
		row := c.rowOf(floats[from].among)
		to := from + 1
		for to < len(floats) && c.rowOf(floats[to].among) == row {
			to++
		}
		wide = fmax(wide, c.rowWidth(row)+wideOnLine(floats[from:to]))
		from = to
	}

	return wide
}

// rowOf is the number of forced breaks before f, none for a float before any content.
func (c *inlineContent) rowOf(f *lineFloat) int {
	if f == nil {
		return 0
	}

	return c.breaksBefore(0, c.pieceOf(f.run))
}

// breaksBefore is the number of forced breaks among the pieces from up to to.
func (c *inlineContent) breaksBefore(from, to int) int {
	breaks := 0
	for _, p := range c.pieces[from:to] {
		if p.kind == newline {
			breaks++
		}
	}

	return breaks
}

// rowWidth is how wide the line after k forced breaks is where nothing wraps.
func (c *inlineContent) rowWidth(k int) float32 {
	switch {
	case k < len(c.rows):
		return c.rows[k]
	case k == 0:
		return c.allWide
	}

	return 0
}

// pieceOf is the first piece of run r or after it, len(pieces) past the last.
func (c *inlineContent) pieceOf(r int) int {
	return sort.Search(len(c.pieces), func(i int) bool { return c.pieces[i].run >= r })
}

// widthBefore is how far line l reaches before piece k, the spaces it would end in left
// out: the room what stands before a float there takes.
func (c *inlineContent) widthBefore(l line, k int) float32 {
	at := c.penOn(l, 0)
	held := -1
	for j := l.from; j < min(k, l.to); j++ {
		p := c.pieces[j]
		if p.kind == gap || p.kind == tab {
			if held < 0 {
				held = j
			}
			continue
		}
		if p.kind == edge && p.width == 0 {
			continue
		}
		for ; held >= 0 && held < j; held++ {
			at.step(c.pieces[held], 0)
		}
		held = -1
		at.step(p, 0)
	}
	return at.end()
}
