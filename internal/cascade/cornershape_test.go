package cascade //nolint:testpackage // reads the package's corner shapes

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCornerShapesMoveByTheirHalfCorners(t *testing.T) {
	cases := []struct{ from, to, at, want float64 }{
		{1, 0, 0.6, 0.36},
		{1, 0, -0.3, 1.40},
		{1, 0, 1.5, -0.46},
		{1, -1, 0.5, 0},
		{0, 2, 0.6, 0.98},
	}
	for _, c := range cases {
		got, ok := cornerShapes.lerp(float32(c.from), float32(c.to), float32(c.at))

		assert.True(t, ok)
		assert.InDelta(t, c.want, got, 0.01, "%v to %v at %v", c.from, c.to, c.at)
	}

	beyond, _ := cornerShapes.lerp(0, float32(math.Inf(1)), 1.5)
	assert.True(t, math.IsInf(float64(beyond), 1), "past a square: still square")
}
