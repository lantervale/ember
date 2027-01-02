package layout

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// A vertical writing mode is laid out turned: the algorithms, all written for horizontal
// lines, lay a box whose lines run down it out in its frame, where x runs along its lines
// (down, or up for sideways-lr) and y across them, from the side its blocks start on. Each
// node's style is its own turned into the frame of its parent's content (turnStyle), and
// a node of another frame than its parent's, an orthogonal flow, lays its content out in
// its own (node.inner): its size is asked for and given across. Writing the boxes turns
// each one back from its parent's frame into the page's (turnRect).

// turnKey is a style turned into a frame.
type turnKey struct {
	st   *computed.Computed
	mode computed.WritingMode
}

// turned is st in the frame of mode, one copy each, kept from layout to layout with the
// nodes, so a node's style stays the same pointer while its element's does.
func (t *tree) turned(st *computed.Computed, mode computed.WritingMode) *computed.Computed {
	if !mode.Vertical() {
		return st
	}
	k := turnKey{st, mode}
	if s, ok := t.turns[k]; ok {
		return s
	}
	if t.turns == nil {
		t.turns = map[turnKey]*computed.Computed{}
	}
	s, ok := t.prevTurns[k]
	if !ok {
		s = turnStyle(st, mode)
	}
	t.turns[k] = s
	return s
}

// turnStyle is st as the frame of mode has it: its sizes across, its sides those of the
// frame, where top is the side its blocks start from and left the one its lines do.
func turnStyle(st *computed.Computed, mode computed.WritingMode) *computed.Computed {
	c := st.Clone()
	c.Inset = turnSides(st.Inset, mode)
	c.Margin = turnSides(st.Margin, mode)
	c.Padding = turnSides(st.Padding, mode)
	c.Border = turnSides(st.Border, mode)
	c.Size = computed.Size[computed.Length]{Width: st.Size.Height, Height: st.Size.Width}
	c.MinSize = computed.Size[computed.Length]{Width: st.MinSize.Height, Height: st.MinSize.Width}
	c.MaxSize = computed.Size[computed.Length]{Width: st.MaxSize.Height, Height: st.MaxSize.Width}
	c.ContainIntrinsic = computed.Size[computed.IntrinsicSize]{Width: st.ContainIntrinsic.Height,
		Height: st.ContainIntrinsic.Width}
	c.Overflow = computed.Size[computed.Overflow]{Width: st.Overflow.Height, Height: st.Overflow.Width}
	c.ScrollbarWidth, c.ScrollbarHeight = st.ScrollbarHeight, st.ScrollbarWidth
	c.BorderSpacing = [2]float32{st.BorderSpacing[1], st.BorderSpacing[0]}
	c.AspectRatio.W, c.AspectRatio.H = st.AspectRatio.H, st.AspectRatio.W
	c.Anchoring.Area = turnArea(st.Anchoring.Area, mode)
	if len(st.Anchoring.Tries) > 0 {
		c.Anchoring.Tries = make([]*computed.Computed, len(st.Anchoring.Tries))
		for i, try := range st.Anchoring.Tries {
			c.Anchoring.Tries[i] = turnStyle(try, mode)
		}
	}
	return c
}

// frameSide is the page's side or size s an anchor function names in the frame of mode.
func frameSide(s computed.AnchorSide, mode computed.WritingMode) computed.AnchorSide {
	if !mode.Vertical() {
		return s
	}
	if s == computed.AnchorWidth || s == computed.AnchorHeight {
		return computed.AnchorWidth + computed.AnchorHeight - s
	}
	page := computed.Sides[computed.AnchorSide]{Top: computed.AnchorTop, Right: computed.AnchorRight,
		Bottom: computed.AnchorBottom,
		Left:   computed.AnchorLeft}
	framed := turnSides(page, mode)
	sides := [4]computed.AnchorSide{computed.AnchorTop, computed.AnchorRight, computed.AnchorBottom, computed.AnchorLeft}
	for i, side := range [4]computed.AnchorSide{framed.Top, framed.Right, framed.Bottom, framed.Left} {
		if s == side {
			return sides[i]
		}
	}
	return s
}

