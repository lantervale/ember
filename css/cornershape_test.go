package css //nolint:testpackage // reads the package's corner shapes

import (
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
