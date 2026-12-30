package css //nolint:testpackage // reads shown styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
)

// TestAnAnimationTakesTheSumUnderItWhole has a second animation take its share of what
// the first gives, 1.5, and not of the 1 an opacity or an alpha is held to. The values are
// those of Chrome 158.
func TestAnAnimationTakesTheSumUnderItWhole(t *testing.T) {
	tr, _, d, _ := animationPage(t, `
		@keyframes add {
			50% {
				opacity: 0.5;
				color: rgb(10, 20, 30);
			}
		}

		@keyframes over {
			from {
				opacity: 0.3;
				color: rgba(0, 0, 0, 0);
			}
		}

		div {
			opacity: 1;
			color: rgba(0, 100, 0, 0.5);
			animation: add 10s linear -5s paused, over 10s linear -3s paused;
			animation-composition: accumulate, replace;
		}
	`)
	tr.Step(0)

	assert.InDelta(t, 0.66, shown(d).Opacity, 1e-4)
	assert.InDelta(t, 0.45, shown(d).Color.A, 1e-4)
}

// TestAListOfColoursAddedThenFlippedIsHeld has two lists that add up and do not
// interpolate: the sum is shown as it is.
func TestAListOfColoursAddedThenFlippedIsHeld(t *testing.T) {
	tr, _, d, _ := animationPage(t, `
		@keyframes flip {
			from {
				column-rule-color: red, blue;
			}

			to {
				column-rule-color: red, repeat(auto, blue);
			}
		}

		div {
			column-rule-color: black, black;
			animation: flip 10s linear -2s paused;
			animation-composition: add;
		}
	`)
	tr.Step(0)

	want := []color.Color{color.RGB(1, 0, 0), color.RGB(0, 0, 1)}
	got := shown(d).ColumnRuleColors.Leading
	require.Len(t, got, len(want))

	for i, c := range got {
		assert.InDeltaSlice(t, channels(want[i]), channels(c), 1e-5)
	}
}

func channels(c color.Color) []float32 {
	return []float32{c.R, c.G, c.B, c.A}
}
