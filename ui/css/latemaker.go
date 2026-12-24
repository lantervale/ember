package css

import (
	"fmt"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// withLate is p, a longhand reading its specified value with read, whose
// value read through variables the element settles as a late value
// (late.go): late makes it at parse, of the longhand's own specified type,
// and settle opens it on the element, giving what read gives, or the
// keyword of the cascade it settled to. The three described makers and
// the lists use it.
func withLate[Specified any](p prop, read func(v []Component) (Specified, bool)) prop {
	p.late = func(name, written string, v []Component) any {
		return lateOf(name, written, v, read)
	}
	p.settle = settlesTo[Specified]

	return p
}

// settlesTo opens a late value of a Specified on the element: what read gives,
// or the keyword of the cascade it settled to; false where it is invalid.
func settlesTo[Specified any](x *ctx, late any) (any, rules.Keyword, bool) {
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
