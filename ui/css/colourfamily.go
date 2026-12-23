package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// colourKind is how a colour longhand's value is written.
type colourKind uint8

const (
	// colourPlain is a colour that needs nothing of the element, in plain.
	colourPlain colourKind = iota
	// colourWritten is a colour that waits for the element, in expr.
	colourWritten
	// colourCurrent is currentcolor.
	colourCurrent
	// colourAuto is auto, of accent-color and caret-color.
	colourAuto
)

// specifiedColour is a colour longhand's specified value: a colour read
// with nothing of the element, as it is when it needs nothing of the
// element, else as the tree that waits for it, currentcolor, or auto.
type specifiedColour struct {
	kind  colourKind
	plain colour
	expr  colourExpr
	// modern marks a colour written in a form that computes in its own
	// space (a colour function of another space, color(), a mix, a
	// relative colour), where a legacy one, a name, a hex, rgb(), hsl() or
	// hwb(), computes in hexadecimal: the text writers tell them apart.
	modern bool
}

// computedColour is a colour longhand's computed value: the colour, and
// whether it is currentcolor or auto, which the computed style keeps
// beside the colour.
type computedColour struct {
	c       color.Color
	current bool
	auto    bool
}

// describedColour is a colour longhand described in three parts (decision
// 0299, phase 3), as described is: read turns the components of a
// declaration into its specified value, with nothing of the element;
// resolve works that value out on the element; store writes the computed
// value into the computed style. The store is a function, not a field,
// since a colour is written to two places, its field and its bit of
// CurrentColorFields, or three with auto's flag; inherit copies them from
// the parent, and anim is how the longhand moves.
type describedColour struct {
	read    func(v []Component) (specifiedColour, bool)
	resolve func(x *ctx, s specifiedColour) computedColour
	store   func(c *computed.Computed, v computedColour)
	inherit func(dst, src *computed.Computed)
	anim    anim
}

// prop is d in the table's shape, as described.prop is: what read gives
// is resolved and stored whether it read or not, the grammar's check
// keeping a value that reads as nothing from the table. A declaration
// reads once, at parse, and each element places what it read.
func (d describedColour) prop() prop {
	set := func(x *ctx, v []Component) {
		s, _ := d.read(v)
		d.store(x.c, d.resolve(x, s))
	}
	read := func(v []Component) (any, bool) {
		return d.read(v)
	}
	place := func(x *ctx, s any) {
		specified, ours := s.(specifiedColour)
		if !ours {
			panic(fmt.Sprintf("css: a %T placed on a colour longhand", s))
		}

		d.store(x.c, d.resolve(x, specified))
	}

	return prop{
		set:     set,
		inherit: d.inherit,
		anim:    d.anim,
		read:    read,
		place:   place,
		write:   checkedWriter(nil, d.read),
	}
}

// legacyColourSyntax reports c, a colour function, written in a legacy
// syntax, rgb(), hsl() or hwb() with every channel and no origin, which
// computes in hexadecimal, as contrast-color() does.
func legacyColourSyntax(c Component) bool {
	return legacyColorFunction(strings.ToLower(c.Text)) && !hasWord(c.Args, kwNone, "from")
}

// lateProp is prop for a colour longhand whose value read through
// variables the element settles as a late value (late.go), as
// described.lateProp is: the colour read then resolves light-dark() and
// the system colours in the element's scheme itself, so a late value
// settles as a value read at parse does.
func (d describedColour) lateProp() prop {
	p := d.prop()
	p.late = func(name string, v []Component) any {
		return lateOf(name, v, d.read)
	}
	p.settle = func(x *ctx, late any) (any, rules.Keyword, bool) {
		ours, isOurs := late.(*style.Late[specifiedColour])
		if !isOurs {
			panic(fmt.Sprintf("css: a %T settled on a colour longhand", late))
		}
		settled, ok := ours.For(x)
		switch {
		case !ok:
			return nil, rules.NoKeyword, false
		case settled.Keyword != rules.NoKeyword:
			return nil, settled.Keyword, true
		default:
			return settled.Specified, rules.NoKeyword, true
		}
	}

	return p
}

// readColourValue reads a colour longhand's value: currentcolor, auto
// where the longhand takes it, or a colour, read with nothing of the
// element; a colour written plain, a name or a hex, takes no tree. A
// value that is no colour reads as nothing, and computes as the
// transparent black an unreadable colour always did.
func readColourValue(auto bool) func(c Component) (specifiedColour, bool) {
	return func(c Component) (specifiedColour, bool) {
		switch {
		case isWord(c, kwCurrentColor):
			return specifiedColour{kind: colourCurrent}, true
		case auto && isWord(c, "auto"):
			return specifiedColour{kind: colourAuto}, true
		case c.Kind != Function && !isSystemColor(c):
			plain, err := plainColourOf(c)
			if err != nil {
				return specifiedColour{}, false
			}
			return specifiedColour{kind: colourPlain, plain: plain}, true
		}

		x, err := readColour(c, false)
		if err != nil {
			return specifiedColour{}, false
		}
		modern := c.Kind == Function && !legacyColourSyntax(c) && !strings.EqualFold(c.Text, fnContrastColor)
		if p, fixed := x.(plainExpr); fixed {
			return specifiedColour{kind: colourPlain, plain: p.C, modern: modern}, true
		}

		return specifiedColour{kind: colourWritten, expr: x, modern: modern}, true
	}
}

