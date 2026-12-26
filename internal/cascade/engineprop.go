package cascade

import (
	"fmt"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// engineProp is the engine's half of a longhand, as the table holds it: how a
// specified value is placed on an element, copied when inherited, and animated.
// It names nothing of the language: no token, no text.
type engineProp struct {
	inherit func(dst, src *computed.Computed)
	// inheritIn, where set, is how an element given inherit takes the longhand
	// from its parent in place of inherit: one part of a value the style keeps
	// put together, which inherit copies whole.
	inheritIn func(x *ctx)
	anim      anim
	// place resolves and stores a specified value, behind an interface.
	place func(x *ctx, specified any)
	// settle is what the late value of a declaration read through variables
	// settles to on the element: the specified value to place, or the keyword
	// of the cascade; false where it is invalid there.
	settle func(x *ctx, late any) (any, rules.Keyword, bool)
	// value is the computed value, for the language to write while the longhand
	// moves; nil for one the computed style keeps in several fields.
	value func(c *computed.Computed) any
}

// painted has p interpolate in Shown alone.
func (p engineProp) painted() engineProp {
	p.anim.kind = painted

	return p
}

// still has p take no part in transitions and animations, as a property CSS
// calls not animatable, and as direction, writing-mode and unicode-bidi do.
func (p engineProp) still() engineProp {
	p.anim = anim{kind: still}

	return p
}

// placing is place behind an interface, as the table holds it: a value of
// another type is a fault of the table.
func placing[Specified any](place func(x *ctx, s Specified)) func(x *ctx, specified any) {
	return func(x *ctx, specified any) {
		ours, isOurs := specified.(Specified)
		if !isOurs {
			panic(fmt.Sprintf("css: a %T placed on a longhand reading %T", specified, ours))
		}

		place(x, ours)
	}
}

// settlesTo opens a late value of a Specified on the element: the value it
// settles to, or the keyword of the cascade; false where it is invalid.
func settlesTo[Specified any](x *ctx, late any) (any, rules.Keyword, bool) {
	ours, isOurs := late.(*rules.Late[Specified])
	if !isOurs {
		panic(fmt.Sprintf("css: a %T settled on a longhand reading %T", late, *new(Specified)))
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

// TakesPart reports whether the longhand name takes part in animations; a name
// with no entry does.
func TakesPart(name string) bool {
	p, known := engineProps[name]

	return !known || p.anim.kind != still
}