// turnArea is the page's position-area a in the frame of mode.
func turnArea(a computed.PositionArea, mode computed.WritingMode) computed.PositionArea {
	if !a.Set {
		return a
	}
	flip := func(s computed.AreaSpan) computed.AreaSpan { return computed.AreaSpan{From: 2 - s.To, To: 2 - s.From} }
	switch mode {
	case computed.VerticalRL, computed.SidewaysRL:
		a.X, a.Y = a.Y, flip(a.X)
	case computed.VerticalLR:
		a.X, a.Y = a.Y, a.X
	case computed.SidewaysLR:
		a.X, a.Y = flip(a.Y), a.X
	case computed.HorizontalTB:
	}
	return a
}

// turnSides is the page's sides s in the frame of mode.
func turnSides[T any](s computed.Sides[T], mode computed.WritingMode) computed.Sides[T] {
	switch mode {
	case computed.VerticalRL, computed.SidewaysRL:
		return computed.Sides[T]{Top: s.Right, Bottom: s.Left, Left: s.Top, Right: s.Bottom}
	case computed.VerticalLR:
		return computed.Sides[T]{Top: s.Left, Bottom: s.Right, Left: s.Top, Right: s.Bottom}
	case computed.SidewaysLR:
		return computed.Sides[T]{Top: s.Left, Bottom: s.Right, Left: s.Bottom, Right: s.Top}
	case computed.HorizontalTB:
	}
	return s
}

// outerFrame is the frame of the content of parent, where a node of physical style st
// stands: the root's own, as the initial containing block takes its writing mode.
func outerFrame(parent *node, st *computed.Computed) computed.WritingMode {
	if parent == nil {
		return st.Mode
	}
	return frameOf(parent)
}

// frameOf is the frame n lays its content out in: its writing mode's.
func frameOf(n *node) computed.WritingMode {
	if n == nil || n.box.Style == nil {
		return computed.HorizontalTB
	}
	return n.box.Style.Mode
}

// pageEdges are edges e of the frame of mode on the page.
func pageEdges(e rect, mode computed.WritingMode) rect {
	switch mode {
	case computed.VerticalRL, computed.SidewaysRL:
		return rect{t: e.l, b: e.r, r: e.t, l: e.b}
	case computed.VerticalLR:
		return rect{t: e.l, b: e.r, l: e.t, r: e.b}
	case computed.SidewaysLR:
		return rect{b: e.l, t: e.r, l: e.t, r: e.b}
	case computed.HorizontalTB:
	}
	return e
}

// frameEdges are the page's edges e in the frame of mode.
func frameEdges(e rect, mode computed.WritingMode) rect {
	s := turnSides(computed.Sides[float32]{Top: e.t, Right: e.r, Bottom: e.b, Left: e.l}, mode)
	return rect{t: s.Top, r: s.Right, b: s.Bottom, l: s.Left}
}

// turnRect is r, in a box of size in of the frame of mode, on the page.
func turnRect(r geom.Rect, in size, mode computed.WritingMode) geom.Rect {
	switch mode {
	case computed.VerticalRL, computed.SidewaysRL:
		return geom.Rect{X: in.h - r.Y - r.H, Y: r.X, W: r.H, H: r.W}
	case computed.VerticalLR:
		return geom.Rect{X: r.Y, Y: r.X, W: r.H, H: r.W}
	case computed.SidewaysLR:
		return geom.Rect{X: r.Y, Y: in.w - r.X - r.W, W: r.H, H: r.W}
	case computed.HorizontalTB:
	}
	return r
}

// unturnRect is r, in a box of size on the page, in the frame of mode.
func unturnRect(r geom.Rect, on size, mode computed.WritingMode) geom.Rect {
	switch mode {
	case computed.VerticalRL, computed.SidewaysRL:
		return geom.Rect{X: r.Y, Y: on.w - r.X - r.W, W: r.H, H: r.W}
	case computed.VerticalLR:
		return geom.Rect{X: r.Y, Y: r.X, W: r.H, H: r.W}
	case computed.SidewaysLR:
		return geom.Rect{X: on.h - r.Y - r.H, Y: r.X, W: r.H, H: r.W}
	case computed.HorizontalTB:
	}
	return r
}

