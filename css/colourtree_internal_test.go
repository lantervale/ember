package css

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/values"
)

// oneWalkColours are the colours of this package's colour tests, as they
// are written there: plain, legacy, modern, out of gamut, with none
// channels, relative (currentcolor among the origins), mixed, schemed, in
// math (the element's units among them), contrast-color(), alpha(),
// color-layers(), and what the reading refuses.
//
//nolint:gochecknoglobals // the table of the test
var oneWalkColours = []string{
	// plain
	"#f00", "#ff000080", "#0f08", "#f7efdd", "transparent", "red", "RebeccaPurple", "lightgoldenrodyellow", "Canvas",
	"CanvasText", "buttonborder", "LinkText", "Highlight", "currentcolor",
	// legacy
	"rgb(255, 128, 0)", "rgba(255, 128, 0, 0.5)", "rgb(100%, 50%, 0%)", "rgba(10%, 20%, 30%, 40%)",
	"hsla(240, 100%, 50%, 0.5)", "rgba(0, 0, 0, calc(0 / 0))", "rgba(calc(10 * 10), 50, 50, calc(0.5 + 0.25))",
	"rgba(0,0,0,.5)", "hsl(0, 0%, 0%, calc(50% + (sign(1em - 10px) * 10%)))",
	"rgba(calc(50 + (sign(1em - 10px) * 10)), 400, -400, 0.5)",
	// modern, out of gamut, none
	"rgb(255 128 0 / 25%)", "rgb(300 -5 none)", "rgb(10% 20% 30%)", "rgb(128 none none)", "rgb(none none none / .5)",
	"rgba(20% none none / none)", "oklch(62.8% 0.2577 29.23)", "oklch(1 0 0)", "oklch(0 0 0 / 0.5)",
	"oklch(0.5198 0.1769 142.5deg)", "oklch(none 0.2 -20deg)", "oklch(200 calc(0.1) 30)", "hsl(120 100% 25%)",
	"hsl(120deg 100% 25% / 0.5)", "hsl(0.5turn 50 50)", "hsl(none 0% 50%)", "hsl(-120 60% 40%)", "hsl(30 150% 50%)",
	"hsl(120 none 50)", "hsla(none none none / none)", "hwb(0 60% 60%)", "hwb(120 30% 50%)", "hwb(320deg 30% 40%)",
	"hwb(90deg 10 10 / 50%)", "hwb(120 30 none / 0.5)", "lab(50 40 -20)", "lab(70% 20% 30%)", "lab(30 none 10 / 0.75)",
	"LAB(400 0 10 / 1)", "lch(60 40 120)", "lch(40% 30% 300deg)", "lch(70 -10 40)", "lch(10 20 1.28rad)",
	"oklab(0.6 0.1 -0.1)", "oklab(60% 20% 10%)", "oklab(0.5 calc(-infinity) 0)", "color(srgb 0.2 0.4 0.6)",
	"color(srgb-linear 0.2 0.4 0.6)", "color(display-p3 0.3 0.5 0.7)", "color(display-p3-linear 0.2 0.2 0.2)",
	"color(a98-rgb 0.5 0.4 0.3)", "color(prophoto-rgb 0.5 0.4 0.3)", "color(rec2020 0.5 0.4 0.3)",
	"color(xyz 0.2 0.3 0.4)", "color(xyz-d50 0.2 0.3 0.4)", "color(xyz-d65 0.2 0.3 0.4)",
	"color(srgb 50% 20% 10% / 0.5)", "color(srgb 1.5 -0.5 0.5)", "color(srgb 0 0 0 / 110%)",
	"color(display-p3 none none none)",
	// math
	"rgb(calc(255 / 2) calc(10 + 20) 0)", "rgb(calc(100% / 3) 50% 0%)",
	"rgb(min(300, 120) max(10, 20) clamp(0, 400, 255))", "rgb(10 20 30 / calc(25% * 2))",
	"oklch(calc(0.5 + 0.1) calc(0.1 * 2) calc(90deg * 2))", "lab(calc(25 * 2) calc(-10 * 3) round(17, 5))",
	"hsl(calc(0 / 0) 100% 50%)", "hsl(calc(infinity) 100% 50%)", "hsl(calc(-infinity) 100% 50%)",
	"hwb(calc(infinity) 20% 10%)", "hsl(90 50% 50% / calc(0 / 0))", "hwb(calc(0 / 0) 20% 10%)",
	"hwb(90 20% 10% / calc(0 / 0))", "lab(calc(50 * 3) calc(0.5 - 1) calc(1.5) / calc(-0.5 + 1))", "lab(calc(NaN) 0 0)",
	"lab(calc(50%) 50% 0.5)", "color(srgb calc(50% * 3) 0 calc(infinity))",
	"rgb(calc(50% + (sign(1em - 10px) * 10%)) 0 0 / 0.5)", "rgb(0 0 0 / calc(0.75 + (sign(1em - 10px) * 0.1)))",
	"hsla(calc(50deg + (sign(1em - 10px) * 10deg)) -100% 300% / 0.5)",
	"hwb(calc(110 + (sign(1em - 10px) * 10)) 30 50 / 0.5)", "rgb(calc(1em / 1px) 0 0)",
	"rgb(random(30, 10) random(60, 10) random(90, 10))",
	// relative
	"rgb(from red r g b)", "rgb(from red calc(r / 2) g b)", "rgb(from #336699 b g r / 0.5)",
	"rgb(from rgb(10 20 30 / 0.4) r g b / alpha)", "rgb(from #fc0 r 50% none)", "rgb(from rebeccapurple r g none)",
	"rgb(from rgb(none none none / none) r g b)", "hsl(from blue calc(h + 120) s l)",
	"hsl(from rgb(200 100 50) h s calc(l * 0.5))", "hsl(from rebeccapurple h s l / none)", "lab(from #369 l a b)",
	"lch(from orange l c calc(h + 180))", "oklch(from teal calc(l + 0.1) c h)", "oklab(from green l calc(a * -1) b)",
	"hwb(from #808080 h w b)", "hwb(from #3c6 h calc(w + 20) b)", "hwb(from hwb(none none none / none) h w b)",
	"lab(from lab(none none none / none) l a b)", "lab(from lab(50 -30 40) l calc(a / 3) calc(b / 2))",
	"lab(from lab(-200 -300 -400 / -500%) l a b / alpha)", "color(from red srgb calc(r * 0.5) g b)",
	"color(from #369 display-p3 r g b)", "color(from #369 xyz x y z)",
	"color(from color(srgb 0.7 0.5 0.3) srgb r g none)",
	"color(from rgb(from color(xyz-d65 0.99 0.88 0.77) r g b) xyz-d65 x y z)",
	"rgb(from hsl(120 50% 50%) r g b / calc(alpha / 2))", "hsl(from white h s l)", "hsl(from hwb(180 none none) h s l)",
	"hsl(from lab(50 none none) h s l)", "lch(from hwb(180 none none) l c h)", "lch(from lab(50 none none) l c h)",
	"oklch(from oklab(0.5 0.1 none) l c h)", "hsl(from lch(none none 180) h s l)", "lch(from oklch(0.2 none 180) l c h)",
	"hwb(from lch(none 20 180) h w b)", "hwb(from oklch(none 0.2 180) h w b)",
	"rgb(from rebeccapurple b calc(r * .5) 10)", "rgb(from rebeccapurple r calc(b * .5 - g * .5) 10)",
	"rgb(from blue r g random(--foo, b, 150 + b))", "rgb(from Canvas r g b)", "rgb(from light-dark(red, blue) r g b)",
	"lch(from red calc((49.44 - l) * infinity) 0 0)", "lch(from blue calc((49.44 - l) * infinity) 0 0)",
	"lch(from blue calc(infinity * (49.44 - l)) 0 0)", "lch(from blue calc((49.44 - l) / 0) 0 0)",
	"rgb(from blue random(fixed 0.5, 51, 10) random(fixed 0.5, g + 51, g) random(fixed 0.5, b, b))",
	"rgb(from blue r random(fixed 0.5, g, g + 50, 20) b)",
	// relative to currentcolor
	"rgb(from currentcolor r g b)", "rgb(from currentColor r g calc(b / 2))",
	"rgb(from rgb(from currentColor r g b) r g b)", "lab(from currentColor l a b)", "hsl(from currentcolor h s l / 1)",
	"hwb(from currentcolor h w b / alpha)", "oklch(from currentcolor calc(l * 0.5) c calc(h + 180) / calc(alpha / 2))",
	"rgb(from currentcolor calc(r + (sign(1em - 10px) * 10)) g b)", "color(from currentcolor display-p3 r g b)",
	// mixed
	"color-mix(in srgb, red 30%, blue)", "color-mix(in oklch longer hue, red, blue)",
	"color-mix(in srgb, red 10%, blue 30%)", "color-mix(red, red)", "color-mix(in srgb, red)",
	"color-mix(in srgb, red, blue, lime)", "color-mix(in srgb, red 50%, blue 50%, lime 50%)",
	"color-mix(in srgb, red 50%, blue, lime)", "color-mix(in srgb, red 20%, blue 20%)",
	"color-mix(in hsl, red 20%, blue 20%)", "color-mix(in lab, white, black)", "color-mix(in srgb-linear, red, lime)",
	"color-mix(in xyz, #369 25%, #fc0)", "color-mix(in oklab, red 40%, transparent)",
	"color-mix(in hsl shorter hue, hsl(350 50% 50%), hsl(10 50% 50%))", "color-mix(in lch decreasing hue, red, blue)",
	"color-mix(in lch increasing hue, red, blue)", "color-mix(in oklch, white, blue)", "color-mix(in hwb, red, blue)",
	"color-mix(in display-p3, red 75%, blue)",
	"color-mix(in srgb, rgb(from red r g b) 50%, color-mix(in lab, blue, green))",
	"color-mix(in srgb, currentcolor 50%, white)", "color-mix(in srgb, light-dark(red, blue), white)",
	"color-mix(in srgb, red 0%, blue 0%)", "color-mix(in lch, lab(50 none none), lch(11 33 44))",
	"color-mix(in oklch, rgb(none none none), oklch(0.11 0.33 44))", "color-mix(in srgb, 70% red, 50% blue)",
	"color-mix(in srgb, currentcolor, blue)",
	// schemed, contrast, alpha, layers
	"light-dark(#f00, #00f)", "light-dark(rgb(0 255 0), Canvas)", "light-dark(currentcolor, white)",
	"contrast-color(red)", "contrast-color(currentcolor)", "contrast-color(light-dark(white, black))",
	"alpha(from red / 0.5)", "alpha(from rgb(0 0 0 / 0.5) / calc(alpha / 2))", "alpha(from currentcolor / alpha)",
	"alpha(from rgb(0 0 0 / none) / alpha)", "color-layers(red)", "color-layers(rgba(255, 0, 0, 0.5), blue)",
	"color-layers(normal, rgba(255, 0, 0, 0.5), blue)", "color-layers(multiply, red, rgb(128, 128, 128))",
	"color-layers(screen, rgba(0, 0, 0, 0), white)", "color-layers(currentcolor, white)",
	// refused
	"reddish", "#12", "#ggg", "rgb(1, 2)", "rgb(1 2 3 4)", "rgb(1, 2%, 3)", "rgb(1 2, 3)", "oklch(1, 0, 0)",
	"hsl(0, 0, 0)", "hwb(0, 0%, 0%)", "rgb(from red r g)", "color(foo 1 1 1)", "color-mix(in srgb)", "color-mix()",
	"alpha(from red)", "color-mix(in srgb longer hue, red, blue)", "12px", "rgb(10, 20 30)", "hsl(120, 50, 50)",
	"hsl(120 50% 50% 0.5)", "rgb(from red x g b)", "rgb(calc(1px) 0 0)", "color-mix(in foo, red, blue)",
	"color-mix(in srgb, red -10%, blue)", "lab(from red l a)", "hwb(10, 20%, 30%)", "rgb(from red r, g, b)",
	"rgb(r g b)", "rgb(1 2 3 / none none)", "hsl(50% 50% 50%)", "rgb(none, 1, 2)", "rgba(1, 2, 3, none)",
	"light-dark(red)", "contrast-color(red, blue)", "alpha(red / 1)", "color-layers()", "color-layers(red blue)",
	"rgb(calc(anchor(top) / 1px) 0 0)",
}

