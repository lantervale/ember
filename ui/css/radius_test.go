package css //nolint:testpackage // reads the package's specified forms and expansion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEllipticalRadiiAreSpecifiedAsChromeWritesThem(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"border-radius", "1px", "1px"},
		{"border-radius", "1px / 2px", "1px / 2px"},
		{"border-radius", "5em / 1px 2% 3px 4%", "5em / 1px 2% 3px 4%"},
		{"border-radius", "1px 1px 1px 2% / 1px 2% 1px 2%", "1px 1px 1px 2% / 1px 2%"},
		{"border-radius", "1px 1px 1px 1px / 1px 1px 2% 1px", "1px / 1px 1px 2%"},
		{"border-radius", "1px 2% 2% 2% / 1px 2% 3px 2%", "1px 2% 2% / 1px 2% 3px"},
		{"border-radius", "0 / 0", "0px"},
		{"border-bottom-right-radius", "30px 40%", "30px 40%"},
		{"border-top-left-radius", "10px 10px", "10px"},
		{"border-start-end-radius", "0 5px", "0px 5px"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, Specified(c.name, componentsOf(c.value)), "%s: %s", c.name, c.value)
	}
}

func TestARadiusTakesAWidthAndAHeightAtMost(t *testing.T) {
	assert.NoError(t, validate("border-top-left-radius", componentsOf("1px 2%")))
	assert.Error(t, validate("border-top-left-radius", componentsOf("1px 2px 3px")))
	assert.Error(t, validate("border-top-left-radius", componentsOf("-1px")))
	for _, value := range []string{"1px / 2px / 3px", "/ 1px", "1px /", "1px 2px 3px 4px 5px"} {
		_, err := expand("border-radius", items(componentsOf(value)))
		assert.Error(t, err, value)
	}
}

func TestRadiiTextWritesTheHeightsAfterASlash(t *testing.T) {
	assert.Equal(t, "10px", radiiText([]string{"10px", "10px", "10px", "10px"}))
	assert.Equal(t, "200px / 1px 2% 3px 4%", radiiText([]string{"200px 1px", "200px 2%", "200px 3px", "200px 4%"}))
	assert.Equal(t, "calc(10% + 2px) / 1px",
		radiiText([]string{"calc(10% + 2px) 1px", "calc(10% + 2px) 1px", "calc(10% + 2px) 1px", "calc(10% + 2px) 1px"}))
}
