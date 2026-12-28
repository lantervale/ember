package cascade //nolint:testpackage // reads the package's interpolations

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestTwoFilterElementsFlipAndOneMovesWithItself(t *testing.T) {
	a := []computed.Filter{{Kind: computed.FilterURL, Ref: "a"}}

	if _, ok := lerpFilters(a, []computed.Filter{{Kind: computed.FilterURL, Ref: "b"}}, 0.5); ok {
		t.Error("two filter elements flip")
	}
	if got, ok := lerpFilters(a, a, 0.5); !ok || got[0] != a[0] {
		t.Errorf("one with itself: %+v", got)
	}
}
