package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestAFilterImageIsItsPictureAndItsFilters(t *testing.T) {
	img := imageOf(t, "filter(repeating-linear-gradient(red, black 20px), invert(1) blur(2px))")

	require.NotNil(t, img.Gradient)
	assert.True(t, img.Gradient.Repeating)
	assert.True(t, img.Drawn())
	assert.Equal(t, []computed.Filter{
		{Kind: computed.Invert, Amount: 1},
		{Kind: computed.Blur, Amount: 2},
	}, img.Filters)
}

func TestAFilterImageComputesItsPictureAndItsFilters(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"filter(url(a.png), invert(50%))", `filter(url("a.png"), invert(0.5))`},
		{"filter('a.png', invert())", `filter(url("a.png"), invert(1))`},
		{"filter(linear-gradient(red, blue), blur(1em))", "filter(linear-gradient(#ff0000, #0000ff), blur(16px))"},
		{"filter(url(a), drop-shadow(5px 0 0 green))", `filter(url("a"), drop-shadow(#008000 5px 0px 0px))`},
		{"filter(cross-fade(red, blue), sepia(1))", "filter(cross-fade(#ff0000, #0000ff), sepia(1))"},
		{"filter(image(red), sepia(1))", "filter(image(#ff0000), sepia(1))"},
		{"filter(image-set(url(a) 2x), sepia(1))", `filter(image-set(url("a") 2dppx), sepia(1))`},
	} {
		assert.Equal(t, c.want, imageOf(t, c.src).Text, c.src)
	}
}

func TestAFilterImageIsWrittenSpecifiedWithItsAddressInAURL(t *testing.T) {
	written := componentsOf("FILTER('a.png', INVERT(1))")

	assert.Equal(t, `filter(url("a.png"), invert(1))`, specified(computed.PropBackgroundImage, written))
}

func TestAFilterImageTakesAPictureAndFilterFunctions(t *testing.T) {
	for _, src := range []string{
		"filter()",
		"filter(url(a))",
		"filter(url(a),)",
		"filter(url(a), none)",
		"filter(url(a), invert(1), sepia(1))",
		"filter(url(a) url(b), invert(1))",
		"filter(red, invert(1))",
		"filter(none, invert(1))",
		"filter(url(a), url(#f))",
		"filter(filter(url(a), invert(1)), invert(1))",
	} {
		assert.Error(t, backgroundImageTerm(componentsOf(src)[0]), src)
	}
}

func TestAFilterImageGoesInABackgroundAlone(t *testing.T) {
	const image = "filter(url(a), invert(1))"
	filtered := componentsOf(image)

	assert.NoError(t, checks["background-image"](filtered))
	for _, name := range []string{"mask-image", "border-image-source", "list-style-image", "content", "shape-outside"} {
		assert.Error(t, checks[name](filtered), name)
	}
	assert.Error(t, imageTerm(componentsOf("cross-fade(" + image + ", red)")[0]))
	assert.Error(t, imageTerm(componentsOf("image-set(" + image + " 1x)")[0]))
}

func TestTheBackgroundShorthandTakesAFilterImage(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "background: filter(url(a.png), drop-shadow(50px 0 0 green)) top left no-repeat, red")
	Compute(page(d), nil)
	st := styleOf(d)

	layer := st.BackgroundLayer(0)
	assert.Equal(t, "a.png", layer.Image.Source)
	assert.Len(t, layer.Image.Filters, 1)
	assert.Equal(t, computed.NoRepeat, layer.Repeat)
	assert.Equal(t, hex("#f00"), st.Background)
}

func TestARepeatingGradientInAnImageSetRepeats(t *testing.T) {
	for _, src := range []string{
		"image-set(repeating-linear-gradient(red, black 20px) 1x)",
		"image-set(repeating-radial-gradient(red, black 20px) 1x)",
		"image-set(repeating-conic-gradient(red, black 20deg) 1x)",
	} {
		img := imageOf(t, src)

		require.NotNil(t, img.Gradient, src)
		assert.True(t, img.Gradient.Repeating, src)
	}
}