// across reports two frames whose lines run on other axes.
func across(a, b computed.WritingMode) bool { return a.Vertical() != b.Vertical() }

func (s size) across() size { return size{s.h, s.w} }

func (s spaces) across() spaces { return spaces{s.h, s.w} }

// rectOf and fromRect convert between a box's space and a rect's edges.
func rectOf(r rect) geom.Rect { return geom.Rect{X: r.l, Y: r.t, W: r.r - r.l, H: r.b - r.t} }

func fromRect(r geom.Rect) rect { return rect{l: r.X, t: r.Y, r: r.X + r.W, b: r.Y + r.H} }

// reframe is r, in a box of size in in the frame from, in the frame to.
func reframe(r rect, in size, from, to computed.WritingMode) rect {
	on := in
	if from.Vertical() {
		on = in.across()
	}
	page := turnRect(rectOf(r), in, from)
	return fromRect(unturnRect(page, on, to))
}

// reversedIn is which axes of the frame to scroll from their end, given those of the
// frame from.
func reversedIn(rev [2]bool, from, to computed.WritingMode) [2]bool {
	page := rev
	switch from {
	case computed.VerticalRL, computed.SidewaysRL:
		page = [2]bool{!rev[1], rev[0]}
	case computed.VerticalLR:
		page = [2]bool{rev[1], rev[0]}
	case computed.SidewaysLR:
		page = [2]bool{rev[1], !rev[0]}
	case computed.HorizontalTB:
	}
	switch to {
	case computed.VerticalRL, computed.SidewaysRL:
		return [2]bool{page[1], !page[0]}
	case computed.VerticalLR:
		return [2]bool{page[1], page[0]}
	case computed.SidewaysLR:
		return [2]bool{!page[1], page[0]}
	case computed.HorizontalTB:
	}
	return page
}

// inner is the style n lays its own content out with, in its own frame, when it isn't
// the one its parent sees: n stands in another frame than its parent's.
func (t *tree) frame(n *node, physical *computed.Computed, outer computed.WritingMode) {
	n.st = t.turned(physical, outer)
	n.inner, n.across = nil, false
	if mode := physical.Mode; mode != outer && (mode.Vertical() || outer.Vertical()) {
		if in := t.turned(physical, mode); in != n.st {
			n.inner = in
		}
		n.across = across(mode, outer)
	}
}

// reframe has n stand in the frame mode, as though its parent's content were in it, until
// the function it returns puts it back.
func (t *tree) reframe(n *node, mode computed.WritingMode) func() {
	st, inner, acrossed := n.st, n.inner, n.across
	t.frame(n, n.box.Style, mode)
	n.cache.clear()
	return func() {
		n.st, n.inner, n.across = st, inner, acrossed
		n.cache.clear()
	}
}

// paddedIn is st with its padding in percent worked out as shares of width, how long the lines
// of its container are. In its own frame an orthogonal flow sees that as its parent's height.
func paddedIn(st *computed.Computed, width float32) *computed.Computed {
	sides := st.Padding
	if !hasPercent(sides.Top) && !hasPercent(sides.Right) && !hasPercent(sides.Bottom) && !hasPercent(sides.Left) {
		return st
	}

	padding := edges(sides, width)
	padded := st.Clone()
	padded.Padding.Top = computed.Px(padding.t)
	padded.Padding.Right = computed.Px(padding.r)
	padded.Padding.Bottom = computed.Px(padding.b)
	padded.Padding.Left = computed.Px(padding.l)

	return padded
}

// unlimitLength takes the content keywords from the least and the greatest width of st, which its
// length keeps to already.
func unlimitLength(st *computed.Computed) {
	if contentKeyword(st.MinSize.Width) {
		st.MinSize.Width = computed.Length{Kind: computed.Auto}
	}
	if contentKeyword(st.MaxSize.Width) {
		st.MaxSize.Width = computed.Length{Kind: computed.None}
	}
}

