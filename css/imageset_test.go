package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// imageOn is the background image src computes to on a screen of dppx device
// pixels a CSS pixel.
func imageOn(dppx float32, src string) computed.Image {
	d := el(dom.Div, "d")
	d.SetAttr("style", "background-image: "+src)
	transitions := NewTransitions()
	transitions.SetMedia(Media{
		Width:      800,
		Height:     600,
		Resolution: dppx,
	})
	transitions.Compute(page(d), nil)

	return styleOf(d).BackgroundLayer(0).Image
}

func TestAnImageSetIsWrittenSpecifiedAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"image-set(url(foo))", `image-set(url("foo") 1x)`},
		{"-webkit-image-set(url(foo) 2x)", `image-set(url("foo") 2x)`},
		{`image-set("a.png" 222dpi, url(b.png) 3.5x)`, `image-set(url("a.png") 222dpi, url("b.png") 3.5x)`},
		{"image-set(url(a) 1x, url(b), url(c) 2x)", `image-set(url("a") 1x, url("b") 1x, url("c") 2x)`},
		{"image-set(url(a) calc(2x * 3))", `image-set(url("a") calc(6dppx))`},
		{"image-set(url(a) calc(96dpi * 2))", `image-set(url("a") calc(2dppx))`},
		{"image-set(url(a) calc(-1 * 1x))", `image-set(url("a") calc(-1dppx))`},
		{"image-set(url(a) 0dpcm)", `image-set(url("a") 0dpcm)`},
		{"image-set(url(a) type('image/png') 1x)", `image-set(url("a") 1x type("image/png"))`},
		{`image-set(url(a) type("a\""))`, `image-set(url("a") 1x type("a\""))`},
		{"image-set(linear-gradient(black, white) 1x)", "image-set(linear-gradient(black, white) 1x)"},
	} {
		written := componentsOf(c.src)

		assert.NoError(t, imageTerm(written[0]), c.src)
		assert.Equal(t, c.want, specified(computed.PropBackgroundImage, written), c.src)
	}
}

func TestAnImageSetThatCountsTheSiblingsIsWrittenByItsStandardName(t *testing.T) {
	written := componentsOf("-webkit-image-set(url(a) calc(1dppx * sibling-index()))")

	want := `image-set(url("a") calc(1dppx * sibling-index()))`
	assert.Equal(t, want, specified(computed.PropBackgroundImage, written))
}

func TestContentWritesItsImageSetAsItComputes(t *testing.T) {
	s := sheet(t, `p { content: image-set(url("a.png") 192dpi, linear-gradient(black, white) 1x) }`)

	want := `image-set(url("a.png") 2dppx, linear-gradient(rgb(0, 0, 0), rgb(255, 255, 255)) 1dppx)`
	paragraph := el(dom.P, "")
	transitions := NewTransitions()
	transitions.Compute(page(paragraph), []*Sheet{s})
	got, _ := Inspected(transitions.Element(paragraph)).ComputedValue("content")
	assert.Equal(t, want, got)
}

func TestAnImageSetChromeRefusesIsRefused(t *testing.T) {
	for _, src := range []string{
		"image-set()",
		"image-set(none, url(a) 1x)",
		"image-set(url(a) 1x,)",
		"image-set(url(a) 1x 2x)",
		"image-set(url(a) 1x url(b))",
		"image-set(url(a) -1x)",
		"image-set(url(a) 1px)",
		"image-set(url(a) 1)",
		"image-set(url(a) calc(3 * 4))",
		"image-set(url(a) calc(2x - 1))",
		"image-set(url(a) type(image/png))",
		"image-set(url(a) type('image/png' 'image/png'))",
		"image-set(url(a) type('image/png') type('image/png'))",
		"image-set(type('image/png') url(a) 1x)",
		"image-set(image-set(url(a)) 2x)",
	} {
		assert.Error(t, imageTerm(componentsOf(src)[0]), src)
	}
}

