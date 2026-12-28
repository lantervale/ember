package box

import (
	"iter"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// InPositionedInline reports a positioned inline element between b and the box it is in. It
// has no box above b, and yet it is the containing block of an absolute box in b.
func (b *Box) InPositionedInline() bool { return b.PositionedInline() != nil }

// PositionedInline is the nearest such element, nil for none.
func (b *Box) PositionedInline() *dom.Node {
	for e := range b.between() {
		st := dom.Data(e).Style
		if st != nil && st.Display == computed.Inline && st.Position != computed.Static {
			return e
		}
	}

	return nil
}

// HeldBetween reports whether e stands between b and the box it is in, and so holds b
// though its own box is not above b's.
func (b *Box) HeldBetween(e *dom.Node) bool {
	for p := range b.between() {
		if p == e {
			return true
		}
	}

	return false
}

// between is the elements between b's and that of the box it is in, the innermost first.
func (b *Box) between() iter.Seq[*dom.Node] {
	return func(yield func(*dom.Node) bool) {
		if b.Node == nil {
			return
		}
		round := b.Parent
		for round != nil && round.Node == nil {
			round = round.Parent
		}
		if round == nil {
			return
		}

		for p := dom.DrawnIn(b.Node); p != nil && p != round.Node; p = dom.DrawnIn(p) {
			if !yield(p) {
				return
			}
		}
	}
}
