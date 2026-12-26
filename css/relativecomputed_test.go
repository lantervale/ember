package css //nolint:testpackage // tests the unexported computed value of a relative colour

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A relative colour computes as Chrome computes it: rgb()'s with a none
// in color(srgb), hsl()'s and hwb()'s with a none (its alpha's too) in
// their own function, color()'s in color(), the origin's none alpha kept,
// rgb()'s channels not clamped to sRGB.
func TestARelativeColourComputesAsChromeDoes(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"rgb(from rebeccapurple r g none)", "color(srgb 0.4 0.2 none)"},
		{"rgb(from rgb(none none none / none) r g b)", "color(srgb none none none / none)"},
		{"hsl(from rebeccapurple h s l / none)", "hsl(270 50% 40% / none)"},
		{"hwb(from hwb(none none none / none) h w b)", "hwb(none none none / none)"},
		{"lab(from lab(none none none / none) l a b)", "lab(none none none / none)"},
		{"color(from color(srgb 0.7 0.5 0.3) srgb r g none)", "color(srgb 0.7 0.5 none)"},
		{"color(from color(srgb 0.7 0.5 0.3) srgb r g b)", "color(srgb 0.7 0.5 0.3)"},
		{"color(from rgb(from color(xyz-d65 0.99 0.88 0.77) r g b) xyz-d65 x y z)", "color(xyz-d65 0.99 0.88 0.77)"},
		{"lch(from red calc((49.44 - l) * infinity) 0 0)", "lch(0 0 0)"},
		{"lch(from blue calc((49.44 - l) * infinity) 0 0)", "lch(100 0 0)"},
		{"rgb(from blue random(fixed 0.5, 51, 10) random(fixed 0.5, g + 51, g) 255)", "color(srgb 0.2 0.2 1)"},
	} {
		got, ok := relativeColour(componentsOf(c.src)[0])
		require.True(t, ok, c.src)
		assert.Equal(t, c.want, got.Text, c.src)
	}
}

// A relative colour or a mix made from currentcolor computes from the
// element's colour.
func TestARelativeColourFromCurrentColourComputes(t *testing.T) {
	current := Component{Token: Token{Kind: Hash, Text: "663399"}}
	for _, c := range []struct{ src, want string }{
		{"rgb(from currentColor r g b)", "color(srgb 0.4 0.2 0.6)"},
		{"rgb(from rgb(from currentColor r g b) r g b)", "color(srgb 0.4 0.2 0.6)"},
		{"lab(from currentColor l a b)", "lab(32.3927 38.423 -47.6911)"},
	} {
		got := computedColours(withCurrentColour(items(componentsOf(c.src)), current))
		assert.Equal(t, c.want, got[0].Text, c.src)
	}
}

// A colour with channels none carries them into another space as Chrome
// does: all three none stay none; hwb()'s whiteness and blackness both
// none are hsl()'s saturation and lightness; lab()'s a and b both none
// are lch()'s chroma and hue; lab() and lch() convert into each other
// directly; a chroma none leaves the hue none. hwb()'s hue out of
// sRGB's gamut is not turned around as hsl()'s is, and a channel is
// never written with an exponent. A colour mixed takes a channel none from the other.
func TestNoneChannelsCarryAcrossSpacesAsChromeCarriesThem(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"hsl(from hwb(180 none none) h s l)", "hsl(180 none none)"},
		{"hsl(from hwb(none none none) h s l)", "hsl(none none none)"},
		{"hsl(from lab(50 none none) h s l)", "hsl(none none 46.6327%)"},
		{"hsl(from rgb(none none none) h s l)", "hsl(none none none)"},
		{"hwb(from hsl(180 none none) h w b)", "hwb(none none none)"},
		{"lch(from hwb(180 none none) l c h)", "lch(none none 196.455)"},
		{"lch(from lab(50 none none) l c h)", "lch(50 none none)"},
		{"oklch(from oklab(0.5 0.1 none) l c h)", "oklch(0.5 0.1 0)"},
		{"lab(from color(display-p3 none none none) l a b)", "lab(none none none)"},
		{"rgb(from hwb(none none none) r g b)", "color(srgb none none none)"},
		{"hsl(from lch(none none 180) h s l)", "hsl(none none none)"},
		{"lch(from oklch(0.2 none 180) l c h)", "lch(7.22637 none none)"},
		{"hwb(from lch(none 20 180) h w b)", "color(srgb -0.130998 0.0595289 -0.00460494)"},
		{"hwb(from oklch(none 0.2 180) h w b)", "color(srgb -0.0266189 0.00845442 0.0000679473)"},
	} {
		got, ok := relativeColour(componentsOf(c.src)[0])
		require.True(t, ok, c.src)
		assert.Equal(t, c.want, got.Text, c.src)
	}
	for _, c := range []struct{ src, want string }{
		{"color-mix(in lch, lab(50 none none), lch(11 33 44))", "lch(30.5 33 44)"},
		{"color-mix(in oklch, rgb(none none none), oklch(0.11 0.33 44))", "oklch(0.11 0.33 44)"},
		{"color-mix(in srgb, hwb(none none none), color(srgb 0.11 0.33 0.44))", "color(srgb 0.11 0.33 0.44)"},
		{"color-mix(in hsl, hwb(180 none none), hsl(11 33 44))", "color(srgb 0.41338 0.5852 0.2948)"},
	} {
		got, ok := mixedColour(componentsOf(c.src)[0])
		require.True(t, ok, c.src)
		assert.Equal(t, c.want, got.Text, c.src)
	}
}
