package css

import (
	"github.com/lantervale/ember/ui/internal/rules"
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
// name on the element: the specified value to place, or the keyword of the
// cascade the whole value settled to; false where it is invalid here.
func (x *ctx) settledShare(name string, d *Declaration, late *style.Late[shares]) (any, rules.Keyword, bool) {
	settled := x.settledShares(d, late)
	if !settled.ok || settled.keyword != rules.NoKeyword {
		return nil, settled.keyword, settled.ok
	}
	byName, _ := settled.specified.(shares)
	share, read := byName[name]

	return share, rules.NoKeyword, read
}

// settledShares is the shorthand d's late value settled on the element, once
// for all its longhands: shared as a longhand's is (settled), or kept for the
// element alone when it is not (ownShares), since a shared one follows the
// element's custom properties when they change.
func (x *ctx) settledShares(d *Declaration, late *style.Late[shares]) lateEntry {
	if own, done := x.ownShares[d]; done {
		return own
	}

	specified, keyword, ok := x.settled(settlesTo[shares], d, late)
	settled := lateEntry{specified: specified, keyword: keyword, ok: ok}
	if x.sharesSettled(d) {
		return settled
	}
	if x.ownShares == nil {
		x.ownShares = map[*Declaration]lateEntry{}
	}
	x.ownShares[d] = settled

	return settled
}

// sharesSettled reports whether d's late value is kept for the elements whose
// custom properties are x's.
func (x *ctx) sharesSettled(d *Declaration) bool {
	key, keyed := x.subKeyOf(d)
	if !keyed {
		return false
	}
	_, shared := x.varsCache.subs.findSettled(key)

	return shared
}
