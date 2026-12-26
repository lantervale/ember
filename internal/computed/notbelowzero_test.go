package computed_test

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestALengthNotBelowZero(t *testing.T) {
	mixed := computed.Length{Kind: computed.Fixed, Px: -40, Percent: 10, IsPercent: true}
	held := mixed
	held.Floored = true
	trackLimit := computed.Length{Kind: computed.FitContent, Px: -40}
	noTrack := computed.Length{Kind: computed.FitContent}
	lessThanItsContent := computed.Length{Kind: computed.FitContent, Sized: true, Scale: 1, Px: -40}
	lessAPercentage := computed.Length{Kind: computed.FitContent, Sized: true, Scale: 2, Percent: -10, IsPercent: true}
	floored := computed.Length{Kind: computed.Fixed, Px: -30, Floored: true}

	cases := []struct {
		name         string
		length, want computed.Length
	}{
		{"a length above", computed.Px(12), computed.Px(12)},
		{"a length below", computed.Px(-12), computed.Px(0)},
		{"a percentage below", computed.Percent(-5), computed.Percent(0)},
		{"a length and a percentage", mixed, held},
		{"a grid share below", computed.Length{Kind: computed.Fr, Px: -1}, computed.Length{Kind: computed.Fr}},
		{"a track's fit-content() below", trackLimit, noTrack},
		{"a size less a length", lessThanItsContent, lessThanItsContent},
		{"a size less a percentage", lessAPercentage, lessAPercentage},
		{"a keyword", computed.Length{Kind: computed.Auto}, computed.Length{Kind: computed.Auto}},
		{"a length below, floored where it is used", floored, floored},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := c.length.NotBelowZero()
			if got != c.want {
				t.Errorf("%+v, want %+v", got, c.want)
			}
		})
	}
}

func TestAFlooredLengthIsHeldOnlyWhereItsReferenceTakesItBelow(t *testing.T) {
	length := computed.Length{Kind: computed.Fixed, Px: -40, Percent: 10, IsPercent: true}.NotBelowZero()

	for reference, want := range map[float32]float32{100: 0, 400: 0, 1000: 60} {
		if got := length.At(reference); got != want {
			t.Errorf("against %v it is %v, want %v", reference, got, want)
		}
	}
}
