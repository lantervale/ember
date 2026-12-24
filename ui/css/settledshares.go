//ember:token-free
package css

import (
	"slices"

	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// Shares is what each longhand of a shorthand reads of its share of the value,
// in its own type and in the order properties.Shorthands lists them; nil for one that
// reads nothing.
type Shares []any

// settledShare is what the late value of the shorthand d gives its longhand
// name on the element: the share to place, or what the whole value settled to
// when that is a keyword of the cascade or nothing.
func (x *ctx) settledShare(name string, d *rules.Declaration, late *rules.Late[Shares]) LateEntry {
	whole := x.settledShares(d, late)
	if !whole.Ok || whole.Keyword != rules.NoKeyword {
		return whole
	}
	specified, _ := whole.Specified.(Shares)
	place := slices.Index(properties.Shorthands[d.Name()], name)
	if place < 0 {
		return LateEntry{}
	}

	return LateEntry{Specified: specified[place], Ok: specified[place] != nil}
}

// settledShares is the shorthand d's late value settled on the element, once
// for all its longhands: one the element shares follows its custom properties
// when they change, and one of its own is kept beside it (ownShares).
func (x *ctx) settledShares(d *rules.Declaration, late *rules.Late[Shares]) LateEntry {
	if own, done := x.ownShares[d]; done {
		return own
	}

	settled, shared := x.settled(settlesTo[Shares], d, late)
	if shared {
		return settled
	}
	if x.ownShares == nil {
		x.ownShares = map[*rules.Declaration]LateEntry{}
	}
	x.ownShares[d] = settled

	return settled
}