func TestAnImageSetComputesItsResolutionsInDppx(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"image-set(url(a) 1x, 'b' 192dpi)", `image-set(url("a") 1dppx, url("b") 2dppx)`},
		{"image-set(url(a) 2400dpcm)", `image-set(url("a") 63.5dppx)`},
		{"image-set(url(a) calc(100dpi - 4dpi))", `image-set(url("a") 1dppx)`},
		{"image-set(url(a) calc(-1 * 1x))", `image-set(url("a") 0dppx)`},
		{"image-set(url(a) calc(1x * NaN))", `image-set(url("a") 0dppx)`},
		{"image-set(url(a) calc(1x * infinity))", `image-set(url("a") 1.79769e+308dppx)`},
		{"image-set(url(a) calc(1x * sign(1em - 10px)))", `image-set(url("a") 1dppx)`},
		{"image-set(url(a) type('image/none'))", `image-set(url("a") 1dppx type("image/none"))`},
		{"image-set(linear-gradient(black, white))", "image-set(linear-gradient(#000000, #ffffff) 1dppx)"},
	} {
		assert.Equal(t, c.want, imageOf(t, c.src).Text, c.src)
	}
}

func TestAnImageSetShowsThePictureForTheScreen(t *testing.T) {
	const set = "image-set(url(three) 3x, url(one) 1x, url(two) 2x, url(again) 2x)"
	for _, c := range []struct {
		dppx    float32
		src     string
		source  string
		density float32
	}{
		{0, set, "one", 1},
		{1, set, "one", 1},
		{1.5, set, "two", 2},
		{2, set, "two", 2},
		{3, set, "three", 3},
		{4, set, "three", 3},
		{2, "image-set(url(low) 1x, url(half) 0.5x)", "low", 1},
		{1, "image-set(url(half) 0.5x)", "half", 0.5},
		{1, "image-set(url(none) 0x)", "", 0},
		{1, "image-set(url(none) calc(-1 * 1x), url(one) 1x)", "one", 1},
	} {
		img := imageOn(c.dppx, c.src)

		assert.Equal(t, c.source, img.Source, "%s at %v", c.src, c.dppx)
		assert.InDelta(t, c.density, img.Density, 0, "%s at %v", c.src, c.dppx)
	}
}

func TestAnImageSetLeavesOutThePicturesOfATypeNotRead(t *testing.T) {
	reads := cascade.ReadsPictureType
	cascade.ReadsPictureType = func(media string) bool { return media == "image/png" }
	t.Cleanup(func() { cascade.ReadsPictureType = reads })

	img := imageOf(t, "image-set(url(a.avif) type('image/avif'), url(a.png) type('image/png'))")
	assert.Equal(t, "a.png", img.Source)

	none := imageOf(t, "image-set(url(a.avif) type('image/avif'))")
	assert.Empty(t, none.Source, "no picture, and no fall back to another declaration")
	assert.Equal(t, `image-set(url("a.avif") 1dppx type("image/avif"))`, none.Text)
}

func TestAnImageSetGoesWhereverAnImageGoes(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "list-style-image: image-set(url(l) 2x); border-image: image-set(url(b) 2x) 1; "+
		"mask-image: image-set(url(m) 2x); content: image-set(url(c) 2x)")
	Compute(page(d), nil)
	style := styleOf(d)

	assert.Equal(t, "l", style.ListImage)
	assert.InDelta(t, 2, style.ListDensity, 0)
	assert.Equal(t, "b", style.BorderImage.Source)
	assert.InDelta(t, 2, style.BorderImage.Density, 0)
	assert.Equal(t, "m", style.MaskImages[0].Source)
	assert.InDelta(t, 2, style.MaskImages[0].Density, 0)
	assert.Equal(t, "c", style.Content.Items[0].Text)
	assert.InDelta(t, 2, style.Content.Items[0].Density, 0)
}

func TestAnImageSetOfAGradientShowsIt(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "background-image: image-set(linear-gradient(red, blue)); "+
		"list-style-image: image-set(linear-gradient(red, blue))")
	Compute(page(d), nil)

	assert.NotNil(t, styleOf(d).BackgroundLayer(0).Image.Gradient)
	assert.NotNil(t, styleOf(d).ListGradient)
}

func TestTheAddressOfAnImageSetIsRefusedWhereAnAttributeTaintsIt(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("data-a", "a.png")
	d.SetAttr("style", "background-image: -webkit-image-set(attr(data-a) 1x)")
	Compute(page(d), nil)

	assert.Empty(t, styleOf(d).BackgroundLayer(0).Image.Source)
}
