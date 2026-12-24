//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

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

// engine is d as the table holds it, as described.engine is.
func (d describedFlagged[Specified, Computed]) engine() engineProp {
	place := func(x *ctx, s Specified) {
		d.store(x.c, d.resolve(x, s))
	}

	return engineProp{
		inherit: d.inherit,
		anim:    d.anim,
		place:   placing(place),
		settle:  settlesTo[Specified],
	}
}

// lateProp is d met with its language l, in the table's shape, as
// described.lateProp is.
func (d describedFlagged[Specified, Computed]) lateProp(l language[Specified]) prop {
	return prop{engineProp: d.engine(), languageProp: l.prop()}
}
