//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// The longhands that place an element by its anchor, and overlay, described:
// position-area and the fallbacks keep their keywords until the element, whose
// writing mode and direction say which side each one is.

// areaWord is one keyword of a position-area: the span it gives its axis,
// which axis that is, and whether it counts from the start of that axis in
// the element's writing mode and direction rather than from its left or top.
type areaWord struct {
	span    computed.AreaSpan
	axis    areaAxis
	logical bool
}

type areaAxis uint8

const (
	// anyAxis is center, span-all, and start and end alone: the axis
	// their place in the value gives them.
	anyAxis areaAxis = iota
	xAxis
	yAxis
	inlineArea
	blockArea
)

//nolint:gochecknoglobals // the span each track keyword stands for
var (
	startTrack  = computed.AreaSpan{From: 0, To: 0}
	centerTrack = computed.AreaSpan{From: 1, To: 1}
	endTrack    = computed.AreaSpan{From: 2, To: 2}
	spanStart   = computed.AreaSpan{From: 0, To: 1}
	spanEnd     = computed.AreaSpan{From: 1, To: 2}
	spanAll     = computed.AreaSpan{From: 0, To: 2}
)

func mirror(s computed.AreaSpan) computed.AreaSpan {
	return computed.AreaSpan{From: 2 - s.To, To: 2 - s.From}
}

// onPage is w with its inline or block axis the physical one f gives it.
func (w areaWord) onPage(f flow) areaWord {
	switch {
	case w.axis == inlineArea && !f.mode.Vertical(), w.axis == blockArea && f.mode.Vertical():
		w.axis = xAxis
	case w.axis == inlineArea, w.axis == blockArea:
		w.axis = yAxis
	}
	return w
}

// placed is the span w gives physical axis a, counted from a's start in f
// when w is logical: the right under rtl or in vertical-rl, the bottom in
// sideways-lr or under rtl in vertical lines.
func (w areaWord) placed(a areaAxis, f flow) computed.AreaSpan {
	if !w.logical {
		return w.span
	}
	reversed := f.rtl
	switch {
	case a == xAxis && f.mode.Vertical():
		reversed = f.mode.BlockFromRight()
	case a == yAxis && !f.mode.Vertical():
		reversed = false
	case a == yAxis:
		reversed = f.rtl != f.mode.Upward()
	}
	if reversed {
		return mirror(w.span)
	}
	return w.span
}

// specifiedArea is a position-area as declared: its one or two keywords, none
// for none.
type specifiedArea struct {
	count int
	words [2]areaWord
}

// specifiedTry is one fallback as declared: a name and flips, or an area.
type specifiedTry struct {
	name  string
	flips []computed.Flip
	area  specifiedArea
}

func describedPositionArea() describedFlagged[specifiedArea, computed.PositionArea] {
	return describedFlagged[specifiedArea, computed.PositionArea]{
		read:    readPositionArea,
		resolve: (*ctx).resolveArea,
		store: func(c *computed.Computed, area computed.PositionArea) {
			c.Anchoring.Area = area
		},
		inherit: func(dst, src *computed.Computed) {
			dst.Anchoring.Area = src.Anchoring.Area
		},
		anim: anim{kind: discrete},
	}
}

func describedTryFallbacks() describedFlagged[[]specifiedTry, []computed.PositionTry] {
	return describedFlagged[[]specifiedTry, []computed.PositionTry]{
		read:    readTryFallbacks,
		resolve: (*ctx).resolveFallbacks,
		store: func(c *computed.Computed, fallbacks []computed.PositionTry) {
			c.Anchoring.Fallbacks = fallbacks
		},
		inherit: func(dst, src *computed.Computed) {
			dst.Anchoring.Fallbacks = src.Anchoring.Fallbacks
		},
		anim: anim{kind: discrete},
	}
}

func describedTryOrder() describedFlagged[computed.TryOrder, computed.TryOrder] {
	return describedFlagged[computed.TryOrder, computed.TryOrder]{
		read:    one(readTryOrder),
		resolve: func(_ *ctx, order computed.TryOrder) computed.TryOrder { return order },
		store: func(c *computed.Computed, order computed.TryOrder) {
			c.Anchoring.Order = order
		},
		inherit: func(dst, src *computed.Computed) {
			dst.Anchoring.Order = src.Anchoring.Order
		},
		anim: anim{kind: discrete},
	}
}

func describedPositionVisibility() describedFlagged[computed.PositionVisibility, computed.PositionVisibility] {
	return describedFlagged[computed.PositionVisibility, computed.PositionVisibility]{
		read: readPositionVisibility,
		resolve: func(_ *ctx, visibility computed.PositionVisibility) computed.PositionVisibility {
			return visibility
		},
		store: func(c *computed.Computed, visibility computed.PositionVisibility) {
			c.Anchoring.Visibility = visibility
		},
		inherit: func(dst, src *computed.Computed) {
			dst.Anchoring.Visibility = src.Anchoring.Visibility
		},
		anim: anim{kind: discrete},
	}
}

func overlayValue(c *computed.Computed) *string { return &c.Overlay }

// resolveOverlay is what a declaration of overlay computes to, whatever it
// says: what the browser's sheet says over it.
func (x *ctx) resolveOverlay(string) string {
	if x.node == nil {
		return ""
	}
	x.perNode = true

	return overlayOf(x.node)
}

func (x *ctx) resolveArea(s specifiedArea) computed.PositionArea {
	return s.placed(x.flow)
}

// resolveFallbacks places each fallback's area in the element's flow; nil for
// none.
func (x *ctx) resolveFallbacks(tries []specifiedTry) []computed.PositionTry {
	if len(tries) == 0 {
		return nil
	}

	out := make([]computed.PositionTry, len(tries))
	for i, try := range tries {
		out[i] = computed.PositionTry{
			Name:  try.name,
			Flips: try.flips,
			Area:  try.area.placed(x.flow),
		}
	}

	return out
}

// placed is the area on an element of flow f: one keyword of an axis alone
// spans the whole other axis, one of either axis stands for both, and two of
// either axis are the block axis's then the inline axis's.
func (s specifiedArea) placed(f flow) computed.PositionArea {
	if s.count == 0 {
		return computed.PositionArea{}
	}

	area := computed.PositionArea{Set: true}
	set := func(axis areaAxis, w areaWord) {
		if axis == xAxis {
			area.X = w.placed(xAxis, f)
		} else {
			area.Y = w.placed(yAxis, f)
		}
	}

	first := s.words[0].onPage(f)
	if s.count == 1 {
		if first.axis == anyAxis {
			set(xAxis, first)
			set(yAxis, first)

			return area
		}
		set(first.axis, first)
		set(first.axis.across(), areaWord{span: spanAll})

		return area
	}

	second := s.words[1].onPage(f)
	switch {
	case first.axis == anyAxis && second.axis == anyAxis:
		block := yAxis
		if f.mode.Vertical() {
			block = xAxis
		}
		set(block, first)
		set(block.across(), second)
	case first.axis == anyAxis:
		set(second.axis, second)
		set(second.axis.across(), first)
	case second.axis == anyAxis:
		set(first.axis, first)
		set(first.axis.across(), second)
	default:
		set(first.axis, first)
		set(second.axis, second)
	}

	return area
}

// across is the other of the two physical axes.
func (a areaAxis) across() areaAxis {
	if a == xAxis {
		return yAxis
	}

	return xAxis
}
