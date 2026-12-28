package css

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// imageTexts are image values and the text getComputedStyle writes for
// them under a light and a dark scheme, as Chrome 159 writes them (its
// rgb() colours in the hexadecimal the inspector writes, its absolute
// addresses relative), but for what ember has of its own: a url() as
// written, cross-fade() and image() where Chrome has none, the -webkit-
// forms read into the standard ones, image-set() as none, and colour
// channels to its own six digits.
//
//nolint:gochecknoglobals // a test corpus
var imageTexts = []struct{ value, light, dark string }{
	{"none", "none", "none"},
	{"url(a.png)", `url("a.png")`, `url("a.png")`},
	{`url("a.png")`, `url("a.png")`, `url("a.png")`},
	{"url('b c.png')", `url("b c.png")`, `url("b c.png")`},
	{`src("a.png")`, "none", "none"},
	{"linear-gradient(red, blue)", "linear-gradient(#ff0000, #0000ff)", "linear-gradient(#ff0000, #0000ff)"},
	{
		"linear-gradient(to right, red, blue)",
		"linear-gradient(to right, #ff0000, #0000ff)",
		"linear-gradient(to right, #ff0000, #0000ff)",
	},
	{
		"linear-gradient(to top left, red 10%, blue)",
		"linear-gradient(to left top, #ff0000 10%, #0000ff)",
		"linear-gradient(to left top, #ff0000 10%, #0000ff)",
	},
	{
		"linear-gradient(30deg, red, blue)",
		"linear-gradient(30deg, #ff0000, #0000ff)",
		"linear-gradient(30deg, #ff0000, #0000ff)",
	},
	{
		"linear-gradient(0.25turn, red 1em, blue 50%)",
		"linear-gradient(90deg, #ff0000 16px, #0000ff 50%)",
		"linear-gradient(90deg, #ff0000 16px, #0000ff 50%)",
	},
	{
		"linear-gradient(0, red, blue)",
		"linear-gradient(0deg, #ff0000, #0000ff)",
		"linear-gradient(0deg, #ff0000, #0000ff)",
	},
	{
		"linear-gradient(in lab, red, blue 2em)",
		"linear-gradient(in lab, #ff0000, #0000ff 32px)",
		"linear-gradient(in lab, #ff0000, #0000ff 32px)",
	},
	{
		"linear-gradient(in hsl longer hue, red, blue)",
		"linear-gradient(in hsl longer hue, #ff0000, #0000ff)",
		"linear-gradient(in hsl longer hue, #ff0000, #0000ff)",
	},
	{
		"linear-gradient(red, 30%, blue)",
		"linear-gradient(#ff0000, 30%, #0000ff)",
		"linear-gradient(#ff0000, 30%, #0000ff)",
	},
	{
		"linear-gradient(red 0% 50%, blue)",
		"linear-gradient(#ff0000 0%, #ff0000 50%, #0000ff)",
		"linear-gradient(#ff0000 0%, #ff0000 50%, #0000ff)",
	},
	{
		"linear-gradient(currentcolor, transparent)",
		"linear-gradient(#123456, #00000000)",
		"linear-gradient(#123456, #00000000)",
	},
	{
		"linear-gradient(light-dark(red, blue), Canvas)",
		"linear-gradient(#ff0000, #ffffff)",
		"linear-gradient(#0000ff, #121212)",
	},
	{
		"linear-gradient(rgb(1 2 3 / 50%), oklch(0.5 0.1 30), color-mix(in srgb, red, blue))",
		"linear-gradient(#01020380, oklch(0.5 0.1 30), color(srgb 0.5 0 0.5))",
		"linear-gradient(#01020380, oklch(0.5 0.1 30), color(srgb 0.5 0 0.5))",
	},
	{
		"linear-gradient(calc(10deg + 0.25turn), red, blue)",
		"linear-gradient(100deg, #ff0000, #0000ff)",
		"linear-gradient(100deg, #ff0000, #0000ff)",
	},
	{
		"repeating-linear-gradient(45deg, red 0px 10px, blue 10px 20px)",
		"repeating-linear-gradient(45deg, #ff0000 0px, #ff0000 10px, #0000ff 10px, #0000ff 20px)",
		"repeating-linear-gradient(45deg, #ff0000 0px, #ff0000 10px, #0000ff 10px, #0000ff 20px)",
	},
	{"radial-gradient(red, blue)", "radial-gradient(#ff0000, #0000ff)", "radial-gradient(#ff0000, #0000ff)"},
	{
		"radial-gradient(circle, red, blue)",
		"radial-gradient(circle, #ff0000, #0000ff)",
		"radial-gradient(circle, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(circle at 10px 20%, red, blue)",
		"radial-gradient(circle at 10px 20%, #ff0000, #0000ff)",
		"radial-gradient(circle at 10px 20%, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(ellipse 10px 20px at center, red, blue)",
		"radial-gradient(10px 20px, #ff0000, #0000ff)",
		"radial-gradient(10px 20px, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(10px 20px at left top, red, blue)",
		"radial-gradient(10px 20px at 0% 0%, #ff0000, #0000ff)",
		"radial-gradient(10px 20px at 0% 0%, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(closest-side circle at 1em 50%, red, blue)",
		"radial-gradient(circle closest-side at 16px 50%, #ff0000, #0000ff)",
		"radial-gradient(circle closest-side at 16px 50%, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(farthest-corner at 30% 40%, red, blue)",
		"radial-gradient(at 30% 40%, #ff0000, #0000ff)",
		"radial-gradient(at 30% 40%, #ff0000, #0000ff)",
	},
	{
		"repeating-radial-gradient(circle closest-corner, red, blue 10%)",
		"repeating-radial-gradient(circle closest-corner, #ff0000, #0000ff 10%)",
		"repeating-radial-gradient(circle closest-corner, #ff0000, #0000ff 10%)",
	},
	{"conic-gradient(red, blue)", "conic-gradient(#ff0000, #0000ff)", "conic-gradient(#ff0000, #0000ff)"},
	{
		"conic-gradient(from 0.25turn at 50%, red 0.5turn, blue)",
		"conic-gradient(from 90deg, #ff0000 180deg, #0000ff)",
		"conic-gradient(from 90deg, #ff0000 180deg, #0000ff)",
	},
	{
		"conic-gradient(from 90deg at 10px 20px, red 0deg, blue 180deg, red 360deg)",
		"conic-gradient(from 90deg at 10px 20px, #ff0000 0deg, #0000ff 180deg, #ff0000 360deg)",
		"conic-gradient(from 90deg at 10px 20px, #ff0000 0deg, #0000ff 180deg, #ff0000 360deg)",
	},
	{
		"conic-gradient(in oklch, red, blue)",
		"conic-gradient(in oklch, #ff0000, #0000ff)",
		"conic-gradient(in oklch, #ff0000, #0000ff)",
	},
	{
		"repeating-conic-gradient(from 45deg, red 0deg 36deg, blue 36deg 72deg)",
		"repeating-conic-gradient(from 45deg, #ff0000 0deg, #ff0000 36deg, #0000ff 36deg, #0000ff 72deg)",
		"repeating-conic-gradient(from 45deg, #ff0000 0deg, #ff0000 36deg, #0000ff 36deg, #0000ff 72deg)",
	},
	{"-webkit-linear-gradient(top, red, blue)", "linear-gradient(#ff0000, #0000ff)", "linear-gradient(#ff0000, #0000ff)"},
	{
		"-webkit-linear-gradient(left, red, blue)",
		"linear-gradient(to right, #ff0000, #0000ff)",
		"linear-gradient(to right, #ff0000, #0000ff)",
	},
	{"-webkit-radial-gradient(red, blue)", "radial-gradient(#ff0000, #0000ff)", "radial-gradient(#ff0000, #0000ff)"},
	{"-webkit-gradient(linear, left top, left bottom, from(red), to(blue))", "none", "none"},
	{
		"cross-fade(url(a.png), url(b.png))",
		`cross-fade(url("a.png"), url("b.png"))`,
		`cross-fade(url("a.png"), url("b.png"))`,
	},
	{
		"cross-fade(url(a.png) 30%, url(b.png))",
		`cross-fade(url("a.png") 30%, url("b.png"))`,
		`cross-fade(url("a.png") 30%, url("b.png"))`,
	},
	{"cross-fade(red, blue)", "cross-fade(#ff0000, #0000ff)", "cross-fade(#ff0000, #0000ff)"},
	{
		"cross-fade(url(a.png), linear-gradient(red, blue) 25%, blue)",
		`cross-fade(url("a.png"), linear-gradient(#ff0000, #0000ff) 25%, #0000ff)`,
		`cross-fade(url("a.png"), linear-gradient(#ff0000, #0000ff) 25%, #0000ff)`,
	},
	{"image(url(a.png))", `image(url("a.png"))`, `image(url("a.png"))`},
	{`image("a.png", red)`, `image(url("a.png"), #ff0000)`, `image(url("a.png"), #ff0000)`},
	{`image(ltr "a.png")`, `image(ltr url("a.png"))`, `image(ltr url("a.png"))`},
	{"image(red)", "image(#ff0000)", "image(#ff0000)"},
	{
		"image-set(url(a.png) 1x, url(b.png) 2x)",
		`image-set(url("a.png") 1dppx, url("b.png") 2dppx)`,
		`image-set(url("a.png") 1dppx, url("b.png") 2dppx)`,
	},
	{
		`image-set("a.png" 1x, "b.png" 2x type("image/png"))`,
		`image-set(url("a.png") 1dppx, url("b.png") 2dppx type("image/png"))`,
		`image-set(url("a.png") 1dppx, url("b.png") 2dppx type("image/png"))`,
	},
	{
		"linear-gradient(red var(--p), blue)",
		"linear-gradient(#ff0000 20%, #0000ff)",
		"linear-gradient(#ff0000 20%, #0000ff)",
	},
	{
		"linear-gradient(red, blue), url(a.png)",
		`linear-gradient(#ff0000, #0000ff), url("a.png")`,
		`linear-gradient(#ff0000, #0000ff), url("a.png")`,
	},
	{"nope", "none", "none"},
	{
		"linear-gradient(rgb(from red r g b), blue)",
		"linear-gradient(color(srgb 1 0 0), #0000ff)",
		"linear-gradient(color(srgb 1 0 0), #0000ff)",
	},
	{
		"linear-gradient(rgb(from red r g calc(b + 20)), blue)",
		"linear-gradient(color(srgb 1 0 0.0784314), #0000ff)",
		"linear-gradient(color(srgb 1 0 0.0784314), #0000ff)",
	},
	{
		"linear-gradient(oklch(from red l c h), blue)",
		"linear-gradient(oklch(0.627955 0.257683 29.2339), #0000ff)",
		"linear-gradient(oklch(0.627955 0.257683 29.2339), #0000ff)",
	},
	{
		"linear-gradient(contrast-color(red), blue)",
		"linear-gradient(#000000, #0000ff)",
		"linear-gradient(#000000, #0000ff)",
	},
	{
		"linear-gradient(color(srgb 1 0 0), color(display-p3 0 1 0))",
		"linear-gradient(color(srgb 1 0 0), color(display-p3 0 1 0))",
		"linear-gradient(color(srgb 1 0 0), color(display-p3 0 1 0))",
	},
	{
		"linear-gradient(color-mix(in oklch, red, blue), color-mix(in hsl, red, blue))",
		"linear-gradient(oklch(0.539985 0.285449 326.643), color(srgb 1 0 1))",
		"linear-gradient(oklch(0.539985 0.285449 326.643), color(srgb 1 0 1))",
	},
	{
		"linear-gradient(color-mix(in srgb, currentcolor, blue), blue)",
		"linear-gradient(color(srgb 0.0352941 0.101961 0.668627), #0000ff)",
		"linear-gradient(color(srgb 0.0352941 0.101961 0.668627), #0000ff)",
	},
	{
		"linear-gradient(rgb(none 0 0), blue)",
		"linear-gradient(color(srgb none 0 0), #0000ff)",
		"linear-gradient(color(srgb none 0 0), #0000ff)",
	},
	{
		"linear-gradient(hsl(120 100% 50% / 0.5), hwb(120 0% 0%))",
		"linear-gradient(#00ff0080, #00ff00)",
		"linear-gradient(#00ff0080, #00ff00)",
	},
	{
		"linear-gradient(red calc(10% + 5px), blue calc(1em + 10%))",
		"linear-gradient(#ff0000 calc(10% + 5px), #0000ff calc(10% + 16px))",
		"linear-gradient(#ff0000 calc(10% + 5px), #0000ff calc(10% + 16px))",
	},
	{
		"linear-gradient(red 10px, 20px, blue 30px)",
		"linear-gradient(#ff0000 10px, 20px, #0000ff 30px)",
		"linear-gradient(#ff0000 10px, 20px, #0000ff 30px)",
	},
	{
		"linear-gradient(red, 30%, blue, 70%, green)",
		"linear-gradient(#ff0000, 30%, #0000ff, 70%, #008000)",
		"linear-gradient(#ff0000, 30%, #0000ff, 70%, #008000)",
	},
	{
		"linear-gradient(to top, red, blue)",
		"linear-gradient(to top, #ff0000, #0000ff)",
		"linear-gradient(to top, #ff0000, #0000ff)",
	},
	{"linear-gradient(to bottom, red, blue)", "linear-gradient(#ff0000, #0000ff)", "linear-gradient(#ff0000, #0000ff)"},
	{
		"linear-gradient(to bottom right, red, blue)",
		"linear-gradient(to right bottom, #ff0000, #0000ff)",
		"linear-gradient(to right bottom, #ff0000, #0000ff)",
	},
	{"linear-gradient(180deg, red, blue)", "linear-gradient(#ff0000, #0000ff)", "linear-gradient(#ff0000, #0000ff)"},
	{
		"linear-gradient(-45deg, red, blue)",
		"linear-gradient(-45deg, #ff0000, #0000ff)",
		"linear-gradient(-45deg, #ff0000, #0000ff)",
	},
	{
		"linear-gradient(1rad, red, blue)",
		"linear-gradient(57.2958deg, #ff0000, #0000ff)",
		"linear-gradient(57.2958deg, #ff0000, #0000ff)",
	},
	{
		"linear-gradient(0.5turn in oklab, red, blue)",
		"linear-gradient(in oklab, #ff0000, #0000ff)",
		"linear-gradient(in oklab, #ff0000, #0000ff)",
	},
	{"linear-gradient(in srgb, red, blue)", "linear-gradient(#ff0000, #0000ff)", "linear-gradient(#ff0000, #0000ff)"},
	{
		"linear-gradient(in oklab, red, blue)",
		"linear-gradient(in oklab, #ff0000, #0000ff)",
		"linear-gradient(in oklab, #ff0000, #0000ff)",
	},
	{
		"linear-gradient(in hsl shorter hue, red, blue)",
		"linear-gradient(in hsl, #ff0000, #0000ff)",
		"linear-gradient(in hsl, #ff0000, #0000ff)",
	},
	{"radial-gradient(ellipse, red, blue)", "radial-gradient(#ff0000, #0000ff)", "radial-gradient(#ff0000, #0000ff)"},
	{
		"radial-gradient(ellipse at center, red, blue)",
		"radial-gradient(#ff0000, #0000ff)",
		"radial-gradient(#ff0000, #0000ff)",
	},
	{"radial-gradient(at 50% 50%, red, blue)", "radial-gradient(#ff0000, #0000ff)", "radial-gradient(#ff0000, #0000ff)"},
	{"radial-gradient(at center, red, blue)", "radial-gradient(#ff0000, #0000ff)", "radial-gradient(#ff0000, #0000ff)"},
	{
		"radial-gradient(circle farthest-corner, red, blue)",
		"radial-gradient(circle, #ff0000, #0000ff)",
		"radial-gradient(circle, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(closest-side, red, blue)",
		"radial-gradient(closest-side, #ff0000, #0000ff)",
		"radial-gradient(closest-side, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(farthest-side ellipse, red, blue)",
		"radial-gradient(farthest-side, #ff0000, #0000ff)",
		"radial-gradient(farthest-side, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(circle 10px, red, blue)",
		"radial-gradient(10px, #ff0000, #0000ff)",
		"radial-gradient(10px, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(10px, red, blue)",
		"radial-gradient(10px, #ff0000, #0000ff)",
		"radial-gradient(10px, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(10px 20%, red, blue)",
		"radial-gradient(10px 20%, #ff0000, #0000ff)",
		"radial-gradient(10px 20%, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(1em 2em at 1em 2em, red, blue)",
		"radial-gradient(16px 32px at 16px 32px, #ff0000, #0000ff)",
		"radial-gradient(16px 32px at 16px 32px, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(at top, red, blue)",
		"radial-gradient(at 50% 0%, #ff0000, #0000ff)",
		"radial-gradient(at 50% 0%, #ff0000, #0000ff)",
	},
	{
		"radial-gradient(at right 10px bottom 20px, red, blue)",
		"radial-gradient(at calc(100% - 10px) calc(100% - 20px), #ff0000, #0000ff)",
		"radial-gradient(at calc(100% - 10px) calc(100% - 20px), #ff0000, #0000ff)",
	},
	{
		"radial-gradient(circle at 0 0, red, blue)",
		"radial-gradient(circle at 0px 0px, #ff0000, #0000ff)",
		"radial-gradient(circle at 0px 0px, #ff0000, #0000ff)",
	},
	{"conic-gradient(from 0, red, blue)", "conic-gradient(#ff0000, #0000ff)", "conic-gradient(#ff0000, #0000ff)"},
	{
		"conic-gradient(from 1rad, red, blue)",
		"conic-gradient(from 57.2958deg, #ff0000, #0000ff)",
		"conic-gradient(from 57.2958deg, #ff0000, #0000ff)",
	},
	{
		"conic-gradient(at 10px 20px, red, blue)",
		"conic-gradient(at 10px 20px, #ff0000, #0000ff)",
		"conic-gradient(at 10px 20px, #ff0000, #0000ff)",
	},
	{"conic-gradient(at center, red, blue)", "conic-gradient(#ff0000, #0000ff)", "conic-gradient(#ff0000, #0000ff)"},
	{
		"conic-gradient(red 10%, blue 50%)",
		"conic-gradient(#ff0000 10%, #0000ff 50%)",
		"conic-gradient(#ff0000 10%, #0000ff 50%)",
	},
	{
		"conic-gradient(red 0.25turn 0.5turn, blue)",
		"conic-gradient(#ff0000 90deg, #ff0000 180deg, #0000ff)",
		"conic-gradient(#ff0000 90deg, #ff0000 180deg, #0000ff)",
	},
	{"conic-gradient(red, 50%, blue)", "conic-gradient(#ff0000, 50%, #0000ff)", "conic-gradient(#ff0000, 50%, #0000ff)"},
	{
		"conic-gradient(red, 90deg, blue)",
		"conic-gradient(#ff0000, 90deg, #0000ff)",
		"conic-gradient(#ff0000, 90deg, #0000ff)",
	},
	{
		"cross-fade(url(a.png) 30%, url(b.png) 70%)",
		`cross-fade(url("a.png") 30%, url("b.png") 70%)`,
		`cross-fade(url("a.png") 30%, url("b.png") 70%)`,
	},
	{"cross-fade(url(a.png) 150%, url(b.png))", "none", "none"},
	{
		"cross-fade(url(a.png) calc(10% + 20%), url(b.png))",
		`cross-fade(url("a.png") 30%, url("b.png"))`,
		`cross-fade(url("a.png") 30%, url("b.png"))`,
	},
	{`image(rtl "a.png", red)`, `image(rtl url("a.png"), #ff0000)`, `image(rtl url("a.png"), #ff0000)`},
	{`image("a.png", light-dark(red, blue))`, `image(url("a.png"), #ff0000)`, `image(url("a.png"), #0000ff)`},
	{"image(currentcolor)", "image(#123456)", "image(#123456)"},
	{
		"linear-gradient(red 1em, blue 2rem)",
		"linear-gradient(#ff0000 16px, #0000ff 32px)",
		"linear-gradient(#ff0000 16px, #0000ff 32px)",
	},
	{
		"linear-gradient(red, blue) , none",
		"linear-gradient(#ff0000, #0000ff), none",
		"linear-gradient(#ff0000, #0000ff), none",
	},
}

