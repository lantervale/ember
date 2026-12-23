package selectors //nolint:testpackage // reaches the restyle pass's memory

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/dom"
)

// An element's place among many siblings is found once for them all
// through a restyle pass, and afresh outside one, where the tree moves.
func TestASiblingsPlaceIsRememberedThroughAPass(t *testing.T) {
	parent := dom.NewElement(dom.Div)
	for range 12 {
		parent.Append(dom.NewElement(dom.Span))
	}
	kids := parent.Children()
	places := func(when string) {
		for want, kid := range kids {
			if got := placeOf(kids, kid); got != want {
				t.Errorf("%s: the child %d is placed %d", when, want, got)
			}
		}
	}

	places("outside a pass")
	BeginPass()
	places("in a pass")
	EndPass()

	parent.Remove(kids[3])
	kids = parent.Children()
	places("after a change outside the pass")
	if pass.places != nil {
		t.Error("the pass's memory outlives it")
	}
}
