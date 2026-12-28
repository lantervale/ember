package layout

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// placedStyle is one position option of an element its anchors placed:
// its style with each anchor function worked out, and the containing
// block a position-area cut, with the inset-modified containing block in
// it, which the box must fit in for the option to be taken.
type placedStyle struct {
	st     *computed.Computed
	area   size
	offset point
	imcb   rect
	// outer is the containing block in area's space, when a position-area
	// cut area from it.
	outer rect
}

// lengthKind is the property a length is of, for an anchor function in
// it: which inset, or the axis of a size or a margin.
type lengthKind uint8

const (
	insetTop lengthKind = iota
	insetRight
	insetBottom
	insetLeft
	alongX
	alongY
)

// layoutOOFBox sizes and places one absolutely positioned box in its
// containing block; one that reads anchors with the first of its
// position options whose margin box fits its inset-modified containing
// block, in the order position-try-order gives, else its own.
func (t *tree) layoutOOFBox(c oofCandidate, area size, offset point,
	containerOverflow computed.Size[computed.Overflow], gridOwner *node) oofBoxLayout {
	n := c.node
	e := n.box.Node
	n.option = nil
	if t.anchors == nil || e == nil || !anchorUser(n.st) {
		lb, _ := t.placeOOFBox(c, area, offset, containerOverflow, gridOwner, nil)
		return lb
	}
	env, seen := t.anchors.of[e]
	if !seen {
		t.anchors.of[e] = nil
	}
	base := n.st
	defer func() { n.st = base }()
	options := append([]*computed.Computed{base}, base.Anchoring.Tries...)
	frame := frameOf(c.cb)
	placed := make([]placedStyle, len(options))
	for i, o := range options {
		placed[i] = env.place(o, area, offset, frame)
	}
	order := make([]int, len(options))
	for i := range order {
		order[i] = i
	}
	switch base.Anchoring.Order {
	case computed.TryMostWidth:
		slices.SortStableFunc(order, func(a, b int) int {
			return cmpDesc(placed[a].imcb.horizontalSpan(), placed[b].imcb.horizontalSpan())
		})
	case computed.TryMostHeight:
		slices.SortStableFunc(order, func(a, b int) int {
			return cmpDesc(placed[a].imcb.verticalSpan(), placed[b].imcb.verticalSpan())
		})
	case computed.TryNormal:
	}
	try := func(i int) (oofBoxLayout, bool) {
		p := placed[i]
		n.st = p.st
		n.option = optionTaken(options[i], p.st, i, frame)
		n.cache.clear()
		return t.placeOOFBox(c, p.area, p.offset, containerOverflow, gridOwner, &p)
	}
	var lb oofBoxLayout
	fits := false
	for _, i := range order {
		if lb, fits = try(i); fits || len(order) == 1 {
			break
		}
	}
	if !fits && len(order) > 1 {
		lb, _ = try(order[0])
	}
	vis := base.Anchoring.Visibility
	n.discarded = vis&computed.NoOverflow != 0 && !fits || vis&computed.AnchorsVisible != 0 && env != nil && env.hidden
	return lb
}

// optionTaken is the position option number i, given as a style and placed as another; nil
// in a frame turned from the page's, whose sides are not the page's.
func optionTaken(given, placed *computed.Computed, i int, frame computed.WritingMode) *box.PositionOption {
	if frame.Vertical() {
		return nil
	}

	return &box.PositionOption{
		Given:    given,
		Placed:   placed,
		Fallback: i > 0,
	}
}

func cmpDesc(a, b float32) int {
	switch {
	case a > b:
		return -1
	case a < b:
		return 1
	}
	return 0
}

func (r rect) horizontalSpan() float32 { return r.r - r.l }
func (r rect) verticalSpan() float32   { return r.b - r.t }

// defaultFor is the default anchor st names, where a's layout placed it.
func (a *anchorsOf) defaultFor(st *computed.Computed) (rect, bool) {
	if a == nil {
		return rect{}, false
	}
	switch st.Anchoring.Anchor {
	case computed.AnchorNamed:
		r, ok := a.named[st.Anchoring.AnchorName]
		return r, ok
	case computed.AnchorAuto:
		return a.implicit, a.hasImplicit
	case computed.AnchorNormal:
		return a.implicit, a.hasImplicit && st.Anchoring.Area.Set
	case computed.AnchorNone:
	}
	return rect{}, false
}

