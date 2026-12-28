package paint

import (
	"cmp"
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// marks is how many entries each layer that sorts by z-index, then by the document, holds.
type marks struct{ negative, positioned, positive int }

func (l *layers) marks() marks {
	return marks{
		negative:   len(l.negative),
		positioned: len(l.positioned),
		positive:   len(l.positive),
	}
}

// inDocumentOrder sorts the entries that b, a Shuffled box, brought into each layer after
// from.
func (l *layers) inDocumentOrder(b *box.Box, from marks) {
	byDocument(b, l.negative[from.negative:])
	byDocument(b, l.positioned[from.positioned:])
	byDocument(b, l.positive[from.positive:])
}

func byDocument(b *box.Box, entries []entry) {
	order := func(x, y entry) int { return documentOrder(b, x.b, y.b) }
	if !slices.IsSortedFunc(entries, order) {
		slices.SortStableFunc(entries, order)
	}
}

// byOrder is items, those of a flex or grid container, sorted by their order.
func byOrder(items []*box.Box) []*box.Box {
	sorted := slices.Clone(items)
	slices.SortStableFunc(sorted, func(x, y *box.Box) int { return cmp.Compare(orderOf(x), orderOf(y)) })

	return sorted
}

// orderOf is the order of item, a child of a flex or grid container: 0 for one out of the
// flow, which is no item.
func orderOf(item *box.Box) int {
	st := shown(item)
	if st.Position == computed.Absolute || st.Position == computed.FixedPosition {
		return 0
	}

	return st.Order
}

// itemOrder is the order of the item of b, a flex or grid container, that is held or holds
// it.
func itemOrder(b, held *box.Box) int {
	for held.Parent != nil && held.Parent != b {
		held = held.Parent
	}

	return orderOf(held)
}

// documentOrder compares two boxes b holds by the elements they come to b in, items by their
// order first: 0 for two that come in one, as that element says how they stand.
func documentOrder(b, x, y *box.Box) int {
	if b.Kind == box.Element && holdsItems(shown(b)) {
		if by := cmp.Compare(itemOrder(b, x), itemOrder(b, y)); by != 0 {
			return by
		}
	}

	in, other := cameIn(b, x), cameIn(b, y)
	switch {
	case in == other:
		return 0
	case dom.DrawnBefore(in, other):
		return -1
	}

	return 1
}

// cameIn is the element that held, a box b holds, came to b in: the outermost one below b
// that is laid out whole, a float, an inline-block, a block or one out of the flow; held's
// own for one that is only in b's lines.
func cameIn(b, held *box.Box) *dom.Node {
	in := held.Node
	for x := held; x != nil && x != b; x = x.Parent {
		if x.Kind == box.Element && !inLines(x) {
			in = x.Node
		}
	}

	return in
}

// inLines reports the box of an inline element, whose contents are in the lines round it.
func inLines(b *box.Box) bool {
	st := shown(b)

	return st.Display == computed.Inline && st.Float == computed.FloatNone &&
		st.Position != computed.Absolute && st.Position != computed.FixedPosition
}
