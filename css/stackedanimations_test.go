package css //nolint:testpackage // reads shown styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