// place is the position option st, in the containing block's frame, of
// an element in a containing block of padding box area at offset in its
// border box, with a's anchors: its position-area's cell of the grid the
// default anchor cuts the containing block into, its anchor functions
// worked out against that, a length whose anchor is missing and has no
// fallback its property's initial value, and anchor-center the largest
// span centred on the anchor.
func (a *anchorsOf) place(st *computed.Computed, area size, offset point, frame computed.WritingMode) placedStyle {
	s := st.Clone()
	def, hasDef := a.defaultFor(st)
	var outer rect
	if s.Anchoring.Area.Set && hasDef {
		area, offset, outer = cutArea(s, def, area, offset)
	}
	rel := rect{l: def.l - offset.x, r: def.r - offset.x, t: def.t - offset.y, b: def.b - offset.y}
	lookup := func(fn computed.AnchorFn) (rect, bool) {
		var r rect
		ok := false
		if fn.Name == "" {
			r, ok = def, hasDef
		} else if a != nil {
			r, ok = a.named[fn.Name]
		}
		return rect{l: r.l - offset.x, r: r.r - offset.x, t: r.t - offset.y, b: r.b - offset.y}, ok
	}
	rtl := st.Dir == computed.RTL
	work := func(l *computed.Length, kind lengthKind, basis float32, initial computed.Length) {
		if !l.Anchored() {
			return
		}
		v, ok := l.AtAnchors(basis, func(fn computed.AnchorFn) (float32, bool) {
			r, found := lookup(fn)
			if !found {
				return 0, false
			}
			fn.Side = frameSide(fn.Side, frame)
			return anchorValue(fn, r, kind, area, rtl)
		})
		if ok {
			*l = computed.Px(v)
		} else {
			*l = initial
		}
	}
	auto, noMax := computed.Length{}, computed.Length{Kind: computed.None}
	work(&s.Inset.Top, insetTop, area.h, auto)
	work(&s.Inset.Bottom, insetBottom, area.h, auto)
	work(&s.Inset.Left, insetLeft, area.w, auto)
	work(&s.Inset.Right, insetRight, area.w, auto)
	work(&s.Size.Width, alongX, area.w, auto)
	work(&s.Size.Height, alongY, area.h, auto)
	work(&s.MinSize.Width, alongX, area.w, auto)
	work(&s.MinSize.Height, alongY, area.h, auto)
	work(&s.MaxSize.Width, alongX, area.w, noMax)
	work(&s.MaxSize.Height, alongY, area.h, noMax)
	work(&s.Margin.Left, alongX, area.w, computed.Px(0))
	work(&s.Margin.Right, alongX, area.w, computed.Px(0))
	work(&s.Margin.Top, alongY, area.w, computed.Px(0))
	work(&s.Margin.Bottom, alongY, area.w, computed.Px(0))
	imcb := insetBox(s, area)
	if hasDef {
		if s.JustifySelf == computed.AlignAnchorCenter {
			s.Inset.Left, s.Inset.Right, s.JustifySelf = anchorCenter(imcb.l, imcb.r, (rel.l+rel.r)/2, area.w)
		}
		if s.AlignSelf == computed.AlignAnchorCenter {
			s.Inset.Top, s.Inset.Bottom, s.AlignSelf = anchorCenter(imcb.t, imcb.b, (rel.t+rel.b)/2, area.h)
		}
	}
	if s.JustifySelf == computed.AlignAnchorCenter {
		s.JustifySelf = computed.AlignCenter
	}
	if s.AlignSelf == computed.AlignAnchorCenter {
		s.AlignSelf = computed.AlignCenter
	}
	return placedStyle{st: s, area: area, offset: offset, imcb: imcb, outer: outer}
}

