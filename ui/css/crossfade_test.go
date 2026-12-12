package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func imageOf(t *testing.T, src string) style.Image {
	t.Helper()
	d := el(dom.Div, "d")
	d.SetStyle("background-image: " + src)
	Compute(page(d), nil)
	return styleOf(d).BackgroundLayer(0).Image
}

func TestACrossFadeOfColoursKeepsEachColourAndItsShare(t *testing.T) {
	img := imageOf(t, "cross-fade(50% red, green 50%)")

	assert.Len(t, img.Fades, 2)
	assert.True(t, img.Fades[0].Colored && img.Fades[1].Colored)
	assert.Equal(t, hex("#f00"), img.Fades[0].Color)
	assert.InDelta(t, 0.5, img.Fades[1].Share, 1e-6)
	assert.True(t, img.Fades[1].Shared)
	assert.Equal(t, "cross-fade(#ff0000 50%, #008000 50%)", img.Text)
}

func TestACrossFadeWritesTheSharesGivenAlone(t *testing.T) {
	img := imageOf(t, "cross-fade(30% url(a.png), white)")

	assert.Equal(t, "a.png", img.Fades[0].Source)
	assert.False(t, img.Fades[1].Shared)
	assert.Equal(t, "cross-fade(url(a.png) 30%, #ffffff)", img.Text)
}

func TestACrossFadeShareIsHeldToTheWholeWhenWritten(t *testing.T) {
	over := imageOf(t, "cross-fade(calc(101%) red, green)")
	under := imageOf(t, "cross-fade(calc(-200%) red, green)")

	assert.Equal(t, "cross-fade(#ff0000 100%, #008000)", over.Text)
	assert.Equal(t, "cross-fade(#ff0000 0%, #008000)", under.Text)
}

func TestACrossFadeTakesGradientsAndMoreThanTwoPictures(t *testing.T) {
	img := imageOf(t, "cross-fade(50% red, 50% linear-gradient(red, blue), 50% blue)")

	assert.Len(t, img.Fades, 3)
	assert.NotNil(t, img.Fades[1].Gradient)
	assert.Equal(t, "cross-fade(#ff0000 50%, linear-gradient(#ff0000, #0000ff) 50%, #0000ff 50%)", img.Text)
}

func TestACrossFadeWithoutAPictureIsNoImage(t *testing.T) {
	for _, src := range []string{"cross-fade(50%)", "cross-fade()", "cross-fade(red 50% 50%)"} {
		img := imageOf(t, src)

		assert.Empty(t, img.Fades, src)
		assert.Equal(t, "", img.Text, src)
	}
}

func TestACrossFadeColourComputesWithCurrentcolorAndItsMix(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetStyle("color: red; background-image: cross-fade(30% color-mix(in srgb, currentcolor, blue), white)")
	Compute(page(d), nil)

	img := styleOf(d).BackgroundLayer(0).Image

	assert.Equal(t, "cross-fade(color(srgb 0.5 0 0.5) 30%, #ffffff)", img.Text)
}

func TestACrossFadeShareOfMathOnTheElementResolvesThere(t *testing.T) {
	img := imageOf(t, "cross-fade(calc(50% + 1% * sign(1em - 10000px)) red, green)")

	assert.Equal(t, "cross-fade(#ff0000 49%, #008000)", img.Text)
	assert.InDelta(t, 0.49, img.Fades[0].Share, 1e-6)
}