// turnedLayout lays out n, whose content is in another frame than its parent's: in its
// own, with its own style, the space it is given and the size it takes turned across
// when the two frames' lines run on other axes.
func (t *tree) turnedLayout(n *node, in input) output {
	outer := n.st
	n.st, n.inside = n.inner, true
	defer func() { n.st, n.inside = outer, false }()
	from, to := frameOf(n), frameOf(n.parent)
	if n.placer != nil {
		to = frameOf(n.placer)
	}
	if !n.across {
		out := t.computeChildIn(n, in, nil)
		out.overflow = t.reframeOverflow(n, out, from, to)
		return out
	}
	padded := paddedIn(n.inner, in.parent.w)
	placed := outOfFlow(n.st.Position) && padded != n.inner
	if !placed {
		n.st = padded
	}
	tin := in
	tin.known, tin.parent, tin.avail = in.known.across(), in.parent.across(), in.avail.across()
	// the length of its lines is its width in its own frame: what it holds may take a share of
	// it as soon as it is known
	tin.knownIsDefinite = bools{in.knownIsDefinite.h || some(tin.known.w), in.knownIsDefinite.w}
	switch in.axis {
	case axisHorizontal:
		tin.axis = axisVertical
	case axisVertical:
		tin.axis = axisHorizontal
	case axisBoth:
	}
	tin.collapsible, tin.clamp = [2]bool{}, clampIn{}
	tin.avail.w = t.roomAlong(n, tin.parent, tin.avail.w, from, in.axis != axisHorizontal)
	if !some(tin.known.h) {
		// the room its parent's lines leave is no block size it fills: an orthogonal
		// flow's blocks take their content's, as Chrome's
		tin.avail.h = maxContentSpace
	}
	if placed {
		// Chrome finds how long a placed box is with its padding as shares of its container's
		// height, and lays it out at that length with shares of its width
		tin.known.w = t.placedLength(n, tin)
		tin.knownIsDefinite.w = true
		unlimitLength(padded)
	}
	n.st = padded
	if in.axis == axisHorizontal && !some(tin.known.w) && !outOfFlow(n.st.Position) {
		// it is as wide as its lines are at the length they come to, of which what it holds
		// may take a share
		tin.known.w = stretchedAlong(n, tin.parent, from)
		if !some(tin.known.w) {
			tin.known.w = t.lengthIn(n, tin)
		}
		tin.knownIsDefinite.w = true
	}
	out := t.computeChildIn(n, tin, nil)

	return t.turnedBack(n, out, outer.Margin, in.parent.w, from, to)
}

// turnedBack is out, the layout of n in its own frame from, as its parent's frame to has it, with
// n's margins resolved against basis.
func (t *tree) turnedBack(n *node, out output, margin computed.Sides[computed.Length], basis float32,
	from, to computed.WritingMode) output {
	turnedOut := out
	turnedOut.size = out.size.across()
	turnedOut.overflow = t.reframeOverflow(n, out, from, to)
	turnedOut.firstBaseline, turnedOut.lastBaseline = none, none
	for i, b := range [2]float32{out.firstBaseline, out.lastBaseline} {
		turnedOut.across[i] = none
		if some(b) {
			turnedOut.across[i] = reframe(rect{t: b, b: b}, out.size, from, to).l
		}
	}
	turnedOut.topMargin = marginFrom(resolveOrZero(margin.Top, basis))
	turnedOut.bottomMargin = marginFrom(resolveOrZero(margin.Bottom, basis))
	turnedOut.collapsesThrough, turnedOut.lines, turnedOut.clamped = false, 0, false
	turnedOut.oof = nil
	for _, c := range out.oof {
		turnedOut.oof = append(turnedOut.oof, turnCandidate(c, out.size, from, to))
	}
	if a := out.area; a != nil {
		r := reframe(fromRect(geom.Rect{X: a.offset.x, Y: a.offset.y, W: a.size.w, H: a.size.h}), out.size, from, to)
		turnedOut.area = &oofArea{size: size{r.r - r.l, r.b - r.t}, offset: point{r.l, r.t}}
	}
	return turnedOut
}

// lengthIn is how long the lines of n come to in the layout in asks of it, in its own frame.
func (t *tree) lengthIn(n *node, in input) float32 {
	in.run, in.axis = computeSize, axisHorizontal

	return t.computeChildIn(n, in, nil).size.w
}