// colourEnvs are what an element may have given the reading: nothing,
// its colour, or its colour and its font size.
func colourEnvs() []struct {
	name    string
	cur     *Color
	resolve func(Dim) Dim
} {
	current := Color{R: 0.4, G: 0.2, B: 0.6, A: 0.5}
	sixteen := func(d Dim) Dim { return d.Absolute(&Units{Em: 16, Rem: 16}) }

	return []struct {
		name    string
		cur     *Color
		resolve func(Dim) Dim
	}{
		{"nothing known", nil, nil},
		{"the colour known", &current, nil},
		{"the element known", &current, sixteen},
	}
}

// The colour tree, read once and worked out on the element, gives every
// colour of the colour tests what the one walk over its components gave:
// the same channels in the same space, the same none channels and alpha,
// and a refusal where it refused, whatever the element has given.
func TestTheColourTreeEvaluatesAsTheOneWalkRead(t *testing.T) {
	for _, src := range oneWalkColours {
		c := value2(src)
		for _, e := range colourEnvs() {
			want, wantErr := oneWalk{cur: e.cur, resolve: e.resolve}.read(c, false)
			got, gotErr := colourParser{cur: e.cur, units: unitsOf(e.resolve)}.read(c)
			if wantErr != nil {
				assert.Error(t, gotErr, "%s, %s: the one walk refused it", src, e.name)
				continue
			}
			require.NoError(t, gotErr, "%s, %s", src, e.name)
			assertSameColour(t, want, got, src+", "+e.name)
		}
	}
}

