package cascade //nolint:testpackage // tests the unexported interpolation

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestAFilterBlendedPastItsRangeIsClamped(t *testing.T) {
	from := []computed.Filter{
		{Kind: computed.Sepia, Amount: 0.5},
		{Kind: computed.Brightness, Amount: 0.5},
		{Kind: computed.HueRotate, Amount: 10},
	}
	to := []computed.Filter{
		{Kind: computed.Sepia, Amount: 1},
		{Kind: computed.Brightness, Amount: 0},
		{Kind: computed.HueRotate, Amount: 20},
	}

	got, ok := lerpFilters(from, to, 1.5)

	want := []computed.Filter{
		{Kind: computed.Sepia, Amount: 1},
		{Kind: computed.Brightness, Amount: 0},
		{Kind: computed.HueRotate, Amount: 25},
	}
	if !ok || !slicesEqual(got, want) {
		t.Errorf("%+v %v, want %+v", got, ok, want)
	}
}

func TestAFilterAccumulatedPastItsRangeIsKeptWhole(t *testing.T) {
	a := []computed.Filter{{Kind: computed.Brightness, Amount: 0.25}}
	b := []computed.Filter{{Kind: computed.Brightness, Amount: 0.5}}

	got, ok := addFilters(a, b, true)

	want := []computed.Filter{{Kind: computed.Brightness, Amount: -0.25}}
	if !ok || !slicesEqual(got, want) {
		t.Errorf("%+v %v, want %+v", got, ok, want)
	}
}

func slicesEqual(a, b []computed.Filter) bool {
	return filters.equal(a, b)
}