// cutArea is the cell of s's position-area in the grid an anchor at def
// cuts a containing block of padding box area at offset into, with the
// containing block in its space; s's auto insets and margins become 0,
// and its normal self-alignment the area's.
func cutArea(s *computed.Computed, def rect, area size, offset point) (size, point, rect) {
	at := rect{l: def.l - offset.x, r: def.r - offset.x, t: def.t - offset.y, b: def.b - offset.y}
	xs := [4]float32{min(0, at.l), at.l, at.r, max(area.w, at.r)}
	ys := [4]float32{min(0, at.t), at.t, at.b, max(area.h, at.b)}
	ar := s.Anchoring.Area
	x0, x1 := xs[ar.X.From], xs[ar.X.To+1]
	y0, y1 := ys[ar.Y.From], ys[ar.Y.To+1]
	outer := rect{l: -x0, r: area.w - x0, t: -y0, b: area.h - y0}
	normal := func(a computed.Align) bool { return a == computed.AlignNormal || a == computed.AlignAuto }
	// One auto inset aligns the box to the other, as anywhere else.
	if normal(s.JustifySelf) && (s.Inset.Left.Kind == computed.Auto) == (s.Inset.Right.Kind == computed.Auto) {
		s.JustifySelf = areaAlign(ar.X)
		if k := s.JustifySelf; k == computed.AlignStart || k == computed.AlignEnd {
			// the area's columns run from the left, whatever the direction
			s.JustifySelf |= computed.AlignLineSide
		}
	}
	if normal(s.AlignSelf) && (s.Inset.Top.Kind == computed.Auto) == (s.Inset.Bottom.Kind == computed.Auto) {
		s.AlignSelf = areaAlign(ar.Y)
	}
	for _, l := range []*computed.Length{&s.Inset.Top, &s.Inset.Right, &s.Inset.Bottom, &s.Inset.Left,
		&s.Margin.Top, &s.Margin.Right, &s.Margin.Bottom, &s.Margin.Left} {
		if l.Kind == computed.Auto {
			*l = computed.Px(0)
		}
	}
	return size{max(x1-x0, 0), max(y1-y0, 0)}, point{offset.x + x0, offset.y + y0}, outer
}

// areaAlign is how a box aligns in a position-area's span of tracks when
// its self-alignment is normal: towards the anchor, centred in the
// anchor's track, and on the anchor across all three.
func areaAlign(sp computed.AreaSpan) computed.Align {
	switch {
	case sp.From == 0 && sp.To == 2:
		return computed.AlignAnchorCenter
	case sp.From == 1 && sp.To == 1:
		return computed.AlignCenter
	case sp.To <= 1:
		return computed.AlignEnd
	}
	return computed.AlignStart
}

// anchorCenter is the insets of the largest span within [start, end]
// centred on c, the anchor's centre, in a containing block length long,
// and the alignment that centres the box in it.
func anchorCenter(start, end, c, length float32) (computed.Length, computed.Length, computed.Align) {
	half := max(min(c-start, end-c), 0)
	return computed.Px(c - half), computed.Px(length - c - half), computed.AlignCenter
}

// anchorValue is what the anchor function fn makes of an anchor at r, in
// the containing block's padding box of size cb, for a length of kind.
func anchorValue(fn computed.AnchorFn, r rect, kind lengthKind, cb size, rtl bool) (float32, bool) {
	alongXAxis := kind == insetLeft || kind == insetRight || kind == alongX
	if fn.Size {
		return anchorSize(fn.Side, r, alongXAxis)
	}
	if kind == alongX || kind == alongY {
		return 0, false
	}
	at, ok := anchorEdge(fn, r, kind, rtl)
	if !ok {
		return 0, false
	}
	switch kind {
	case insetBottom:
		return cb.h - at, true
	case insetRight:
		return cb.w - at, true
	case insetTop, insetLeft, alongX, alongY:
	}
	return at, true
}

