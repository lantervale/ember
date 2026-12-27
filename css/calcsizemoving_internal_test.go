package css

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

func TestAMovingMinOrMaxSizeIsWrittenAsItsCalcSize(t *testing.T) {
	s := computed.Blank()
	s.MinSize.Width = computed.Length{Kind: computed.Auto, Sized: true, Scale: 1.3, Px: -6}
	s.MaxSize.Height = computed.Length{Kind: computed.Stretch, Sized: true, Scale: -0.3}
	s.MinSize.Height = computed.Px(12)
	s.MaxSize.Width = computed.Length{Kind: computed.FitContent, Sized: true, Scale: 1, Px: 200}

	assert.Equal(t, "calc-size(auto, -6px + (1.3 * size))", movingText["min-width"](s))
	assert.Equal(t, "calc-size(stretch, 0px + (-0.3 * size))", movingText["max-height"](s))
	assert.Equal(t, "12px", movingText["min-height"](s))
	assert.Equal(t, "calc-size(fit-content, 200px + size)", movingText["max-width"](s))
}

// The two are compared by every WPT interpolation test of a min or max size.
func TestAMovingMinSizeReadsAsTheSameOneAtRest(t *testing.T) {
	for _, px := range []float32{-30, 0, 97.5, 150} {
		for _, scale := range []float32{-0.5, -0.3, 0, 0.3, 0.6, 1.3} {
			written := fmt.Sprintf("calc-size(min-content, %gpx + size * %g)", px, scale)
			still, ok := calcSizeWritten(component(t, "width: "+written))
			require.True(t, ok, written)

			moving := computed.Blank()
			moving.MinSize.Width = computed.Length{
				Kind:  computed.MinContent,
				Sized: true,
				Scale: scale,
				Px:    px,
			}

			assert.Equal(t, still, movingText["min-width"](moving), written)
		}
	}
}