// isSystemColor reports whether c names a system colour, which the
// element's scheme decides.
func isSystemColor(c Component) bool {
	_, ok := systemColor(c, false)

	return ok
}

// resolveColour works s out on the element: currentcolor stands for cur,
// in a colour function too, a colour that waits for the element is
// worked out in its used scheme and its units.
func (x *ctx) resolveColour(s specifiedColour, cur color.Color) computedColour {
	switch s.kind {
	case colourPlain:
		return computedColour{c: linearOf(s.plain)}
	case colourCurrent:
		return computedColour{c: cur, current: true}
	case colourAuto:
		return computedColour{auto: true}
	case colourWritten:
	}
	if s.expr == nil {
		return computedColour{}
	}
	if _, isCurrent := sideOfScheme(s.expr, x.c.Dark).(currentExpr); isCurrent {
		return computedColour{c: cur, current: true}
	}

	env := colourEnv{Cur: sRGBOf(cur), HasCur: true, Units: x, Dark: x.c.Dark}

	return computedColour{c: linearOf(s.expr.Eval(env))}
}

// sideOfScheme is the expression e stands for in a scheme: the side of
// light-dark() that scheme picks, through nested ones; e itself otherwise.
func sideOfScheme(e colourExpr, dark bool) colourExpr {
	for {
		pair, isPair := e.(lightDarkExpr)
		if !isPair {
			return e
		}
		e = pair.Light
		if dark {
			e = pair.Dark
		}
	}
}

// sRGBOf is c, a linear colour, as the sRGB colour the colour functions
// read currentcolor as.
func sRGBOf(c color.Color) Color {
	in := c.SRGB()

	return Color{R: float64(in[0]), G: float64(in[1]), B: float64(in[2]), A: float64(c.A)}
}

// describedColor is a colour longhand stored in the field get reads,
// currentcolor standing for the element's colour, moving as how says.
func describedColor(get func(*computed.Computed) *color.Color, how interp[color.Color]) describedColour {
	return describedColour{
		read: one(readColourValue(false)),
		resolve: func(x *ctx, s specifiedColour) computedColour {
			return x.resolveColour(s, x.c.Color)
		},
		store: func(c *computed.Computed, v computedColour) {
			*get(c) = v.c
		},
		inherit: func(dst, src *computed.Computed) {
			*get(dst) = *get(src)
		},
		anim: how.on(get),
	}
}

// describedCurrentColor is a colour longhand that may be currentcolor,
// marked by f: two currentcolors are the same value, whatever colour each
// stands for.
func describedCurrentColor(f computed.CurrentColorFields, get func(*computed.Computed) *color.Color) describedColour {
	d := describedColor(get, colors)
	d.store = func(c *computed.Computed, v computedColour) {
		*get(c) = v.c
		c.CurrentColor &^= f
		if v.current {
			c.CurrentColor |= f
		}
	}
	d.inherit = func(dst, src *computed.Computed) {
		*get(dst) = *get(src)
		dst.CurrentColor = dst.CurrentColor&^f | src.CurrentColor&f
	}
	d.anim = currentColorMoving(f, get)

	return d
}

// describedAutoColor is a colour longhand that may be auto, which leaves
// the colour as it was, or currentcolor, marked by f.
func describedAutoColor(
	f computed.CurrentColorFields,
	get func(*computed.Computed) (*color.Color, *bool),
) describedColour {
	return describedColour{
		read: one(readColourValue(true)),
		resolve: func(x *ctx, s specifiedColour) computedColour {
			return x.resolveColour(s, x.c.Color)
		},
		store: func(c *computed.Computed, v computedColour) {
			col, auto := get(c)
			*auto = v.auto
			c.CurrentColor &^= f
			if v.auto {
				return
			}
			*col = v.c
			if v.current {
				c.CurrentColor |= f
			}
		},
		inherit: func(dst, src *computed.Computed) {
			dc, da := get(dst)
			sc, sa := get(src)
			*dc, *da = *sc, *sa
			dst.CurrentColor = dst.CurrentColor&^f | src.CurrentColor&f
		},
		anim: autoColorMoving(f, get),
	}
}

// describedTextColor is color: currentcolor stands for the parent's
// colour, and the computed style notes whether the colour is the
// parent's.
func describedTextColor() describedColour {
	get := func(c *computed.Computed) *color.Color { return &c.Color }
	d := describedColor(get, colors)
	d.resolve = func(x *ctx, s specifiedColour) computedColour {
		return x.resolveColour(s, x.parent.Color)
	}
	d.store = func(c *computed.Computed, v computedColour) {
		c.Color = v.c
		c.ColorInherited = v.current
	}
	d.anim.kind = painted

	return d
}