// anchorSize is the size of an anchor at r an anchor-size() reads, along
// the x axis or not for one that names none.
func anchorSize(side computed.AnchorSide, r rect, alongXAxis bool) (float32, bool) {
	switch side {
	case computed.AnchorWidth, computed.AnchorInline, computed.AnchorSelfInline:
		return r.r - r.l, true
	case computed.AnchorHeight, computed.AnchorBlock, computed.AnchorSelfBlock:
		return r.b - r.t, true
	case computed.AnchorAxis:
		if alongXAxis {
			return r.r - r.l, true
		}
		return r.b - r.t, true
	case computed.AnchorTop, computed.AnchorRight, computed.AnchorBottom, computed.AnchorLeft, computed.AnchorStart,
		computed.AnchorEnd,
		computed.AnchorSelfStart, computed.AnchorSelfEnd, computed.AnchorInside, computed.AnchorOutside,
		computed.AnchorCenter,
		computed.AnchorPercent:
	}
	return 0, false
}

// anchorEdge is where along its axis the side of an anchor at r an
// anchor() in the inset kind reads stands.
func anchorEdge(fn computed.AnchorFn, r rect, kind lengthKind, rtl bool) (float32, bool) {
	alongXAxis := kind == insetLeft || kind == insetRight
	lo, hi := r.t, r.b
	if alongXAxis {
		lo, hi = r.l, r.r
	}
	flipped := alongXAxis && rtl
	startSide := kind == insetTop || kind == insetLeft
	var at float32
	switch fn.Side {
	case computed.AnchorTop, computed.AnchorBottom:
		if alongXAxis {
			return 0, false
		}
		at = r.t
		if fn.Side == computed.AnchorBottom {
			at = r.b
		}
	case computed.AnchorLeft, computed.AnchorRight:
		if !alongXAxis {
			return 0, false
		}
		at = r.l
		if fn.Side == computed.AnchorRight {
			at = r.r
		}
	case computed.AnchorStart, computed.AnchorSelfStart:
		at = pick(flipped, hi, lo)
	case computed.AnchorEnd, computed.AnchorSelfEnd:
		at = pick(flipped, lo, hi)
	case computed.AnchorInside:
		at = pick(startSide, lo, hi)
	case computed.AnchorOutside:
		at = pick(startSide, hi, lo)
	case computed.AnchorCenter:
		at = (lo + hi) / 2
	case computed.AnchorPercent:
		if flipped {
			at = hi - fn.Percent/100*(hi-lo)
		} else {
			at = lo + fn.Percent/100*(hi-lo)
		}
	case computed.AnchorAxis, computed.AnchorWidth, computed.AnchorHeight, computed.AnchorBlock, computed.AnchorInline,
		computed.AnchorSelfBlock, computed.AnchorSelfInline:
		return 0, false
	}
	return at, true
}

func pick(first bool, a, b float32) float32 {
	if first {
		return a
	}
	return b
}

// insetBox is the inset-modified containing block s's insets cut from a
// containing block of padding box area, an auto inset at its edge.
func insetBox(s *computed.Computed, area size) rect {
	imcb := rect{l: 0, r: area.w, t: 0, b: area.h}
	if v := resolve(s.Inset.Left, area.w); some(v) {
		imcb.l = v
	}
	if v := resolve(s.Inset.Right, area.w); some(v) {
		imcb.r = area.w - v
	}
	if v := resolve(s.Inset.Top, area.h); some(v) {
		imcb.t = v
	}
	if v := resolve(s.Inset.Bottom, area.h); some(v) {
		imcb.b = area.h - v
	}
	return imcb
}

// fits reports whether the margin box of a box laid out at l, in a
// containing block whose padding box is at offset, is in p's
// inset-modified containing block; always without p.
func (p *placedStyle) fits(l placed, offset point) bool {
	if p == nil {
		return true
	}
	const slack = 0.01
	left, top := l.location.x-offset.x-l.margin.l, l.location.y-offset.y-l.margin.t
	right, bottom := left+l.margin.l+l.size.w+l.margin.r, top+l.margin.t+l.size.h+l.margin.b
	return left >= p.imcb.l-slack && right <= p.imcb.r+slack && top >= p.imcb.t-slack && bottom <= p.imcb.b+slack
}

// outerSpan is p's outer containing block along x or y, none without p.
func (p *placedStyle) outerSpan(x bool) span {
	switch {
	case p == nil:
		return span{}
	case x:
		return span{p.outer.l, p.outer.r}
	}
	return span{p.outer.t, p.outer.b}
}
