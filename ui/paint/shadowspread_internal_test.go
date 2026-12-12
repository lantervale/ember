package paint

import (
	"math"
	"testing"
)

func TestASpreadGrowsARadiusAsCSSDoes(t *testing.T) {
	for _, tc := range []struct {
		r, spread, coverage, want float32
	}{
		{r: 60, spread: 50, coverage: 0.2, want: 110},
		{r: 20, spread: 50, coverage: 1, want: 70},
		{r: 20, spread: 50, coverage: 0.2, want: 59.29},
		{r: 4, spread: 50, coverage: 0.2, want: 15.37},
		{r: 0, spread: 50, coverage: 0, want: 0},
	} {
		got := spreadRadius(tc.r, tc.spread, tc.coverage)

		if math.Abs(float64(got-tc.want)) > 0.01 {
			t.Errorf("%v grown by %v at coverage %v: %v, want %v", tc.r, tc.spread, tc.coverage, got, tc.want)
		}
	}
}
