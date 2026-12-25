package css //nolint:testpackage // tests the unexported serialisation of a specified value

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// color-mix()'s interpolation method is written as Chrome writes it: Oklab,
// the default, left out, the shorter hue left out, xyz as xyz-d65.
func TestAMixsMethodIsSpecifiedAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"color-mix(in oklab, red, blue)", "color-mix(red, blue)"},
		{"color-mix(in OKLAB, red 25%, blue)", "color-mix(red 25%, blue 75%)"},
		{"color-mix(in hsl shorter hue, red, blue)", "color-mix(in hsl, red, blue)"},
		{"color-mix(in lch longer hue, red, blue)", "color-mix(in lch longer hue, red, blue)"},
		{"color-mix(in xyz, red, blue)", "color-mix(in xyz-d65, red, blue)"},
		{"color-mix(in srgb, red, blue)", "color-mix(in srgb, red, blue)"},
		{"color-mix(red, blue)", "color-mix(red, blue)"},
	} {
		assert.Equal(t, c.want, specified("color", componentsOf(c.src)), c.src)
	}
}