// placedLength is how long the lines of n, a placed box, are in the layout in asks of it: the
// length it is given, else what they come to, between its least and its greatest.
func (t *tree) placedLength(n *node, in input) float32 {
	if !some(in.known.w) {
		return t.lengthIn(n, in)
	}
	if n.limiting || !hasContentLimit(n.st) {
		return in.known.w
	}
	n.limiting = true
	defer func() { n.limiting = false }()

	lowest, highest := t.contentLimits(n, in, none)

	return mClamp(in.known.w, lowest.w, highest.w)
}

// stretchedAlong is how long the lines of n are where it stretches over its row in a grid, or
// over the size the grid's style sets, in a container of parent: none for any other box.
func stretchedAlong(n *node, parent size, mode computed.WritingMode) float32 {
	if !inGrid(n) || n.st.Size.Width.Kind != computed.Auto {
		return none
	}
	st := n.box.Style
	align := st.AlignSelf
	if align == computed.AlignAuto {
		align = n.parent.box.Style.AlignItems
	}
	if normalToStretch(align) != computed.AlignStretch || n.st.Margin.Left.Kind == computed.Auto ||
		n.st.Margin.Right.Kind == computed.Auto {
		return none
	}

	parent.w = or(parent.w, sizeAlong(n.parent, mode))
	margins := edges(n.st.Margin, parent.h).horizontal()
	length := mMax(mSub(parent.w, margins), 0)
	lowest, highest := boundsAlong(n, parent)

	return mClamp(length, lowest, highest)
}

// inGrid reports an item of a grid in its flow.
func inGrid(n *node) bool {
	return n.parent != nil && n.parent.isGrid() && inFlow(n)
}

// roomAlong is the room for the lines of n, an orthogonal flow of mode, in a container of
// parent that leaves it avail: what its content asks for where its size along them is a
// keyword of it, else the parent's own length or what its style gives (lengthFor), as
// Chrome's, without n's margins. measured is set where it is the length of the lines n is
// asked for, as a grid and a flex column do to share their own out by it.
func (t *tree) roomAlong(n *node, parent size, avail space, mode computed.WritingMode, measured bool) space {
	measured = measured && !avail.definite() && inFlow(n)
	if measured && inFlexColumn(n) && avail.kind == minContent {
		// the least it shrinks to, whatever length it asks for itself
		return avail
	}

	shares := measured && t.sharesByLines(n, parent, mode)
	length := or(parent.w, t.lengthFor(n, mode))
	if !some(parent.w) && boundsByShare(n, mode, measured) {
		parent.w = length
	}
	switch n.st.Size.Width.Kind {
	case computed.MinContent:
		return t.boundedRoom(n, parent, minContentSpace)
	case computed.MaxContent:
		return t.boundedRoom(n, parent, maxContentSpace)
	case computed.Auto, computed.Fixed, computed.FitContent, computed.Stretch, computed.Fr, computed.None:
	}
	lowest, highest := boundsAlong(n, parent)
	if avail.definite() {
		return def(mClamp(avail.v, lowest, highest))
	}
	if shares {
		return askedWithin(avail, highest)
	}

	length = or(length, maxAlong(n.parent, mode))
	if !some(length) {
		// nothing bounds the lines in a grid of no length
		return askedWithin(maxContentSpace, highest)
	}
	margins := edges(n.st.Margin, parent.h).horizontal()
	room := fmax(length-margins, 0)

	return def(mClamp(room, lowest, highest))
}

// sharesByLines reports whether n's container shares its length out by how long n's lines are:
// a flex column does, but for a fit-content item, and a grid whose rows are not as long as its
// max size lets them be.
func (t *tree) sharesByLines(n *node, parent size, mode computed.WritingMode) bool {
	if n.parent != nil && n.parent.isGrid() {
		return !some(parent.w) && !some(maxAlong(n.parent, mode))
	}

	return inFlexColumn(n) && n.st.Size.Width.Kind != computed.FitContent
}

// lengthFor is how long the lines of n may be by the style of its parent, whose length along
// them its layout does not know yet: the size it sets, else what lengthLeft gives, but none in
// a grid.
func (t *tree) lengthFor(n *node, mode computed.WritingMode) float32 {
	set := sizeAlong(n.parent, mode)
	if some(set) || inGrid(n) {
		return set
	}

	return t.lengthLeft(boundingParent(n), mode)
}

