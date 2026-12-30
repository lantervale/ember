package cascade

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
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
	resolve func(x *ctx, s values.ColourValue) computedColour
	store   func(c *computed.Computed, v computedColour)
	inherit func(dst, src *computed.Computed)
	anim    anim
}

// engine is d as the table holds it, as described.engine is.
func (d describedColour) engine() engineProp {
	place := func(x *ctx, s values.ColourValue) {
		d.store(x.c, d.resolve(x, s))
	}

	return engineProp{
		inherit: d.inherit,
		anim:    d.anim,
		place:   placing(place),
		settle:  settlesTo[values.ColourValue],
	}
}

// resolveColour works s out on the element: currentcolor stands for cur,
// in a colour function too, a colour that waits for the element is
// worked out in its used scheme and its units.
func (x *ctx) resolveColour(s values.ColourValue, cur color.Color) computedColour {
	switch s.Kind {
	case values.ColourPlain:
		return computedColour{c: s.Plain.Linear()}
	case values.ColourCurrent:
		return computedColour{c: cur, current: true}
	case values.ColourAuto:
		return computedColour{auto: true}
	case values.ColourWritten:
	}
	if s.Expr == nil {
		return computedColour{}
	}
	if _, isCurrent := values.SideOfScheme(s.Expr, x.c.Dark).(values.Current); isCurrent {
		return computedColour{c: cur, current: true}
	}

	env := values.Env{Cur: values.SRGBOf(cur), HasCur: true, Units: x, Dark: x.c.Dark, Asked: &x.asked}

	return computedColour{c: s.Expr.Eval(env).Linear()}
}

// describedColor is a colour longhand stored in the field get reads,
// currentcolor standing for the element's colour, moving as how says.
func describedColor(get func(*computed.Computed) *color.Color, how interp[color.Color]) describedColour {
	return describedColour{
		resolve: func(x *ctx, s values.ColourValue) computedColour {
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
		resolve: func(x *ctx, s values.ColourValue) computedColour {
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
	d.resolve = func(x *ctx, s values.ColourValue) computedColour {
		return x.resolveColour(s, x.parent.Color)
	}
	d.store = func(c *computed.Computed, v computedColour) {
		c.Color = v.c
		c.ColorInherited = v.current
	}
	d.anim.kind = painted
	d.anim.layer = func(dst, under, a, b *computed.Computed, t float32, c composite) bool {
		dst.Color = layeredColor(under.Color, a.Color, b.Color, t, c)

		return true
	}

	return d
}
