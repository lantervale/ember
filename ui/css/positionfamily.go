//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/values"
)

// The longhands that place an element by its anchor, and overlay, described:
// position-area and the fallbacks keep their keywords until the element, whose
// writing mode and direction say which side each one is.

func mirror(s computed.AreaSpan) computed.AreaSpan {
	return computed.AreaSpan{From: 2 - s.To, To: 2 - s.From}
}

// wordOnPage is w with its inline or block axis the physical one f gives it.
func wordOnPage(w values.AreaWord, f properties.Flow) values.AreaWord {
	switch {
	case w.Axis == values.AreaInlineAxis && !f.Mode.Vertical(), w.Axis == values.AreaBlockAxis && f.Mode.Vertical():
		w.Axis = values.AreaXAxis
	case w.Axis == values.AreaInlineAxis, w.Axis == values.AreaBlockAxis:
		w.Axis = values.AreaYAxis
	}
	return w
}

// spanOn is the span w gives physical axis a, counted from a's start in f
// when w is logical: the right under rtl or in vertical-rl, the bottom in
// sideways-lr or under rtl in vertical lines.
func spanOn(w values.AreaWord, a values.AreaAxis, f properties.Flow) computed.AreaSpan {
	if !w.Logical {
		return w.Span
	}
	reversed := f.RTL
	switch {
	case a == values.AreaXAxis && f.Mode.Vertical():
		reversed = f.Mode.BlockFromRight()
	case a == values.AreaYAxis && !f.Mode.Vertical():
		reversed = false
	case a == values.AreaYAxis:
		reversed = f.RTL != f.Mode.Upward()
	}
	if reversed {
		return mirror(w.Span)
	}
	return w.Span
}

func describedPositionArea() describedFlagged[values.Area, computed.PositionArea] {
	return describedFlagged[values.Area, computed.PositionArea]{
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

func describedTryFallbacks() describedFlagged[[]values.Try, []computed.PositionTry] {
	return describedFlagged[[]values.Try, []computed.PositionTry]{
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

func (x *ctx) resolveArea(s values.Area) computed.PositionArea {
	return areaOn(s, x.flow)
}

// resolveFallbacks places each fallback's area in the element's flow; nil for
// none.
func (x *ctx) resolveFallbacks(tries []values.Try) []computed.PositionTry {
	if len(tries) == 0 {
		return nil
	}

	out := make([]computed.PositionTry, len(tries))
	for i, try := range tries {
		out[i] = computed.PositionTry{
			Name:  try.Name,
			Flips: try.Flips,
			Area:  areaOn(try.Area, x.flow),
		}
	}

	return out
}

// areaOn is the area s on an element of flow f: one keyword of an axis alone
// spans the whole other axis, one of either axis stands for both, and two of
// either axis are the block axis's then the inline axis's.
func areaOn(s values.Area, f properties.Flow) computed.PositionArea {
	if s.Count == 0 {
		return computed.PositionArea{}
	}

	area := computed.PositionArea{Set: true}
	set := func(axis values.AreaAxis, w values.AreaWord) {
		if axis == values.AreaXAxis {
			area.X = spanOn(w, values.AreaXAxis, f)
		} else {
			area.Y = spanOn(w, values.AreaYAxis, f)
		}
	}

	first := wordOnPage(s.Words[0], f)
	if s.Count == 1 {
		if first.Axis == values.AreaAnyAxis {
			set(values.AreaXAxis, first)
			set(values.AreaYAxis, first)

			return area
		}
		set(first.Axis, first)
		set(otherAxis(first.Axis), values.AreaWord{Span: computed.SpanAll})

		return area
	}

	second := wordOnPage(s.Words[1], f)
	switch {
	case first.Axis == values.AreaAnyAxis && second.Axis == values.AreaAnyAxis:
		block := values.AreaYAxis
		if f.Mode.Vertical() {
			block = values.AreaXAxis
		}
		set(block, first)
		set(otherAxis(block), second)
	case first.Axis == values.AreaAnyAxis:
		set(second.Axis, second)
		set(otherAxis(second.Axis), first)
	case second.Axis == values.AreaAnyAxis:
		set(first.Axis, first)
		set(otherAxis(first.Axis), second)
	default:
		set(first.Axis, first)
		set(second.Axis, second)
	}

	return area
}

// otherAxis is the other of the two physical axes.
func otherAxis(a values.AreaAxis) values.AreaAxis {
	if a == values.AreaXAxis {
		return values.AreaYAxis
	}

	return values.AreaXAxis
}

// anchorProps are the anchor positioning properties' engine rows.
//
//nolint:goconst // the anchor properties' table
func anchorProps() map[string]engineProp {
	return map[string]engineProp{
		"anchor-name":             describedAnchorNames().engine(),
		"anchor-scope":            describedAnchorScope().engine(),
		"position-anchor":         describedPositionAnchor().engine(),
		computed.PropPositionArea: describedPositionArea().engine(),
		"position-try-fallbacks":  describedTryFallbacks().engine(),
		"position-try-order":      describedTryOrder().engine(),
		"position-visibility":     describedPositionVisibility().engine(),
	}
}
