//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// described is the engine's half of a longhand described once (decision 0299,
// phase 3 and step 6 of ember#867): resolve turns the specified value the
// language's half (language) read into the computed one on the element; store
// is the field of the computed style that holds it, and how the way two
// computed values interpolate. The text form and a value written from Go meet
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
		*d.store(x.c) = d.resolve(x, s)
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

// lateProp is d met with its language l, in the table's shape. Its value read
// through variables is late: made at parse, and settled on the element (late.go).
func (d described[Specified, Computed]) lateProp(l language[Specified]) prop {
	return prop{engineProp: d.engine(), languageProp: l.prop()}
}

// widthProp is width, the first longhand described in three parts: a
// length-percentage or a sizing keyword read, resolved on the element and
// stored as the box's width, interpolating as a size does.
func widthProp() prop {
	width := func(c *computed.Computed) *computed.Length { return &c.Size.Width }

	return sizeAnimated(describedLength(width, sizeLength).lateProp(lengthLanguage()), width)
}
