package css //nolint:testpackage // reads the package's corner shapes

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCornerShapesAreSpecifiedAsWritten(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"corner-top-left-shape", "superellipse(.5)", "superellipse(0.5)"},
		{"corner-shape", "round round round round", "round"},
		{"corner-shape", "round scoop round scoop", "round scoop"},
		{"corner-top-shape", "bevel notch", "bevel notch"},
		{"corner-block-start-shape", "scoop scoop", "scoop"},
	}
	for _, c := range cases {
		got := Specified(c.name, componentsOf(c.value))

		assert.Equal(t, c.want, got, "%s: %s", c.name, c.value)
	}
}

func TestACornerShapeTakesAKeywordOrASuperellipse(t *testing.T) {
	valid := []string{"round", "squircle", "superellipse(2)", "superellipse(-infinity)", "superellipse(calc(1 + 1))"}
	for _, v := range valid {
		assert.NoError(t, validate("corner-top-left-shape", componentsOf(v)), v)
	}
	for _, v := range []string{"circle", "superellipse()", "superellipse(1px)", "superellipse(1, 2)", "1"} {
		assert.Error(t, validate("corner-top-left-shape", componentsOf(v)), v)
	}
}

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
