package css

import (
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// shares is what each longhand of a shorthand reads of its share of the value,
// by the longhand's name and in its own type.
type shares map[string]any

// lateShorthand is the late value of the shorthand name whose value v is read
// through variables: on an element, v is substituted as a longhand's is
// (lateOf), split between the longhands, and each reads its share.
func lateShorthand(name string, v []Component) *style.Late[shares] {
	read := func(substituted []Component) (shares, bool) {
		written, err := expand(name, substituted)
		if err != nil {
			return nil, false
		}

		return readLonghands(written), true
	}

	return lateOf(name, v, read)
}

// settledShare is what the late value of the shorthand d gives its longhand
// name on the element: the share to place, or what the whole value settled to
// when that is a keyword of the cascade or nothing.
func (x *ctx) settledShare(name string, d *Declaration, late *style.Late[shares]) lateEntry {
	whole := x.settledShares(d, late)
	if !whole.ok || whole.keyword != rules.NoKeyword {
		return whole
	}
	byName, _ := whole.specified.(shares)
	share, read := byName[name]

	return lateEntry{specified: share, ok: read}
}

// settledShares is the shorthand d's late value settled on the element, once
// for all its longhands: one the element shares follows its custom properties
// when they change, and one of its own is kept beside it (ownShares).
func (x *ctx) settledShares(d *Declaration, late *style.Late[shares]) lateEntry {
	if own, done := x.ownShares[d]; done {
		return own
	}

	settled, shared := x.settled(settlesTo[shares], d, late)
	if shared {
		return settled
	}
	if x.ownShares == nil {
		x.ownShares = map[*Declaration]lateEntry{}
	}
	x.ownShares[d] = settled

	return settled
}
