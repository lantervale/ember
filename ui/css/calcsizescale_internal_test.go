package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestACalcSizeInterpolatedPastItsEndsKeepsANegativeScale(t *testing.T) {
	double := style.Length{Kind: style.Auto, Sized: true, Scale: 2}

	got, ok := lerpSizes(style.Px(100), double, -0.25, false)

	assert.True(t, ok)
	assert.Equal(t, style.Length{Kind: style.Auto, Sized: true, Scale: -0.5, Px: 125}, got,
		"125px less half the size: 75px for a size of 100px, as Chrome")
}
