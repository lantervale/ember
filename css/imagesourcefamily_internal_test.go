package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

// composed is the address of a picture made of fades.
func composed(fades ...computed.Fade) string { return computed.FadeAddress(fades) }

// marker is what a list marker's image computes to: an address or a gradient.
type marker struct {
	address  string
	gradient *computed.Gradient
}

func TestABorderImagesSourceKeepsItsGradientAndText(t *testing.T) {
	t.Parallel()
	gradient := fromRedToBlue(computed.LinearGradient)
	gradient.Angle = 180

	for value, want := range map[string]computed.Image{
		"none":                       {Text: "none"},
		"url(a.png)":                 {Source: "a.png", Text: `url("a.png")`},
		"linear-gradient(red, blue)": {Gradient: gradient, Text: "linear-gradient(#ff0000, #0000ff)"},
		"image(url(a.png), red)": {
			Source: "a.png",
			Text:   `image(url("a.png"), #ff0000)`,
		},
		"image(light-dark(red, blue))": {
			Source: composed(computed.Fade{Color: hex("blue"), Colored: true}),
			Text:   "image(#0000ff)",
		},
	} {
		style := resolvedOn(t, cascade.Element{}, "color-scheme: dark; border-image-source: "+value)

		for _, c := range []*computed.Computed{style, inheriting(t, style, computed.PropBorderImageSource)} {
			got := c.BorderImage
			assert.Equal(t, want.Source, got.Source, value)
			assert.Equal(t, want.Gradient, got.Gradient, value)
			assert.Equal(t, want.Text, got.Text, value)
			assert.Equal(t, computed.WholeSlice(), got.Slice, "the slice is another longhand's")
		}
	}
}

func TestAMaskBoxImagesSourceIsItsAddress(t *testing.T) {
	t.Parallel()

	for value, want := range map[string]string{
		"none":             "",
		"url(a.png)":       "a.png",
		`url("dir/b.png")`: "dir/b.png",
	} {
		style := resolvedOn(t, cascade.Element{}, computed.PropMaskBoxSource+": "+value)

		assert.Equal(t, want, style.OwnRare().MaskBoxImage.Image.Source, value)
		assert.Equal(t, want, inheriting(t, style, computed.PropMaskBoxSource).OwnRare().MaskBoxImage.Image.Source, value)
	}
}

func TestAMaskBordersSourceIsAnAddressAndItsText(t *testing.T) {
	t.Parallel()
	red := computed.Fade{Color: hex("red"), Colored: true}

	for value, want := range map[string]computed.Image{
		"none":                   {Text: "none"},
		"url(a.png)":             {Source: "a.png", Text: `url("a.png")`},
		"image(red)":             {Source: composed(red), Text: "image(#ff0000)"},
		"image(url(a.png), red)": {Source: "a.png", Text: `image(url("a.png"), #ff0000)`},
		// the light side drawn and the dark one written, a gap too
		"image(light-dark(red, blue))": {Source: composed(red), Text: "image(#0000ff)"},
		// a gradient's first word for an address: a gap (docs/05-ui/10-missing.md)
		"linear-gradient(red, blue)": {Source: "red", Text: "linear-gradient(#ff0000, #0000ff)"},
	} {
		style := resolvedOn(t, cascade.Element{}, "color-scheme: dark; mask-border-source: "+value)

		for _, c := range []*computed.Computed{style, inheriting(t, style, computed.PropMaskBorderSource)} {
			got := c.OwnRare().MaskBorder.Image
			assert.Equal(t, want.Source, got.Source, value)
			assert.Equal(t, want.Text, got.Text, value)
		}
	}
}

func TestAListMarkersImageIsAGradientOrAnAddress(t *testing.T) {
	t.Parallel()
	gradient := fromRedToBlue(computed.LinearGradient)
	gradient.Angle = 180
	half := computed.Fade{Color: hex("red"), Colored: true, Share: 0.5, Shared: true}
	rest := computed.Fade{Color: hex("blue"), Colored: true}

	for value, want := range map[string]marker{
		"none":                       {},
		"url(a.png)":                 {address: "a.png"},
		"linear-gradient(red, blue)": {gradient: gradient},
		"cross-fade(red 50%, blue)":  {address: composed(half, rest)},
		"image(blue)":                {address: composed(rest)},
	} {
		style := resolvedOn(t, cascade.Element{}, "list-style-image: "+value)

		for _, c := range []*computed.Computed{style, inheriting(t, style, "list-style-image")} {
			assert.Equal(t, want.address, c.ListImage, value)
			assert.Equal(t, want.gradient, c.ListGradient, value)
		}
	}
}

func TestAnImagesSlicesAreReadSideBySideWithTheirFill(t *testing.T) {
	t.Parallel()

	pct := func(v float32) computed.ImageSlice { return computed.ImageSlice{V: v, Pct: true} }
	num := func(v float32) computed.ImageSlice { return computed.ImageSlice{V: v} }
	cases := []struct {
		value string
		sides computed.Sides[computed.ImageSlice]
		fill  bool
	}{
		{"30%", computed.Sides[computed.ImageSlice]{Top: pct(30), Right: pct(30), Bottom: pct(30), Left: pct(30)}, false},
		{"10 20%", computed.Sides[computed.ImageSlice]{Top: num(10), Right: pct(20), Bottom: num(10), Left: pct(20)}, false},
		{"1 2 3 fill", computed.Sides[computed.ImageSlice]{Top: num(1), Right: num(2), Bottom: num(3), Left: num(2)}, true},
		{"fill 1 2 3 4", computed.Sides[computed.ImageSlice]{Top: num(1), Right: num(2), Bottom: num(3), Left: num(4)}, true},
	}
	slices := map[string]func(*computed.Computed) *computed.Image{
		computed.PropBorderImageSlice: func(c *computed.Computed) *computed.Image { return &c.OwnRare().BorderImage },
		computed.PropMaskBorderSlice:  func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBorder.Image },
		computed.PropMaskBoxSlice:     func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBoxImage.Image },
	}
	for name, get := range slices {
		for _, c := range cases {
			style := resolvedOn(t, cascade.Element{}, name+": "+c.value)

			for _, on := range []*computed.Computed{style, inheriting(t, style, name)} {
				assert.Equal(t, c.sides, get(on).Slice, "%s: %s", name, c.value)
				assert.Equal(t, c.fill, get(on).Fill, "%s: %s", name, c.value)
			}
		}
	}
}