// An image's getComputedStyle text is written from its typed tree on the
// element: angles in degrees and defaults left out, the side or corner in
// Chrome's order, a radial's shape and size words as Chrome's, the centre
// from the box's top-left where it is not the middle, a hint kept, a stop
// with two positions written as two, colours as they compute in the
// element's scheme, currentcolor the element's colour.
func TestAnImagesTextIsWrittenFromItsTree(t *testing.T) {
	t.Parallel()

	for _, row := range imageTexts {
		assert.Equal(t, row.light, imageTextUnder(t, "background-image", row.value, "light"), "%s, light", row.value)
		assert.Equal(t, row.dark, imageTextUnder(t, "background-image", row.value, "dark"), "%s, dark", row.value)
	}
}

// The image longhands write one text for one image.
func TestTheImageLonghandsWriteOneText(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"linear-gradient(30deg, currentcolor, blue 1em)", "radial-gradient(circle closest-side at 1em 50%, red, blue)",
		"conic-gradient(from 0.25turn, red 0.5turn, blue)", `url("a.png")`, "cross-fade(url(a.png) 30%, red)", "none",
	} {
		expected := imageTextUnder(t, "background-image", value, "dark")
		for _, name := range []string{"mask-image", "border-image-source", "mask-border-source"} {
			assert.Equal(t, expected, imageTextUnder(t, name, value, "dark"), "%s: %s", name, value)
		}
	}
}