// boundsByShare reports whether a bound of n in percent, in a parent of no length its layout
// knows, is a share of what lengthFor gives, as in Chrome: not for a box out of the flow, nor
// where the parent's own size is one in percent, nor as a grid shares its rows out.
func boundsByShare(n *node, mode computed.WritingMode, measured bool) bool {
	set := n.parent.box.Style.Size.Width
	if mode.Vertical() {
		set = n.parent.box.Style.Size.Height
	}

	if outOfFlow(n.st.Position) || hasPercent(set) {
		return false
	}

	return !measured || !n.parent.isGrid()
}

// askedWithin is asked, what a container asks of the lines of its item, or the item's max size
// along them where it has one and they are to be as long as they get.
func askedWithin(asked space, highest float32) space {
	if asked.kind == maxContent && some(highest) {
		return def(highest)
	}

	return asked
}

// boundingParent is the box whose max size bounds n's lines: its parent, none where Chrome has
// an anonymous block between the two, which has no max size. It has one round what stands
// among words beside a block, and round a block in an inline element.
func boundingParent(n *node) *node {
	parent, wrapped := n.parent, false
	if parent != nil && parent.box.Kind == box.AnonymousBlock {
		parent, wrapped = parent.parent, true
	}
	if parent == nil {
		return nil
	}

	amongWords := wrapped || n.inLines != nil
	inInlineElement := n.box.Node != nil && inFlowBlock(n.box.Node) && inInline(n.box.Node)
	if amongWords && !holdsLinesAlone(parent) || inInlineElement {
		return nil
	}

	return parent
}

// holdsLinesAlone reports whether n holds no block in its flow: lines, with what stands out
// of the flow.
func holdsLinesAlone(n *node) bool {
	if n.inline != nil {
		return true
	}

	return flowsBlocks(n) && !slices.ContainsFunc(n.kids, func(k *node) bool {
		return inFlow(k) && k.box.Kind != box.AnonymousBlock && k.st.Display != computed.DisplayNone
	})
}

// lengthLeft is how long lines of mode may be in parent, which has no length of its own along
// them, none for no such box: as the initial containing block, or as parent's max size where
// that is less. As in Chrome, neither its min size nor the boxes round it count.
func (t *tree) lengthLeft(parent *node, mode computed.WritingMode) float32 {
	length := t.icbAlong(mode)
	if parent == nil {
		return length
	}

	return fmax(mMin(length, maxAlong(parent, mode)), 0)
}

// sizeAlong and maxAlong are the size and the max size of n's content box along lines of mode,
// none for no such size or one in percent: what the boxes further out set is no part of what n
// keeps of its last layout.
func sizeAlong(n *node, mode computed.WritingMode) float32 {
	return contentAlong(n, resolveSize(n.box.Style.Size, noSize), mode)
}

func maxAlong(n *node, mode computed.WritingMode) float32 {
	return contentAlong(n, resolveMaxSize(n.box.Style, noSize), mode)
}

// contentAlong is how long n's content box is along lines of mode in a box of styled, as its
// style's box-sizing counts it.
func contentAlong(n *node, styled size, mode computed.WritingMode) float32 {
	st := n.box.Style
	border := edges(st.Padding, none).add(n.borders()).sum()
	outside := border.sub(boxSizingAdjustment(st, border))
	content := styled.mSub(outside)
	if mode.Vertical() {
		return content.h
	}

	return content.w
}

// boundedRoom is room, what n's content asks for along its lines, or the min or max size that
// cuts the size it comes to: the lines break there, as in Chrome.
func (t *tree) boundedRoom(n *node, parent size, room space) space {
	lowest, highest := boundsAlong(n, parent)
	if !some(lowest) && !some(highest) {
		return room
	}

	// a grid or a flex container is measured within its bounds
	asked := t.contentWidth(n, n.st.Size.Width, parent, adjustmentOf(n, parent), none)
	bounded := mClamp(asked, lowest, highest)
	if bounded == lowest || bounded == highest {
		return def(bounded)
	}

	return room
}

