package css //nolint:testpackage // reads the package's specified forms and expansion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCornerShorthandsAreSpecifiedAsChromeWritesThem(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"corner", "10px", "10px"},
		{"corner", "bevel", "bevel"},
		{"corner", "round", "0px"},
		{"corner", "0% bevel", "bevel 0%"},
		{"corner", "round 5px / 3px", "5px / 3px"},
		{"corner", "10px 20px / 5px bevel", "bevel 10px 20px / 5px"},
		{"corner", "bevel 0 5px 5px 0 / 0 50% 50% 0", "bevel 0px 5px 5px 0px / 0px 50% 50% 0px"},
		{"corner", "bevel square bevel square 10px / 100%", "bevel square 10px / 100%"},
		{"corner-top", "10px 20px / 5px bevel scoop", "bevel scoop 10px 20px / 5px"},
		{"corner-top", "4px 2% squircle", "squircle 4px 2%"},
		{"corner-top-left", "10px / 5px notch", "notch 10px 5px"},
		{"corner-top-left", "10px / 10px notch", "notch 10px"},
		{"corner-top-left", "4px 2% round", "4px 2%"},
		{"corner-block-start", "bevel", "bevel"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, Specified(c.name, componentsOf(c.value)), "%s: %s", c.name, c.value)
	}
}

func TestACornerTakesItsShapesAndRadiiInOneRunEach(t *testing.T) {
	for _, value := range []string{"bevel 10px bevel", "10px bevel 20px", "bevel bevel 10px", "1px 2px 3px"} {
		_, err := expand("corner-top-left", items(componentsOf(value)))
		assert.Error(t, err, value)
	}

	long, err := expand("corner-top", items(componentsOf("10px 20px / 5px bevel scoop")))

	assert.NoError(t, err)
	assert.Equal(t, "10px 5px", join(long["border-top-left-radius"]))
	assert.Equal(t, "scoop", join(long["corner-top-right-shape"]))
}
