package computed_test

import (
	"math"
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestAnIntegerIsHeldIn32Bits(t *testing.T) {
	for given, want := range map[float64]int{
		1.5:          2,
		-1.5:         -1,
		math.Inf(1):  math.MaxInt32,
		math.Inf(-1): math.MinInt32,
		1e12:         math.MaxInt32,
	} {
		if got := computed.Whole(given); got != want {
			t.Errorf("%v is %d, want %d", given, got, want)
		}
	}

	if got := computed.Whole(math.NaN()); got != 0 {
		t.Errorf("NaN is %d, want 0", got)
	}
}

func TestAnInfiniteAngleTurnsNothing(t *testing.T) {
	infinite := computed.Finite(math.Inf(1), computed.MaxAngle)
	if got := computed.Radians(float64(infinite)); got != 0 {
		t.Errorf("an infinite angle is %v radians, want 0", got)
	}

	if got := computed.Radians(180); got != math.Pi {
		t.Errorf("180 degrees are %v radians, want pi", got)
	}
}
