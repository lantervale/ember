package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestACalcSizeInterpolatedPastItsEndsKeepsANegativeScale(t *testing.T) {
	double := computed.Length{Kind: computed.Auto, Sized: true, Scale: 2}

	got, ok := lerpSizes(computed.Px(100), double, -0.25, false)

	assert.True(t, ok)
	assert.Equal(t, computed.Length{Kind: computed.Auto, Sized: true, Scale: -0.5, Px: 125}, got,
		"125px less half the size: 75px for a size of 100px, as Chrome")
}
