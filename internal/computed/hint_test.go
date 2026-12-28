package computed_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestAHintMovesTheMidpointOfABlend(t *testing.T) {
	t.Parallel()

	assert.InDelta(t, 0.5, computed.HintWeight(0.5, 0.5), 1e-6, "a hint in the middle leaves the blend even")
	assert.InDelta(t, 0.3, computed.HintWeight(0.3, 0.5), 1e-6)
	assert.InDelta(t, 0.5, computed.HintWeight(0.25, 0.25), 1e-6, "the colour is halfway at the hint")
	assert.InDelta(t, 0.5, computed.HintWeight(0.8, 0.8), 1e-6)
	assert.Less(t, computed.HintWeight(0.5, 0.25), float32(0.9), "past an early hint the blend eases out")
	assert.Greater(t, computed.HintWeight(0.5, 0.25), float32(0.5))
	assert.Equal(t, float32(0), computed.HintWeight(0, 0.3), "the first colour at the start")
	assert.Equal(t, float32(1), computed.HintWeight(1, 0.3), "the second at the end")
	assert.Equal(t, float32(1), computed.HintWeight(0.01, 0), "a hint at the first stop is the second's colour at once")
	assert.Equal(t, float32(0), computed.HintWeight(0.99, 1), "a hint at the second stop keeps the first's to the end")
}

// Chrome draws the curve as a line between nine of its points: on them the
// weight is the curve's, between them it is straight, and it never goes back.
func TestAHintIsDrawnAsChromesNineStops(t *testing.T) {
	t.Parallel()
	curve := func(k, hint float64) float32 {
		return float32(math.Pow(k, math.Log(0.5)/math.Log(hint)))
	}

	hint := float32(0.2)
	onCurve := []float32{0.2 / 3, 0.4 / 3, 0.2, 0.2 + 0.8/13, 0.2 + 0.8*6/13}
	for _, k := range onCurve {
		assert.InDelta(t, curve(float64(k), 0.2), computed.HintWeight(k, hint), 1e-5, "on a stop, the curve")
	}
	between := float32((0.2 + 0.4) / 2 / 3)
	straight := (curve(0.2/3, 0.2) + curve(0.4/3, 0.2)) / 2
	assert.InDelta(t, straight, computed.HintWeight(between, hint), 1e-5, "between two, the line")
	assert.Greater(t, math.Abs(float64(curve(float64(between), 0.2)-computed.HintWeight(between, hint))), 1e-4,
		"not the curve itself")

	last := float32(0)
	for step := 1; step < 1000; step++ {
		w := computed.HintWeight(float32(step)/1000, 0.8)
		assert.GreaterOrEqual(t, w, last)
		last = w
	}
}
