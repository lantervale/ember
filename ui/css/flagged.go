//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// describedFlagged is the engine's half of a longhand whose computed value is
// several fields of the computed style, a value and the flags its word sets
// beside it, described as described is: resolve the same, store a function
// writing those fields, inherit copying them from the parent, anim how the
// longhand moves. The first is display (displayfamily.go); the colour
// longhands have their own (describedColour), their store writing a field
// and a bit.
type describedFlagged[Specified, Computed any] struct {
	resolve func(x *ctx, s Specified) Computed
	store   func(c *computed.Computed, v Computed)
	inherit func(dst, src *computed.Computed)
	anim    anim
}

// prop is d met with its language l, in the table's shape, as described.prop
// is: what read gives is resolved and stored whether it read or not, the
// grammar's check keeping a value that reads as nothing from the table. A
// declaration reads once, at parse, and each element places what it read.
func (d describedFlagged[Specified, Computed]) prop(l language[Specified]) prop {
	place := func(x *ctx, s Specified) {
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

// lateProp is prop for a longhand whose value read through variables the
// element settles as a late value (late.go), as described.lateProp is.
func (d describedFlagged[Specified, Computed]) lateProp(l language[Specified]) prop {
	p := d.prop(l)
	p.late = l.late
	p.settle = settled[Specified]

	return p
}