// unitsOf is f as the element's units, nil for none.
func unitsOf(f func(Dim) Dim) values.ElementUnits {
	if f == nil {
		return nil
	}

	return values.UnitsFunc(f)
}

// assertSameColour fails where got is not want: NaN equals NaN here, as a
// channel of calc(0 / 0) is one.
func assertSameColour(t *testing.T, want, got values.Colour, msg string) {
	t.Helper()
	assert.Equal(t, want.Space, got.Space, msg+": space")
	assert.Equal(t, want.Missing, got.Missing, msg+": none channels")
	for i := range 3 {
		assertSameNumber(t, want.Ch[i], got.Ch[i], msg+": channel")
	}
	assertSameNumber(t, want.Alpha, got.Alpha, msg+": alpha")
}

func assertSameNumber(t *testing.T, want, got float64, msg string) {
	t.Helper()
	if math.IsNaN(want) {
		assert.True(t, math.IsNaN(got), "%s: want NaN, got %v", msg, got)
		return
	}
	assert.InDelta(t, want, got, 1e-9, msg)
}

// A colour that needs nothing of the element is read as its colour: the
// tree holds only what waits for the element.
func TestAColourThatNeedsNothingOfTheElementIsReadAsItsColour(t *testing.T) {
	for _, src := range []string{"red", "#f008", "rgb(from red r g b)", "oklch(0.5 0.1 30)",
		"color-mix(in srgb, red, blue)", "rgb(calc(255 / 2) 0 0)", "alpha(from red / 0.5)", "contrast-color(red)",
		"color-layers(red, blue)"} {
		x, err := readColour(value2(src), false)
		require.NoError(t, err, src)
		assert.IsType(t, values.Plain{}, x, src)
	}
	for _, src := range []string{"rgb(from currentcolor r g b)", "Canvas", "light-dark(red, blue)",
		"rgb(calc(1em / 1px) 0 0)", "color-mix(in srgb, currentcolor, blue)", "rgb(from red calc(r + 1em / 1px) g b)",
		"alpha(from currentcolor / 0.5)", "contrast-color(Canvas)", "color-layers(light-dark(red, blue), white)"} {
		x, err := readColour(value2(src), false)
		require.NoError(t, err, src)
		assert.NotEqual(t, values.Plain{}, x, src)
		assert.False(t, x.Fixed(), src)
	}
}

