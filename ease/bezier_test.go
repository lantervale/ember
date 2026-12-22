package ease_test

import (
	"testing"

	"github.com/lantervale/ember/ease"
	"github.com/stretchr/testify/assert"
)

func TestACubicBezierGivesTheCurvesHeightAtItsProgress(t *testing.T) {
	cssEase := ease.CubicBezier(0.25, 0.1, 0.25, 1)
	cssEaseInOut := ease.CubicBezier(0.42, 0, 0.58, 1)

	assert.InDelta(t, 0.8024, cssEase(0.5), 1e-4)
	assert.InDelta(t, 0.1292, cssEaseInOut(0.25), 1e-4)
	assert.InDelta(t, 0.5, cssEaseInOut(0.5), 1e-6, "a symmetric curve is halfway at half time")
	assert.InDelta(t, 0.8708, cssEaseInOut(0.75), 1e-4)
}

func TestACubicBezierWithItsControlPointsOnTheLineIsLinear(t *testing.T) {
	line := ease.CubicBezier(0.3, 0.3, 0.6, 0.6)

	for _, progress := range []float32{0, 0.1, 0.5, 0.9, 1} {
		assert.InDelta(t, progress, line(progress), 1e-5)
	}
}

func TestACubicBezierFindsItsPointWhereTheCurveStandsUpright(t *testing.T) {
	upright := ease.CubicBezier(1, 0, 0, 1)

	assert.InDelta(t, 0.5, upright(0.5), 1e-5)
	assert.Less(t, upright(0.45), float32(0.2), "slow until halfway")
	assert.Greater(t, upright(0.55), float32(0.8), "and past it at once")
}

func TestACubicBezierOvershootsWithAControlPointPastTheEnd(t *testing.T) {
	overshoot := ease.CubicBezier(0.34, 1.56, 0.64, 1)

	assert.Greater(t, overshoot(0.7), float32(1))
	assert.Equal(t, float32(1), overshoot(1))
}
