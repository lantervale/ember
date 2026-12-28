package box

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// InPositionedInline reports a positioned inline element between b and the box it is in. It
// has no box above b, and yet it is the containing block of an absolute box in b.
func (b *Box) InPositionedInline() bool {
	if b.Node == nil {
		return false
	}
	round := b.Parent
	for round != nil && round.Node == nil {
		round = round.Parent
	}
	if round == nil {
		return false
	}

	for p := dom.DrawnIn(b.Node); p != nil && p != round.Node; p = dom.DrawnIn(p) {
		st := dom.Data(p).Style
		if st != nil && st.Display == computed.Inline && st.Position != computed.Static {
			return true
		}
	}

	return false
}
