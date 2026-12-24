package css

import (
	"slices"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
)

// leading are the longhands the others read, in the order they are
// applied before them: writing-mode and direction, the sides the logical
// ones stand on, color-scheme, which resolves the colours, the
// font's family, style and weight, which its own units measure, then
// font-size (em), line-height (lh) and color (currentcolor).
//
//nolint:gochecknoglobals,goconst // a fixed list
var leading = []string{
	propWritingMode, propDirection, propColorScheme, "font-family", "font-style", "font-weight", "font-stretch",
	propFontSize, "line-height", "color",
}

//nolint:gochecknoglobals // a fixed value every element shares
var canvasText = []Component{word("canvastext")}

// order puts the leading longhands first, then the rest.
//
//nolint:gochecknoglobals // derived from the properties
var order, orderIndex = func() ([]string, map[string]int) {
	names := make([]string, 0, len(properties))
	for n := range properties {
		if !slices.Contains(leading, n) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	names = append(slices.Clone(leading), names...)
	index := make(map[string]int, len(names))
	for i, n := range names {
		index[n] = i
	}
	return names, index
}()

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
	out := make([]longhand, len(order))
	for i, name := range order {
		p := properties[name]
		out[i] = longhand{
			at:        i,
			name:      name,
			prop:      engineProps[name],
			inherited: p.inherited,
			current:   p.initial == kwCurrentColor,
		}
		out[i].initial = initialOnElement(out[i])
	}
	return out
}()

// initialOnElement is the initial value l reads, for a longhand whose initial
// value the element decides; nil for the others.
func initialOnElement(l longhand) any {
	word := currentColor
	switch {
	case l.name == propColor:
		word = canvasText
	case !l.current:
		return nil
	}
	specified, _ := languageProps[l.name].read(word)

	return specified
}

//nolint:gochecknoglobals // a fixed value every element shares
var currentColor = []Component{word(kwCurrentColor)}

// placeRead computes l from the tokens of a value, for one
// read on each element: it takes what they read as whether they read or not,
// since the grammar's check keeps a value that reads as nothing from the table.
func (x *ctx) placeRead(l *longhand, v []Component) {
	specified, _ := longhandLanguages[l.at].read(v)
	l.prop.place(x, specified)
}

// longhandLanguages are the language's halves of longhands, in their order.
//
//nolint:gochecknoglobals // derived from the properties
var longhandLanguages = func() []languageProp {
	out := make([]languageProp, len(order))
	for i, name := range order {
		out[i] = languageProps[name]
	}

	return out
}()

// expansions are the longhands a shorthand's text gave, by the shorthand.
type expansions map[*Declaration]map[string][]Component

// currentColorMoving is how a colour that may be currentColor, marked by
// f, moves: interpolated, two currentColors equal.
func currentColorMoving(f computed.CurrentColorFields, get func(*computed.Computed) *color.Color) anim {
	return anim{kind: interpolated, current: f,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			*get(dst) = lerpColor(*get(a), *get(b), t)
			dst.CurrentColor &^= f
			return true
		},
		equal: func(a, b *computed.Computed) bool {
			ca, cb := a.CurrentColor&f != 0, b.CurrentColor&f != 0
			return ca == cb && (ca || *get(a) == *get(b))
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			*get(dst) = addColor(*get(a), *get(b))
			dst.CurrentColor &^= f
			return true
		},
	}
}

//nolint:gochecknoglobals // lookup tables
var (
	directions   = map[string]computed.Direction{"ltr": computed.LTR, "rtl": computed.RTL}
	writingModes = map[string]computed.WritingMode{"horizontal-tb": computed.HorizontalTB,
		"vertical-rl": computed.VerticalRL,
		"vertical-lr": computed.VerticalLR, "sideways-rl": computed.SidewaysRL, "sideways-lr": computed.SidewaysLR,
		"lr": computed.HorizontalTB, "lr-tb": computed.HorizontalTB, "rl": computed.HorizontalTB,
		"rl-tb": computed.HorizontalTB,
		"tb":    computed.VerticalRL, "tb-rl": computed.VerticalRL}
)

// sidedWord is the keyword word of m, inline-start and inline-end the left or
// the right side as the element's direction has them.
func sidedWord[T any](x *ctx, word string, m map[string]T, left, right T) T {
	switch word {
	case "inline-start":
		if x.c.Dir == computed.RTL {
			return right
		}
		return left
	case "inline-end":
		if x.c.Dir == computed.RTL {
			return left
		}
		return right
	}
	return m[word]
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
			*dc, *da = lerpColor(*ca, *cb, t), false
			dst.CurrentColor &^= f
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
			*dc, *da = addColor(*ca, *cb), false
			dst.CurrentColor &^= f
			return true
		},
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

func sideOf[T any](s *computed.Sides[T], i int) *T {
	switch i {
	case 0:
		return &s.Top
	case 1:
		return &s.Right
	case 2:
		return &s.Bottom
	}
	return &s.Left
}