// boundsAlong are the min and max sizes of n along its lines, of its border box, in a
// container of parent: none for one it has not.
func boundsAlong(n *node, parent size) (float32, float32) {
	adj := adjustmentOf(n, parent)
	lowest := resolveMinSize(n.st, parent).mAdd(adj)
	highest := resolveMaxSize(n.st, parent).mAdd(adj)

	return lowest.w, highest.w
}

// adjustmentOf is what n's sizes leave out of its border box in a container of parent.
func adjustmentOf(n *node, parent size) size {
	border := edges(n.st.Padding, parent.w).add(n.borders()).sum()

	return boxSizingAdjustment(n.st, border)
}

// icbAlong is the length of the initial containing block along the lines of mode.
func (t *tree) icbAlong(mode computed.WritingMode) float32 {
	if mode.Vertical() {
		return t.icb.h
	}
	return t.icb.w
}

// reframeOverflow is the scrollable overflow of out, n's layout in the frame from, in
// the frame to, n's style being its own one.
func (t *tree) reframeOverflow(n *node, out output, from, to computed.WritingMode) overflowRect {
	o := out.overflow
	if from == to || o.rect == (rect{}) && o.reversed == [2]bool{} {
		return o
	}
	g := n.ownGutter()
	port := out.size.sub(n.borders().sum()).sub(size{g.x, g.y})
	r := o.rect
	if e := gutterEdges(n.st, g); !n.st.GutterStable && (e.l > 0 || e.t > 0) {
		// o counts from inside the border, the bars on the frame's starting sides
		// included, which are no overflow: the page's starts past them (a stable
		// gutter's range is found from it as it is, verticalScrollRange)
		r = rect{l: r.l - e.l, r: r.r - e.l, t: r.t - e.t, b: r.b - e.t}
		if o.rect.l >= 0 {
			r.l = 0
		}
		if o.rect.t >= 0 {
			r.t = 0
		}
	}
	return overflowRect{rect: reframe(r, port, from, to), reversed: reversedIn(o.reversed, from, to)}
}

// turnCandidate is c, an out-of-flow box placed in a box of size in of the frame from,
// in the frame to.
func turnCandidate(c oofCandidate, in size, from, to computed.WritingMode) oofCandidate {
	r := reframe(rect{l: c.x.area.start, r: c.x.area.end, t: c.y.area.start, b: c.y.area.end}, in, from, to)
	x, y := c.x, c.y
	if across(from, to) {
		x, y = y, x
	}
	x.area, y.area = span{r.l, r.r}, span{r.t, r.b}
	flip := reversedIn([2]bool{}, from, to)
	if flip[0] {
		x.align = x.align.flipped()
	}
	if flip[1] {
		y.align = y.align.flipped()
	}
	c.x, c.y = x, y
	return c
}

// flipped is a, aligned in an area whose axis runs the other way.
func (a staticAlign) flipped() staticAlign {
	a.keyword, a.fallback = a.keyword.flipped(), a.fallback.flipped()
	return a
}

func (e staticEdge) flipped() staticEdge {
	switch e {
	case edgeStart:
		return edgeEnd
	case edgeEnd:
		return edgeStart
	case edgeCenter:
	}
	return e
}

// turnPlaced is p, a node's layout in the frame from, in the frame to: its place left as
// it is, which only its parent's frame gives.
func turnPlaced(p placed, from, to computed.WritingMode) placed {
	if from == to {
		return p
	}
	q := p
	q.border = frameEdges(pageEdges(p.border, from), to)
	q.padding = frameEdges(pageEdges(p.padding, from), to)
	q.margin = frameEdges(pageEdges(p.margin, from), to)
	if across(from, to) {
		q.size, q.scrollbar = p.size.across(), p.scrollbar.across()
	}
	port := p.size.sub(p.border.sum()).sub(p.scrollbar)
	q.overflow = overflowRect{rect: reframe(p.overflow.rect, port, from, to),
		reversed: reversedIn(p.overflow.reversed, from, to)}
	return q
}

