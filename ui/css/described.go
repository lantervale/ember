package css

import "github.com/lantervale/ember/ui/internal/computed"

// described is a longhand described once, in three parts (decision 0299, phase
// 3): read turns the components of a declaration into its specified value, with
// nothing of the element; resolve turns that value into the computed one on the
// element; store is the field of the computed style that holds it, and how the
// way two computed values interpolate. The text form and a value written from
// Go meet before resolve, so they cannot compute differently.
type described[Specified, Computed any] struct {
	read    func(v []Component) (Specified, bool)
	resolve func(x *ctx, s Specified) Computed
	store   func(c *computed.Computed) *Computed
	how     interp[Computed]
}

// prop is d in the table's shape, until every longhand is described this way
// and the table takes the three parts as they are. What read gives is resolved
// and stored whether it read or not, as the table did before the split: the
// grammar's check is what keeps a value that reads as nothing from the table,
// and what read says of it is for the typed path, which has no such check.
func (d described[Specified, Computed]) prop() prop {
	set := func(x *ctx, v []Component) {
		s, _ := d.read(v)
		*d.store(x.c) = d.resolve(x, s)
	}
	inherit := func(dst, src *computed.Computed) {
		*d.store(dst) = *d.store(src)
	}
	reads := func(v []Component) bool {
		_, ok := d.read(v)
		return ok
	}

	return prop{set: set, inherit: inherit, anim: d.how.on(d.store), reads: reads}
}

// one reads a value of one component with read; a value of none reads as
// nothing.
func one[Specified any](read func(c Component) (Specified, bool)) func(v []Component) (Specified, bool) {
	return func(v []Component) (Specified, bool) {
		if len(v) == 0 {
			var none Specified
			return none, false
		}

		return read(v[0])
	}
}

// widthProp is width, the first longhand described in three parts: a
// length-percentage or a sizing keyword read, resolved on the element and
// stored as the box's width, interpolating as a size does.
func widthProp() prop {
	width := func(c *computed.Computed) *computed.Length { return &c.Size.Width }
	d := described[specifiedLength, computed.Length]{
		read:    one(readLength),
		resolve: (*ctx).resolveLength,
		store:   width,
		how:     sizeLength,
	}

	return sizeAnimated(d.prop(), width)
}
