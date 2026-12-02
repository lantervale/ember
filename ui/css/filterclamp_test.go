package css //nolint:testpackage // tests the unexported interpolation

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestAFilterBlendedPastItsRangeIsClamped(t *testing.T) {
	from := []style.Filter{
		{Kind: style.Sepia, Amount: 0.5},
		{Kind: style.Brightness, Amount: 0.5},
		{Kind: style.HueRotate, Amount: 10},
	}
	to := []style.Filter{
		{Kind: style.Sepia, Amount: 1},
		{Kind: style.Brightness, Amount: 0},
		{Kind: style.HueRotate, Amount: 20},
	}

	got, ok := lerpFilters(from, to, 1.5)

	want := []style.Filter{
		{Kind: style.Sepia, Amount: 1},
		{Kind: style.Brightness, Amount: 0},
		{Kind: style.HueRotate, Amount: 25},
	}
	if !ok || !slicesEqual(got, want) {
		t.Errorf("%+v %v, want %+v", got, ok, want)
	}
}

func TestAFilterAccumulatedPastItsRangeIsKeptWhole(t *testing.T) {
	a := []style.Filter{{Kind: style.Brightness, Amount: 0.25}}
	b := []style.Filter{{Kind: style.Brightness, Amount: 0.5}}

	got, ok := addFilters(a, b, true)

	want := []style.Filter{{Kind: style.Brightness, Amount: -0.25}}
	if !ok || !slicesEqual(got, want) {
		t.Errorf("%+v %v, want %+v", got, ok, want)
	}
}

func slicesEqual(a, b []style.Filter) bool {
	return filters.equal(a, b)
}