// A transition hint, a lone position between two stops, is written where
// it stands and bends the mix of its two colours: at the hint, the blend
// is halfway, where without it the blend is still nearer the first.
func TestAHintIsWrittenAndBendsTheMix(t *testing.T) {
	t.Parallel()

	n, tr := imageUnder(t, "background-image", "linear-gradient(in oklch, red, 30%, oklch(0.5 0.1 30))", "light")
	text, _ := inspect(tr.Element(n)).ComputedValue("background-image")
	assert.Equal(t, "linear-gradient(in oklch, #ff0000, 30%, oklch(0.5 0.1 30))", text)
	plain, _ := imageUnder(t, "background-image", "linear-gradient(in oklch, red, oklch(0.5 0.1 30))", "light")
	bent := stopNear(styleOf(n).BackgroundImages[0].Gradient, 30)
	even := stopNear(styleOf(plain).BackgroundImages[0].Gradient, 30)
	halfway := stopNear(styleOf(plain).BackgroundImages[0].Gradient, 50)
	assert.InDelta(t, halfway.Color.R, bent.Color.R, 0.02, "at the hint the blend is halfway")
	assert.Greater(t, even.Color.R, bent.Color.R+0.05, "without the hint it is still nearer red")
}

// stopNear is the stop of g placed nearest percent of the line.
func stopNear(g *computed.Gradient, percent float32) computed.Stop {
	nearest := g.Stops[0]
	for _, s := range g.Stops {
		if math.Abs(float64(s.At.Percent-percent)) < math.Abs(float64(nearest.At.Percent-percent)) {
			nearest = s
		}
	}

	return nearest
}

