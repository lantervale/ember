package layout

import (
	"math"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// alignment is an align-* or justify-* value with its overflow safety.
type alignment struct {
	keyword computed.Align
	safe    bool
	unsafe  bool
}

// sided is k, the self-alignment of item in container along a, the container's inline
// axis (horizontal) or block axis (vertical), with its side resolved: self-start and
// self-end are the container's start or end where item's own start or end stands, left
// and right its start or end where the line's left or right does. A container of nil is
// the initial containing block.
func sided(k computed.Align, item, container *node, a axis) computed.Align {
	outer := gridFrame{mode: computed.HorizontalTB}
	if container != nil {
		outer = frameOfGrid(container)
	}

	return sidedIn(k, item, outer, a)
}

// sidedIn is sided in a container of the frame outer.
func sidedIn(k computed.Align, item *node, outer gridFrame, a axis) computed.Align {
	pos, rest := k.Position(), k&(computed.AlignSafe|computed.AlignUnsafe)
	if pos != computed.AlignStart && pos != computed.AlignEnd {
		return k.Position() | rest
	}
	flip := false
	switch {
	case k.LineSide():
		flip = outer.rtl
	case k.OwnSide():
		_, flip = frameOfGrid(item).from(outer, a)
	}
	if flip {
		pos = computed.AlignStart + computed.AlignEnd - pos
	}
	return pos | rest
}

// align is k's position and its overflow position.
func align(k computed.Align) alignment {
	return alignment{keyword: k.Position(), safe: k.Safe(), unsafe: k.Unsafe()}
}

func childFirstBaseline(first, height float32, overflowY computed.Overflow) float32 {
	if scrollContainer(overflowY) {
		return fmax(fmin(or(first, height), height), 0)
	}
	return first
}

// childLastAlignedBaseline is the last baseline a child laid out as out aligns by, its
// first where it reports no last: a scroll container's held within its box, as Chrome's.
func childLastAlignedBaseline(out output, height float32, overflowY computed.Overflow) float32 {
	last := out.lastBaseline
	if !some(last) {
		last = out.firstBaseline
	}
	return childFirstBaseline(last, height, overflowY)
}

// synthesizedBaseline is where the baseline of a box h tall that has none is made up,
// aligning in container: at its bottom, or across its middle where the container's text
// may stand on a central baseline, as Chrome rounds it.
func (t *tree) synthesizedBaseline(h float32, container *node) float32 {
	if container == nil || !container.st.Stands() {
		return h
	}
	u := unitsPerPoint(t.fonts)
	return h - float32(math.Floor(float64(h*u)/2))/u
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// childLastBaseline is the baseline of the last line in a child laid out as out, its first
// where it reports no last; a scroll container's is its bottom, as Chrome's.
func childLastBaseline(out output, height float32, overflowY computed.Overflow) float32 {
	switch {
	case scrollContainer(overflowY):
		return height
	case some(out.lastBaseline):
		return out.lastBaseline
	}
	return out.firstBaseline
}

func resolveSelfAlignmentSafety(a alignment, overflows bool) computed.Align {
	if a.safe && overflows {
		return computed.AlignStart
	}
	return a.keyword
}

// applyAlignmentFallback is the content-distribution fallback of CSS Box Alignment.
func applyAlignmentFallback(free float32, items int, a alignment) computed.Align {
	k := a.keyword
	if k == computed.AlignNormal {
		k = computed.AlignStretch
	}
	safe := a.safe
	if items <= 1 || free <= 0 {
		switch k {
		case computed.AlignStretch:
			k = computed.AlignFlexStart
		case computed.AlignSpaceBetween:
			k, safe = computed.AlignFlexStart, true
		case computed.AlignSpaceAround, computed.AlignSpaceEvenly:
			k, safe = computed.AlignCenter, true
		case computed.AlignNormal, computed.AlignAuto, computed.AlignStart, computed.AlignEnd, computed.AlignFlexStart,
			computed.AlignFlexEnd,
			computed.AlignCenter, computed.AlignAnchorCenter, computed.AlignBaseline,
			computed.AlignLastBaseline: // no fallback needed
		}
	}
	if free <= 0 && safe {
		k = computed.AlignStart
	}
	return k
}

func computeAlignmentOffset(free float32, items int, gap float32, k computed.Align, reversed, first bool) float32 {
	if first {
		switch k {
		case computed.AlignStart:
			return 0
		case computed.AlignFlexStart:
			if reversed {
				return free
			}
			return 0
		case computed.AlignEnd:
			return free
		case computed.AlignFlexEnd:
			if reversed {
				return 0
			}
			return free
		case computed.AlignCenter, computed.AlignAnchorCenter:
			return free / 2
		case computed.AlignSpaceAround:
			if free >= 0 {
				return free / float32(items) / 2
			}
			return free / 2
		case computed.AlignSpaceEvenly:
			if free >= 0 {
				return free / float32(items+1)
			}
			return free / 2
		case computed.AlignNormal, computed.AlignAuto, computed.AlignStretch, computed.AlignBaseline,
			computed.AlignLastBaseline,
			computed.AlignSpaceBetween:
		}
		return 0
	}
	free = fmax(free, 0)
	switch k {
	case computed.AlignSpaceBetween:
		return gap + free/float32(items-1)
	case computed.AlignSpaceAround:
		return gap + free/float32(items)
	case computed.AlignSpaceEvenly:
		return gap + free/float32(items+1)
	case computed.AlignNormal, computed.AlignAuto, computed.AlignStretch, computed.AlignStart, computed.AlignEnd,
		computed.AlignFlexStart,
		computed.AlignFlexEnd, computed.AlignCenter, computed.AlignAnchorCenter, computed.AlignBaseline,
		computed.AlignLastBaseline: // only the gap
	}
	return gap
}

// overflowContainer is what a child's scrollable overflow contributes to.
type overflowContainer struct {
	scroll bool
	// padded is set for a scroller and for a box of layout containment:
	// what its in-flow children hold open reaches past them by its end
	// padding.
	padded   bool
	size     size
	reversed [2]bool
	padding  rect
}

// paddedOverflow reports a box whose scrollable overflow takes its end
// padding past its in-flow content: a scroller, or one of layout
// containment, as Chrome counts it.
func paddedOverflow(st *computed.Computed) bool {
	return isScrollContainer(st) || st.Contain&computed.ContainLayout != 0
}

// overflowContribution is what a child n of border box s at loc adds to
// its container's scrollable overflow: its box and, where it lets it
// show, its own overflow, turned by its transforms. A box left with no
// width or no height adds nothing outside a scroller; in one it adds
// its reach unless it has neither, as Chrome counts them.
func overflowContribution(loc point, s size, childOverflow rect, border rect,
	overflow computed.Size[computed.Overflow], n *node, c overflowContainer, margin rect) rect {
	childOverflow = rect{
		l: childOverflow.l + border.l, r: childOverflow.r + border.l,
		t: childOverflow.t + border.t, b: childOverflow.b + border.t,
	}
	scroll := scrollContainer(overflow.Width) || scrollContainer(overflow.Height)
	propX := !scroll && overflow.Width == computed.Visible
	propY := !scroll && overflow.Height == computed.Visible
	endW, endH := s.w, s.h
	if propX {
		endW = fmax(s.w, childOverflow.r)
	}
	if propY {
		endH = fmax(s.h, childOverflow.b)
	}
	if endW <= 0 || endH <= 0 {
		if !c.scroll || endW <= 0 && endH <= 0 {
			return rect{}
		}
	}
	startX, startY := float32(0), float32(0)
	if propX {
		startX = fmin(0, childOverflow.l)
	}
	if propY {
		startY = fmin(0, childOverflow.t)
	}
	r := rect{l: startX, r: endW, t: startY, b: endH}
	if n != nil && n.st.Transformed() {
		r = transformedBounds(n.st, standsIn(n), r, s)
	}
	r = rect{l: loc.x + r.l, r: loc.x + r.r, t: loc.y + r.t, b: loc.y + r.b}
	if c.scroll && c.unreachable(r) {
		return rect{}
	}
	// a transformed box overflows where its transform draws it, its margins left where
	// it was laid out
	transformed := n != nil && n.st.Transformed()
	if !c.padded || transformed {
		return r
	}
	if c.reversed[0] {
		r.l = fmin(r.l, loc.x-fmax(0, c.padding.l+margin.l))
	} else {
		r.r = fmax(r.r, loc.x+s.w+fmax(0, c.padding.r+margin.r))
	}
	if c.reversed[1] {
		r.t = fmin(r.t, loc.y-fmax(0, c.padding.t+margin.t))
	} else {
		r.b = fmax(r.b, loc.y+s.h+fmax(0, c.padding.b+margin.b))
	}
	return r
}

// unreachable reports a child's rect r that lies wholly before the
// scroller c's start, where nothing scrolls to; a rect of no extent on
// the start edge is reached.
func (c overflowContainer) unreachable(r rect) bool {
	beforeX := r.r < 0 || r.r == 0 && r.l < 0
	if c.reversed[0] {
		beforeX = r.l > c.size.w || r.l == c.size.w && r.r > c.size.w
	}
	beforeY := r.b < 0 || r.b == 0 && r.t < 0
	if c.reversed[1] {
		beforeY = r.t > c.size.h || r.t == c.size.h && r.b > c.size.h
	}

	return beforeX || beforeY
}

// flatFor reports a child of border box s that adds nothing to c's
// scrollable overflow for its size: one with neither width nor height,
// or with no width or no height outside a scroller.
func flatFor(c overflowContainer, s size) bool {
	if c.scroll {
		return s.w <= 0 && s.h <= 0
	}

	return s.w <= 0 || s.h <= 0
}

// inFlowBounds is what an in-flow child n of border box s, which the flow
// put at flow before any relative offset, holds open in a scroller c: its
// margin box there with the scroller's end padding past it, whatever its
// offset moves or its own size shows, cut at the scroller's start. A
// transformed child holds only what it shows, and a child before the
// scroller's start nothing, nor one with neither width nor height, or
// with no width or no height outside a scroller, as Chrome counts them.
func inFlowBounds(n *node, flow point, s size, c overflowContainer, margin rect) rect {
	if !c.padded || n != nil && n.st.Transformed() || flatFor(c, s) {
		return rect{}
	}
	box := rect{l: flow.x, r: flow.x + s.w, t: flow.y, b: flow.y + s.h}
	if !c.reaches(box) {
		return rect{}
	}

	if c.reversed[0] {
		box.l = fmin(box.l, flow.x-fmax(0, c.padding.l+margin.l))
		box.r = fmin(box.r, c.size.w)
	} else {
		box.r = fmax(box.r, flow.x+s.w+fmax(0, c.padding.r+margin.r))
		box.l = fmax(box.l, 0)
	}
	if c.reversed[1] {
		box.t = fmin(box.t, flow.y-fmax(0, c.padding.t+margin.t))
		box.b = fmin(box.b, c.size.h)
	} else {
		box.b = fmax(box.b, flow.y+s.h+fmax(0, c.padding.b+margin.b))
		box.t = fmax(box.t, 0)
	}
	return box
}

// reaches reports a box that reaches a scroller's start on both axes, its
// edges included, so that one of no size there counts.
func (c overflowContainer) reaches(r rect) bool {
	x := r.r >= 0
	if c.reversed[0] {
		x = r.l <= c.size.w
	}
	y := r.b >= 0
	if c.reversed[1] {
		y = r.t <= c.size.h
	}
	return x && y
}

// transformedBounds is the rect round r, in the space of a border box of
// size s in the frame of mode, once st's transforms turn it on the page.
func transformedBounds(st *computed.Computed, mode computed.WritingMode, r rect, s size) rect {
	page := s
	if mode.Vertical() {
		page = s.across()
	}
	r = fromRect(turnRect(rectOf(r), s, mode))
	m := st.TransformAt(geom.Vec2{}, geom.V2(page.w, page.h))
	out := rect{l: float32(math.Inf(1)), r: float32(math.Inf(-1)), t: float32(math.Inf(1)), b: float32(math.Inf(-1))}
	for _, p := range [4]geom.Vec2{{X: r.l, Y: r.t}, {X: r.r, Y: r.t}, {X: r.l, Y: r.b}, {X: r.r, Y: r.b}} {
		q := m.Xform(p)
		out = rect{l: fmin(out.l, q.X), r: fmax(out.r, q.X), t: fmin(out.t, q.Y), b: fmax(out.b, q.Y)}
	}
	return fromRect(unturnRect(rectOf(out), page, mode))
}

// standsIn is the frame n is laid out and placed in: its parent's
// content's, or that of the containing block that placed it.
func standsIn(n *node) computed.WritingMode {
	if n.placer != nil {
		return frameOf(n.placer)
	}
	return outerFrame(n.parent, n.box.Style)
}

func finalizeOverflow(r rect, s size, reversed [2]bool, scroll bool) overflowRect {
	s = size{fmax(s.w, 0), fmax(s.h, 0)}
	if !scroll {
		return newOverflowRect(r, [2]bool{})
	}
	if reversed[0] {
		r.r = s.w
	} else {
		r.l = 0
	}
	if reversed[1] {
		r.b = s.h
	} else {
		r.t = 0
	}
	return newOverflowRect(r, reversed)
}

type keywordKind uint8

const (
	keywordNone keywordKind = iota
	keywordMeasure
	keywordExact
)

// resolveSizingKeyword is what a min-content, max-content or fit-content size means: a
// space to measure in. A calc-size() is its basis keyword's, worked out afterwards.
func resolveSizingKeyword(l computed.Length, stretch, basis float32) (keywordKind, space) {
	if l.Sized {
		l = computed.Length{Kind: l.Kind}
	}
	switch l.Kind {
	case computed.MinContent:
		return keywordMeasure, minContentSpace
	case computed.MaxContent:
		return keywordMeasure, maxContentSpace
	case computed.FitContent:
		if l.Px == 0 && !hasPercent(l) {
			if some(stretch) {
				return keywordMeasure, def(stretch)
			}
			return keywordNone, space{}
		}
		if !hasPercent(l) {
			return keywordMeasure, def(l.Px)
		}
		if some(basis) {
			return keywordMeasure, def(l.At(basis))
		}
	case computed.Stretch:
		if some(stretch) {
			return keywordExact, def(stretch)
		}
	case computed.Auto, computed.Fixed, computed.Fr, computed.None:
	}
	return keywordNone, space{}
}

// resolveAbsoluteSizingKeywords sizes an absolutely positioned box whose width or height
// is a sizing keyword.
func (t *tree) resolveAbsoluteSizingKeywords(n *node, known *size, sizeStyle computed.Size[computed.Length],
	area size, inset, margin rect, minSize, maxSize size, mode sizingMode) {
	stretch := size{
		w: fmax(area.w-or(inset.l, 0)-or(inset.r, 0)-or(margin.l, 0)-or(margin.r, 0), 0),
		h: fmax(area.h-or(inset.t, 0)-or(inset.b, 0)-or(margin.t, 0)-or(margin.b, 0), 0),
	}
	kw, kwSpace := keywordNone, space{}
	if !some(known.w) {
		kw, kwSpace = resolveSizingKeyword(sizeStyle.Width, stretch.w, area.w)
	}
	kh, khSpace := keywordNone, space{}
	if !some(known.h) {
		kh, khSpace = resolveSizingKeyword(sizeStyle.Height, stretch.h, area.h)
	}
	if kw == keywordExact {
		known.w = mClamp(kwSpace.v, minSize.w, maxSize.w)
	}
	if kh == keywordExact {
		known.h = mClamp(khSpace.v, minSize.h, maxSize.h)
	}
	if kw == keywordMeasure {
		h := def(stretch.h)
		if kh == keywordMeasure {
			h = khSpace
		}
		known.w = mClamp(t.measureChildSize(n, *known, area, spaces{kwSpace, h}, mode, horizontal, [2]bool{}),
			minSize.w, maxSize.w)
	}
	if kh == keywordMeasure {
		w := def(mClamp(stretch.w, minSize.w, maxSize.w))
		if some(known.w) {
			w = def(known.w)
		}
		known.h = t.measureChildSize(n, *known, area, spaces{w, khSpace}, mode, vertical, [2]bool{})
	}
}