// turnBroken turns b, a box columns cut written at at in the frame of mode, inside a box
// of size in of that frame, onto the page: its place, the union of its parts, and them.
func turnBroken(b *box.Box, at geom.Vec2, in size, mode computed.WritingMode) {
	if !mode.Vertical() || !b.Broken {
		return
	}
	u := size{b.Size.X, b.Size.Y}
	r := turnRect(geom.Rect{X: at.X, Y: at.Y, W: u.w, H: u.h}, in, mode)
	b.Pos, b.Size = geom.Vec2{X: r.X, Y: r.Y}, geom.Vec2{X: r.W, Y: r.H}
	for i, p := range b.Fragments {
		b.Fragments[i] = turnRect(p, u, mode)
	}
}

// acrossLine is r, a rectangle standing on one of c's lines in the frame of mode, as the
// page shows it: mirrored across its line in vertical-lr, whose lines stack from the left
// while the glyphs' tops still face right.
func (c *inlineContent) acrossLine(r geom.Rect, mode computed.WritingMode) geom.Rect {
	if mode != computed.VerticalLR {
		return r
	}

	mid := r.Y + r.H/2
	for _, l := range c.lineBoxes {
		if mid >= l.start && mid <= l.end {
			r.Y = l.start + l.end - r.Y - r.H

			return r
		}
	}

	return r
}

// turnLines turns the lines of c, written in the frame of mode inside its owner's box of
// size in, onto the page: each run's fragments, the rectangles of its runs and spans, its
// marker and its first line's background. Each fragment's Baseline is then the x its
// baseline stands at. In vertical-lr the lines stack from the left while the glyphs'
// tops still face right: what stands on each line is mirrored across it first.
func turnLines(c *inlineContent, in size, mode computed.WritingMode, runRects []geom.Rect) {
	turn := func(r geom.Rect) geom.Rect { return turnRect(c.acrossLine(r, mode), in, mode) }
	for _, r := range c.runs {
		if r.atomic != nil {
			continue
		}
		for j := range r.box.Lines {
			f := &r.box.Lines[j]
			y := f.Baseline
			if mode == computed.VerticalLR {
				y = 2*f.Rect.Y + f.Rect.H - y
			}
			f.Baseline = turnRect(geom.Rect{Y: y}, in, mode).X
			f.Rect = turnRect(f.Rect, in, mode)
		}
	}
	for i, r := range runRects {
		runRects[i] = turnRect(r, in, mode)
	}
	parts := &c.parts
	for k := range c.spans {
		lines := parts.lines[k]
		if len(lines) == 0 {
			if parts.seen[k] {
				parts.rects[k] = turn(parts.rects[k])
			}
			continue
		}
		for i, part := range lines {
			lines[i].r = turn(part.r)
		}
		u := lines[0].r
		for _, part := range lines[1:] {
			u = roundParts(u, part.r, true)
		}
		parts.rects[k] = u
	}
	for _, b := range []*box.Box{c.marker, c.back} {
		if b != nil {
			r := turn(geom.Rect{X: b.Pos.X, Y: b.Pos.Y, W: b.Size.X, H: b.Size.Y})
			b.Pos, b.Size = geom.Vec2{X: r.X, Y: r.Y}, geom.Vec2{X: r.W, Y: r.H}
		}
	}
}

// turnPicture turns the natural size and proportions of a replaced node into its own
// frame, the one it is sized in whatever its parent's or its containing block's.
func (n *node) turnPicture() {
	n.natural, n.shape = turnPicture(n.natural, n.shape, n.box.Style.Mode)
}

// turnPicture is a picture's natural size and proportions in the frame of mode.
func turnPicture(natural size, shape box.Intrinsic, mode computed.WritingMode) (size, box.Intrinsic) {
	if !mode.Vertical() {
		return natural, shape
	}
	shape.Width, shape.Height = shape.Height, shape.Width
	if shape.Ratio > 0 {
		shape.Ratio = 1 / shape.Ratio
	}
	return natural.across(), shape
}

// advance is the length of text s of style st along its line: in vertical lines each
// cluster standing upright takes its vertical advance (box.Upright).
func advance(fonts box.Fonts, st *computed.Computed, s string) float32 {
	if !st.Stands() {
		return fonts.Advance(st.Font, s)
	}
	var w float32
	computed.Oriented(s, st.Orientation, func(part string, upright bool) {
		if upright {
			a, _ := box.Upright(fonts, st.Font, part)
			w += a
			return
		}
		w += fonts.Advance(st.Font, part)
	})
	return w
}