// A radial gradient's explicit size is kept in the tree and written, and
// drawn at that size.
func TestARadialGradientsExplicitSizeIsWritten(t *testing.T) {
	t.Parallel()

	n, tr := imageUnder(t, "background-image", "radial-gradient(1em 2em at 1em 2em, red, blue)", "light")
	text, _ := inspect(tr.Element(n)).ComputedValue("background-image")
	assert.Equal(t, "radial-gradient(16px 32px at 16px 32px, #ff0000, #0000ff)", text)
}

// Two gradients of a cross-fade() that differ by their angle alone are two
// pictures, with two addresses; the same gradient has the one.
func TestFadesDifferingByAngleAloneAreTwoPictures(t *testing.T) {
	t.Parallel()

	n, _ := imageUnder(t, "background-image",
		"cross-fade(linear-gradient(30deg, red, blue), linear-gradient(60deg, red, blue))", "light")
	fades := styleOf(n).BackgroundImages[0].Fades
	require.Len(t, fades, 2)
	assert.Equal(t, float32(30), fades[0].Gradient.Angle)
	assert.Equal(t, float32(60), fades[1].Gradient.Angle)
	assert.NotEqual(t, computed.FadeAddress(fades[:1]), computed.FadeAddress(fades[1:]))
	assert.Equal(t, computed.FadeAddress(fades[:1]), computed.FadeAddress(fades[:1]), "the same picture, the same address")
}

// imageTextUnder is the text getComputedStyle writes for value as name on a
// div under a parent of the scheme, a colour and a custom property.
func imageTextUnder(t *testing.T, name, value, scheme string) string {
	t.Helper()
	n, tr := imageUnder(t, name, value, scheme)
	text, _ := inspect(tr.Element(n)).ComputedValue(name)

	return text
}

// imageUnder is a div with value as name, computed under a parent of the
// scheme, a colour and a custom property, and the transitions that
// computed it, which write its values.
func imageUnder(t *testing.T, name, value, scheme string) (*dom.Node, *cascade.Transitions) {
	t.Helper()
	sheet := ".d { color-scheme: " + scheme + "; color: #123456; --p: 20% } .i { " + name + ": " + value + " }"
	sh, _ := Parse("image.css", sheet, Browser())
	n := el(dom.Div, "i", "i")
	div := el(dom.Div, "d", "d")
	div.Append(n)
	tr := NewTransitions()
	tr.Compute(page(div), []*Sheet{sh})

	return n, tr
}
