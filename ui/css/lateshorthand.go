package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// shares is what each longhand of a shorthand reads of its share of the value,
// in its own type and in the order shorthands lists them; nil for one that
// reads nothing.
type shares []any

// lateShorthand is the late value of the shorthand name whose value v is read
// through variables: on an element, v is substituted as a longhand's is
// (lateOf), split between the longhands, and each reads its share.
func lateShorthand(name, written string, v []Component) *style.Late[shares] {
	longhands := shorthands[name]
	read := func(substituted []Component) (shares, bool) {
		written, err := expand(name, substituted)
		if err != nil {
			return nil, false
		}

		return readShares(longhands, written), true
	}

	return lateOf(name, written, v, read)
}

// readShares is what each of a shorthand's longhands reads of its share. Sides
// given one value, as margin gives its four, read it once.
func readShares(longhands []string, written map[string][]Component) shares {
	specified := make(shares, len(longhands))
	for i, longhand := range longhands {
		share := written[longhand]
		alike := sideReadingAsLike(longhands[:i], written, longhand)
		if alike >= 0 {
			specified[i] = specified[alike]
			continue
		}
		specified[i], _ = readShare(longhand, share)
	}

	return specified
}

// sideReadingAsLike is the place among longhands of one that differs from
// longhand by its side or corner alone, and was given the same share: it reads
// the same. -1 for none.
func sideReadingAsLike(longhands []string, written map[string][]Component, longhand string) int {
	share := written[longhand]
	ofSide := sideless[longhand]
	if ofSide == "" || len(share) == 0 {
		return -1
	}
	for i, other := range longhands {
		given := written[other]
		same := len(given) == len(share) && &given[0] == &share[0]
		if same && sideless[other] == ofSide {
			return i
		}
	}

	return -1
}

// sideless are the longhands of a side or a corner, by name, each with its name
// without them: those that share one read a value alike.
//
//nolint:gochecknoglobals // derived from the properties
var sideless = func() map[string]string {
	sides := strings.NewReplacer("top", "", "right", "", "bottom", "", "left", "")
	names := map[string]string{}
	for name := range properties {
		ofSide := sides.Replace(name)
		if ofSide != name {
			names[name] = ofSide
		}
	}

	return names
}()

// settledShare is what the late value of the shorthand d gives its longhand
// name on the element: the share to place, or what the whole value settled to
// when that is a keyword of the cascade or nothing.
func (x *ctx) settledShare(name string, d *Declaration, late *style.Late[shares]) lateEntry {
	whole := x.settledShares(d, late)
	if !whole.ok || whole.keyword != rules.NoKeyword {
		return whole
	}
	specified, _ := whole.specified.(shares)
	place := slices.Index(shorthands[d.Name()], name)
	if place < 0 {
		return lateEntry{}
	}

	return lateEntry{specified: specified[place], ok: specified[place] != nil}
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
