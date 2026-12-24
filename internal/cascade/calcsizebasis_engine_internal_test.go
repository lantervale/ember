package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestACalcSizeOfALengthBasisInterpolatesOnlyWithLengths(t *testing.T) {
	auto := computed.Length{Kind: computed.Auto, Sized: true, Scale: 1}
	half := computed.Length{Kind: computed.Fixed, Sized: true, Percent: 50, IsPercent: true}
	fifty := computed.Length{Kind: computed.Fixed, Sized: true, Px: 50}

	_, ok := lerpSizes(auto, half, 0.5, true)
	assert.False(t, ok, "auto's size and a percentage's don't interpolate")

	got, ok := lerpSizes(half, fifty, 0.5, false)
	assert.True(t, ok, "two length bases interpolate")
	assert.InDelta(t, 25, got.Px, 0.001)
	assert.InDelta(t, 25, got.Percent, 0.001)

	_, ok = lerpSizes(computed.Px(100), half, 0.5, false)
	assert.True(t, ok, "a length interpolates with a length basis")
}
