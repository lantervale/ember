package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// describedInk is a longhand of the ink of an svg element (computed.SvgInk), stored in the field get
// gives of it: resolved by resolve, and at its end at once where it would move, as each step would
// be another picture to read.
func describedInk[Specified, Computed any](
	get func(ink *computed.SvgInk) *Computed,
	resolve func(x *ctx, s Specified) Computed,
) describedFlagged[Specified, Computed] {
	store := func(c *computed.Computed, value Computed) {
		c.SetInk(func(ink *computed.SvgInk) { *get(ink) = value })
	}

	return describedFlagged[Specified, Computed]{
		resolve: resolve,
		store:   store,
		inherit: func(dst, src *computed.Computed) {
			if dst.Svg == src.Svg {
				return
			}
			given := src.Ink()
			store(dst, *get(&given))
		},
		anim: anim{kind: discrete},
	}
}

// resolvePaint is a paint on the element. currentcolor stays the word, which each shape of the
// picture reads by its own colour.
func (x *ctx) resolvePaint(s values.SvgPaint) computed.SvgPaint {
	paint := computed.SvgPaint{Server: s.Server, Kind: s.Kind}
	if s.Kind != computed.PaintColor {
		return paint
	}

	colour := x.resolveColour(s.Colour, x.c.Color)
	paint.Color = colour.c
	if colour.current {
		paint.Kind, paint.Color = computed.PaintCurrent, computed.SvgPaint{}.Color
	}

	return paint
}
