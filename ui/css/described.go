package css

import (
	"fmt"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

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

// prop is d met with its language l, in the table's shape, until the table
// parts in two and takes the halves as they are. What read gives is resolved
// and stored whether it read or not, as the table did before the split: the
// grammar's check is what keeps a value that reads as nothing from the table,
// and what read says of it is for the typed path, which has no such check.
// A declaration reads once, at parse, and each element places what it read.
func (d described[Specified, Computed]) prop(l language[Specified]) prop {
	place := func(x *ctx, s Specified) {
		*d.store(x.c) = d.resolve(x, s)
	}
	inherit := func(dst, src *computed.Computed) {
		*d.store(dst) = *d.store(src)
	}

	return prop{
		set:     setOf(l.read, place),
		inherit: inherit,
		anim:    d.how.on(d.store),
		read:    l.readAny(),
		place:   placing(place),
		write:   l.writeAny(),
	}
}

// lateProp is prop for a longhand whose value read through variables the
// element settles as a late value (late.go): the language makes it at parse,
// of the longhand's own specified type, and the engine settles it on the
// element.
func (d described[Specified, Computed]) lateProp(l language[Specified]) prop {
	p := d.prop(l)
	p.late = l.late
	p.settle = settled[Specified]

	return p
}

// placing is place behind an interface, as the table holds it: a value of
// another type is a fault of the table.
func placing[Specified any](place func(x *ctx, s Specified)) func(x *ctx, s any) {
	return func(x *ctx, s any) {
		specified, ours := s.(Specified)
		if !ours {
			panic(fmt.Sprintf("css: a %T placed on a longhand reading %T", s, specified))
		}

		place(x, specified)
	}
}

// setOf stores a value from its tokens, read then placed: the table's shape
// before the split, which goes with the last caller of set (ember#867
// step 6).
func setOf[Specified any](
	read func(v []Component) (Specified, bool),
	place func(x *ctx, s Specified),
) func(x *ctx, v []Component) {
	return func(x *ctx, v []Component) {
		s, _ := read(v)
		place(x, s)
	}
}

// settled opens the late value of a longhand reading Specified on the
// element: what read gives, or the keyword of the cascade it settled to;
// false where it is invalid there.
func settled[Specified any](x *ctx, late any) (any, rules.Keyword, bool) {
	ours, isOurs := late.(*style.Late[Specified])
	if !isOurs {
		panic(fmt.Sprintf("css: a %T settled on a longhand reading %T", late, *new(Specified)))
	}
	value, ok := ours.For(x)
	switch {
	case !ok:
		return nil, rules.NoKeyword, false
	case value.Keyword != rules.NoKeyword:
		return nil, value.Keyword, true
	default:
		return value.Specified, rules.NoKeyword, true
	}
}

// widthProp is width, the first longhand described in three parts: a
// length-percentage or a sizing keyword read, resolved on the element and
// stored as the box's width, interpolating as a size does.
func widthProp() prop {
	width := func(c *computed.Computed) *computed.Length { return &c.Size.Width }

	return sizeAnimated(describedLength(width, sizeLength).lateProp(lengthLanguage()), width)
}
