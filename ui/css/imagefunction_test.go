package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestAnImageOfAColourIsASolidPicture(t *testing.T) {
	img := imageOf(t, "image(green)")

	require.NotNil(t, img.Gradient, "drawn as a gradient of one colour")
	assert.Equal(t, "", img.Source)
	assert.Equal(t, hex("#008000"), img.Gradient.Stops[0].Color)
	assert.Equal(t, img.Gradient.Stops[0].Color, img.Gradient.Stops[len(img.Gradient.Stops)-1].Color)
	assert.Equal(t, "image(#008000)", img.Text)
}

func TestAnImageOfAPictureWithAFallbackColourKeepsBoth(t *testing.T) {
	img := imageOf(t, `image("a.png", red)`)

	assert.Equal(t, "a.png", img.Source)
	require.NotNil(t, img.Fallback)
	assert.Equal(t, hex("#f00"), img.Fallback.Stops[0].Color)
	assert.Equal(t, `image(url("a.png"), #ff0000)`, img.Text)
}

func TestAnImageFunctionIsWrittenSpecifiedAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"image(url(foo.png))", `image(url("foo.png"))`},
		{"image(red)", "image(red)"},
		{"image(rgb(0 128 255))", "image(rgb(0, 128, 255))"},
		{"image( ltr 'a.png' , red )", `image(ltr url("a.png"), red)`},
		{"image(rgb(from red r g b))", "image(rgb(from red r g b))"},
	} {
		assert.Equal(t, c.want, specified(computed.PropBackgroundImage, componentsOf(c.src)), c.src)
	}
}

func TestAnImageFunctionWithoutAPictureOrAColourIsRefused(t *testing.T) {
	for _, src := range []string{"image()", "image(none)", "image(red, blue)", "image(notacolor)", "image(ltr)"} {
		img := imageOf(t, src)

		assert.Nil(t, img.Gradient, src)
		assert.Equal(t, "", img.Source, src)
	}
	d := el(dom.Div, "d")
	d.SetAttr("style", "background-color: image(red)")
	cascade.Compute(page(d), nil)
	assert.NotEqual(t, hex("#f00"), styleOf(d).Background, "image() is no colour")
}

func TestAnImageOfAColourGoesWhereverAnImageGoes(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "list-style-image: image(red); border-image-source: image(blue); "+
		"background-image: cross-fade(image(green), red)")
	cascade.Compute(page(d), nil)

	s := styleOf(d)

	assert.True(t, computed.IsFadeAddress(s.ListImage), s.ListImage)
	assert.True(t, computed.IsFadeAddress(s.BorderImage.Source), s.BorderImage.Source)
	require.Len(t, s.BackgroundLayer(0).Image.Fades, 2)
	assert.True(t, s.BackgroundLayer(0).Image.Fades[0].Colored, "image(green) in a cross-fade is its colour")
}