// A colour read once is worked out on each element: currentcolor as its
// colour, a channel's math in its font size, light-dark() and a system
// colour by its used scheme.
func TestAColourReadOnceIsWorkedOutOnEachElement(t *testing.T) {
	red := Color{R: 1, A: 1}
	blue := Color{B: 1, A: 1}
	twelve := func(d Dim) Dim { return d.Absolute(&Units{Em: 12, Rem: 12}) }
	for _, c := range []struct {
		src  string
		env  values.Env
		want Color
	}{
		{"rgb(from currentcolor r g calc(b / 2))", values.Env{Cur: blue, HasCur: true}, Color{B: 0.5, A: 1}},
		{"rgb(from currentcolor r g calc(b / 2))", values.Env{Cur: red, HasCur: true}, Color{R: 1, A: 1}},
		{"rgb(from currentcolor r g b)", values.Env{}, Color{A: 1}},
		{"rgb(calc(sign(1em - 10px) * 255) 0 0)", values.Env{Units: values.UnitsFunc(twelve)}, Color{R: 1, A: 1}},
		{"rgb(calc(sign(1em - 10px) * 255) 0 0)", values.Env{}, Color{A: 1}},
		{"light-dark(red, blue)", values.Env{Dark: true}, blue},
		{"light-dark(red, blue)", values.Env{}, red},
		{"Canvas", values.Env{Dark: true}, Color{R: 0x12 / 255.0, G: 0x12 / 255.0, B: 0x12 / 255.0, A: 1}},
		{"Canvas", values.Env{}, Color{R: 1, G: 1, B: 1, A: 1}},
		{"color-mix(in srgb, light-dark(red, blue), light-dark(red, blue))", values.Env{Dark: true}, blue},
	} {
		x, err := readColour(value2(c.src), false)
		require.NoError(t, err, c.src)
		got := x.Eval(c.env).SRGB()
		assert.InDelta(t, c.want.R, got.R, 1e-9, "%s: red", c.src)
		assert.InDelta(t, c.want.G, got.G, 1e-9, "%s: green", c.src)
		assert.InDelta(t, c.want.B, got.B, 1e-9, "%s: blue", c.src)
		assert.InDelta(t, c.want.A, got.A, 1e-9, "%s: alpha", c.src)
	}
}

// A channel's name in a relative colour's math is a term of the math,
// bound to the origin's channel when the colour is worked out, so the math
// keeps no component.
func TestAChannelsNameInMathIsBoundWhenTheColourIsWorkedOut(t *testing.T) {
	d, err := dimOf(withChannelNames(value2("calc(r * 2 + sign(g - 10))"), channelNames(values.SRGB)))
	require.NoError(t, err)
	_, known := d.Constant()
	assert.False(t, known, "the names wait")

	bound := d.Bind(map[string]float64{"r": 100, "g": 20})
	v, known := bound.Constant()
	assert.True(t, known)
	assert.InDelta(t, 201, v, 1e-9)

	unbound := d.Bind(nil)
	v, known = unbound.Constant()
	assert.True(t, known)
	assert.InDelta(t, -1, v, 1e-9, "a name not bound stands for 0")
}
