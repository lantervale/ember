package cascade

import (
	"slices"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/values"
)

// longhand is one of order's longhands with what every element's
// computation reads of it, looked up once: how it is set and inherited,
// whether it is inherited, and whether its initial value is currentcolor.
type longhand struct {
	// at is its place in order.
	at                 int
	name               string
	prop               engineProp
	inherited, current bool
	// initial is the initial value as the longhand reads it, for one that
	// computes to the element's own: currentcolor, or color's canvastext, which
	// is of the element's scheme. nil for the others.
	initial any
}

// longhands are order's, in its order.
//
//nolint:gochecknoglobals // derived from the properties
var longhands = func() []longhand {
	out := make([]longhand, len(properties.Order))
	for i, name := range properties.Order {
		p := properties.Known[name]
		out[i] = longhand{
			at:        i,
			name:      name,
			prop:      engineProps[name],
			inherited: p.Inherited,
			current:   p.Initial == computed.WordCurrentColor,
		}
		out[i].initial = initialOnElement(out[i])
	}
	return out
}()

// initialOnElement is the initial value l reads, for a longhand whose initial
// value the element decides; nil for the others.
func initialOnElement(l longhand) any {
	switch {
	case l.name == computed.PropColor:
		return canvasText()
	case !l.current:
		return nil
	case l.name == computed.PropColumnRuleColor, l.name == computed.PropRowRuleColor:
		return values.RuleList[values.ColourValue]{
			First: currentColour,
			Entries: []values.RuleEntry[values.ColourValue]{
				{Values: []values.ColourValue{currentColour}},
			},
		}
	}

	return currentColour
}

//nolint:gochecknoglobals // a fixed value every element shares
var currentColour = values.ColourValue{Kind: values.ColourCurrent}

// canvasText is the system colour text is in, black or white by the element's
// scheme.
func canvasText() values.ColourValue {
	return values.ColourValue{
		Kind: values.ColourWritten,
		Expr: values.System{
			Name:  "canvastext",
			Light: values.Color{A: 1},
			Dark:  values.Color{R: 1, G: 1, B: 1, A: 1},
		},
	}
}

// currentColorMoving is how a colour that may be currentColor, marked by
// f, moves: interpolated, two currentColors equal, and the same between.
func currentColorMoving(f computed.CurrentColorFields, get func(*computed.Computed) *color.Color) anim {
	return anim{kind: interpolated, current: f,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			*get(dst) = mixedColor(*get(a), *get(b), 1-t, t)
			dst.CurrentColor = dst.CurrentColor&^f | a.CurrentColor&b.CurrentColor&f
			return true
		},
		equal: func(a, b *computed.Computed) bool {
			ca, cb := a.CurrentColor&f != 0, b.CurrentColor&f != 0
			return ca == cb && (ca || *get(a) == *get(b))
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			*get(dst) = mixedColor(*get(a), *get(b), 1, 1)
			dst.CurrentColor &^= f
			return true
		},
		layer: func(dst, under, a, b *computed.Computed, t float32, c composite) bool {
			*get(dst) = layeredColor(*get(under), *get(a), *get(b), t, c)
			dst.CurrentColor &^= f
			return true
		},
		hold: colors.holds(get),
	}
}

// followCurrent gives c, the colour of the element whose style s is, to all that s has
// as currentColor: its colours, and those of its shadows, the filters' among them.
func followCurrent(s *computed.Computed, c color.Color) {
	s.FollowColor(c)
	s.Shadows = followColor(s.Shadows, c)
	s.TextShadows = followColor(s.TextShadows, c)
	s.Filters = followFilterColor(s.Filters, c)
	s.BackdropFilters = followFilterColor(s.BackdropFilters, c)
}

// followColor gives the shadows given as currentColor the element's colour c, in a copy
// when one changes: inherited shadows are the parent's slice.
func followColor(shadows []computed.Shadow, c color.Color) []computed.Shadow {
	var out []computed.Shadow
	for i, sh := range shadows {
		if sh.CurrentColor && sh.Color != c {
			if out == nil {
				out = slices.Clone(shadows)
			}
			out[i].Color = c
		}
	}
	if out == nil {
		return shadows
	}
	return out
}

// followFilterColor gives the drop shadows given as currentColor the
// element's colour c, in a copy when one changes.
func followFilterColor(filters []computed.Filter, c color.Color) []computed.Filter {
	var out []computed.Filter
	for i, f := range filters {
		if f.Kind == computed.DropShadow && f.Shadow.CurrentColor && f.Shadow.Color != c {
			if out == nil {
				out = slices.Clone(filters)
			}
			out[i].Shadow.Color = c
		}
	}
	if out == nil {
		return filters
	}
	return out
}

// autoColorMoving is how a colour that may be auto or currentColor, marked
// by f, moves: interpolated between two colours, not from or to auto.
func autoColorMoving(f computed.CurrentColorFields, get func(*computed.Computed) (*color.Color, *bool)) anim {
	return anim{kind: interpolated, current: f,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			ca, aa := get(a)
			cb, ab := get(b)
			if *aa || *ab {
				return false
			}
			dc, da := get(dst)
			*dc, *da = mixedColor(*ca, *cb, 1-t, t), false
			dst.CurrentColor = dst.CurrentColor&^f | a.CurrentColor&b.CurrentColor&f
			return true
		},
		equal: func(a, b *computed.Computed) bool {
			ca, aa := get(a)
			cb, ab := get(b)
			currentA := a.CurrentColor&f != 0
			currentB := b.CurrentColor&f != 0
			if *aa != *ab || currentA != currentB {
				return false
			}
			return *aa || currentA || *ca == *cb
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			ca, aa := get(a)
			cb, ab := get(b)
			if *aa || *ab {
				return false
			}
			dc, da := get(dst)
			*dc, *da = mixedColor(*ca, *cb, 1, 1), false
			dst.CurrentColor &^= f
			return true
		},
		layer: func(dst, under, a, b *computed.Computed, t float32, c composite) bool {
			cu, au := get(under)
			ca, aa := get(a)
			cb, ab := get(b)
			if *au || *aa || *ab {
				return false
			}
			dc, da := get(dst)
			*dc, *da = layeredColor(*cu, *ca, *cb, t, c), false
			dst.CurrentColor &^= f
			return true
		},
		hold: colors.holds(func(c *computed.Computed) *color.Color {
			of, _ := get(c)

			return of
		}),
	}
}

// filled is moves, how the slices of get's image move, with the fill word beside
// them, which flips with them.
func filled(get func(*computed.Computed) *computed.Image, moves anim) anim {
	add := moves.add
	moves.lerp = withFill(get, moves.lerp)
	if add == nil {
		return moves
	}

	moves.add = func(dst, a, b *computed.Computed, accumulate bool) bool {
		keep := func(dst, a, b *computed.Computed, _ float32) bool { return add(dst, a, b, accumulate) }

		return withFill(get, keep)(dst, a, b, 0)
	}

	return moves
}

// withFill is lerp for a slice that is fill or not: two of one fill
// move, keeping it, and two that differ flip whole.
func withFill(
	get func(*computed.Computed) *computed.Image,
	lerp func(dst, a, b *computed.Computed, t float32) bool,
) func(dst, a, b *computed.Computed, t float32) bool {
	return func(dst, a, b *computed.Computed, t float32) bool {
		fill := get(a).Fill
		if fill != get(b).Fill || !lerp(dst, a, b, t) {
			return false
		}
		get(dst).Fill = fill
		return true
	}
}
