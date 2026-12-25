package cascade

import "github.com/lantervale/ember/internal/computed"

// described is the engine's half of a longhand described once (decision 0299,
// phase 3 and step 6 of ember#867): resolve turns the specified value the
// language's half (language) read into the computed one on the element; store
// is the field of the computed style that holds it, and how the way two
// computed values interpolate and the range they keep to. The text form and a value written from Go meet
// before resolve, so they cannot compute differently.
type described[Specified, Computed any] struct {
	resolve func(x *ctx, s Specified) Computed
	store   func(c *computed.Computed) *Computed
	how     interp[Computed]
}

// engine is d as the table holds it. What the language read is resolved and
// stored whether it read or not: the grammar's check is what keeps a value that
// reads as nothing from the table. A declaration reads once, at parse, and each
// element places what it read.
func (d described[Specified, Computed]) engine() engineProp {
	place := func(x *ctx, s Specified) {
		*d.store(x.c) = d.how.within(d.resolve(x, s))
	}
	inherit := func(dst, src *computed.Computed) {
		*d.store(dst) = *d.store(src)
	}
	value := func(c *computed.Computed) any {
		return *d.store(c)
	}

	return engineProp{
		inherit: inherit,
		anim:    d.how.on(d.store),
		place:   placing(place),
		settle:  settlesTo[Specified],
		value:   value,
	}
}
