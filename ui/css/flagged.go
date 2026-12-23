package css

import (
	"fmt"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// describedFlagged is a longhand whose computed value is several fields of
// the computed style, a value and the flags its word sets beside it,
// described in three parts as described is: read and resolve the same,
// store a function writing those fields, inherit copying them from the
// parent, anim how the longhand moves. The first is display
// (displayfamily.go); the colour longhands have their own (describedColour),
// their store writing a field and a bit.
type describedFlagged[Specified, Computed any] struct {
	read    func(v []Component) (Specified, bool)
	resolve func(x *ctx, s Specified) Computed
	store   func(c *computed.Computed, v Computed)
	inherit func(dst, src *computed.Computed)
	anim    anim
}

// prop is d in the table's shape, as described.prop is: what read gives is
// resolved and stored whether it read or not, the grammar's check keeping a
// value that reads as nothing from the table. A declaration reads once, at
// parse, and each element places what it read.
func (d describedFlagged[Specified, Computed]) prop() prop {
	set := func(x *ctx, v []Component) {
		s, _ := d.read(v)
		d.store(x.c, d.resolve(x, s))
	}
	read := func(v []Component) (any, bool) {
		return d.read(v)
	}
	place := func(x *ctx, s any) {
		specified, ours := s.(Specified)
		if !ours {
			panic(fmt.Sprintf("css: a %T placed on a longhand reading %T", s, specified))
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

// lateProp is prop for a longhand whose value read through variables the
// element settles as a late value (late.go), as described.lateProp is.
func (d describedFlagged[Specified, Computed]) lateProp() prop {
	p := d.prop()
	p.late = func(name string, v []Component) any {
		return lateOf(name, v, d.read)
	}
	p.settle = func(x *ctx, late any) (any, rules.Keyword, bool) {
		ours, isOurs := late.(*style.Late[Specified])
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

	return p
}
