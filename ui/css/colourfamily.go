//ember:token-free
package css

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

// computedColour is a colour longhand's computed value: the colour, and
// whether it is currentcolor or auto, which the computed style keeps
// beside the colour.
type computedColour struct {
	c       color.Color
	current bool
	auto    bool
}

// describedColour is the engine's half of a colour longhand (decision 0299,
// phase 3), as described is: resolve works the colour its language read
// (colourLanguage) out on the element; store writes the computed value into
// the computed style. The store is a function, not a field,
// since a colour is written to two places, its field and its bit of
// CurrentColorFields, or three with auto's flag; inherit copies them from
// the parent, and anim is how the longhand moves.
type describedColour struct {
	resolve func(x *ctx, s specifiedColour) computedColour
	store   func(c *computed.Computed, v computedColour)
	inherit func(dst, src *computed.Computed)
	anim    anim
}

// prop is d met with its language l, in the table's shape, as described.prop
// is: what read gives is resolved and stored whether it read or not, the
// grammar's check keeping a value that reads as nothing from the table. A
// declaration reads once, at parse, and each element places what it read.
func (d describedColour) prop(l language[specifiedColour]) prop {
	place := func(x *ctx, s specifiedColour) {
		d.store(x.c, d.resolve(x, s))
	}

	return prop{
		set:     setOf(l.read, place),
		inherit: d.inherit,
		anim:    d.anim,
		read:    l.readAny(),
		place:   placing(place),
		write:   l.writeAny(),
	}
}

// lateProp is prop for a colour longhand whose value read through
// variables the element settles as a late value (late.go), as
// described.lateProp is: the colour read then resolves light-dark() and
// the system colours in the element's scheme itself, so a late value
// settles as a value read at parse does.
func (d describedColour) lateProp(l language[specifiedColour]) prop {
	return withLate(d.prop(l), l.read)
}

// resolveColour works s out on the element: currentcolor stands for cur,
// in a colour function too, a colour that waits for the element is
// worked out in its used scheme and its units.
func (x *ctx) resolveColour(s specifiedColour, cur color.Color) computedColour {
	switch s.Kind {
	case colourPlain:
		return computedColour{c: linearOf(s.Plain)}
	case colourCurrent:
		return computedColour{c: cur, current: true}
	case colourAuto:
		return computedColour{auto: true}
	case colourWritten:
	}
	if s.Expr == nil {
		return computedColour{}
	}
	if _, isCurrent := sideOfScheme(s.Expr, x.c.Dark).(currentExpr); isCurrent {
		return computedColour{c: cur, current: true}
	}

	env := colourEnv{Cur: sRGBOf(cur), HasCur: true, Units: x, Dark: x.c.Dark}

	return computedColour{c: linearOf(s.Expr.Eval(env))}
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
