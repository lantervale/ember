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

// asGiven is the value of a longhand that nothing of the element is read for.
func asGiven[T any](_ *ctx, value T) T { return value }

// resolvePositive is a length on the element, a calculation of it held at 0 where it is below.
func (x *ctx) resolvePositive(s values.Size) computed.Length {
	return x.resolveLength(s).NotBelowZero()
}

// resolvePositiveNumber is resolvePositive for a number.
func (x *ctx) resolvePositiveNumber(d values.Dim) float32 { return max(x.resolveNumber(d), 0) }

func (x *ctx) resolveDashes(given []values.Size) []computed.Length {
	var dashes []computed.Length
	for _, dash := range given {
		dashes = append(dashes, x.resolvePositive(dash))
	}

	return dashes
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
