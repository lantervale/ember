package values_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

func srgb(r, g, b float64) values.Colour {
	return values.Colour{Space: values.SRGB, Ch: [3]float64{r, g, b}, Alpha: 1}
}

func assertChannels(t *testing.T, want [3]float64, got values.Colour, what string) {
	t.Helper()
	for i := range want {
		assert.InDelta(t, want[i], got.Ch[i], 1e-3, "%s, channel %d", what, i)
	}
}

func TestAColourConvertsBetweenSpacesAndBack(t *testing.T) {
	t.Parallel()
	red := srgb(1, 0, 0)

	hsl := red.To(values.HSL)
	assert.InDelta(t, 0, math.Mod(hsl.Ch[0]+0.5, 360)-0.5, 1e-3, "red's hue in hsl, 360 being 0")
	assertChannels(t, [3]float64{hsl.Ch[0], 100, 50}, hsl, "red in hsl")
	assertChannels(t, [3]float64{1, 0, 0}, hsl.To(values.SRGB), "and back")

	lab := red.To(values.Lab)
	assert.InDelta(t, 54.29, lab.Ch[0], 0.05, "red's lightness in lab")
	assertChannels(t, [3]float64{1, 0, 0}, lab.To(values.SRGB), "lab and back")

	oklch := red.To(values.Oklch)
	assert.InDelta(t, 0.628, oklch.Ch[0], 1e-3, "red's lightness in oklch")
	assert.InDelta(t, 29.23, oklch.Ch[2], 0.05, "red's hue in oklch")

	assert.Equal(t, 2, oklch.Polar(), "oklch's hue is its third channel")
	assert.Equal(t, 0, hsl.Polar(), "hsl's hue is its first")
	assert.Equal(t, -1, red.Polar(), "sRGB has no hue")
}

func TestAColourOutOfGamutIsClampedToItsFunctionsRange(t *testing.T) {
	t.Parallel()
	loud := srgb(1.2, -0.1, 0.5)
	loud.ClampGamut()
	assertChannels(t, [3]float64{1, 0, 0.5}, loud, "rgb() clamps to 0..1")

	hue := values.Colour{Space: values.HSL, Ch: [3]float64{380, 50, 50}, Alpha: 1}
	hue.ClampChannels()
	assert.InDelta(t, 20, hue.Ch[0], 1e-9, "a hue turns round")

	assert.InDelta(t, 0, values.NotNaN(math.NaN()), 1e-9, "NaN is 0")
	assert.InDelta(t, 2, values.NotNaN(2), 1e-9)
}

func TestColoursMixByTheirPercentagesInTheSpaceAsked(t *testing.T) {
	t.Parallel()
	pcts := values.MixPercents([]float64{0, 0}, []bool{false, false})
	assert.Equal(t, []float64{50, 50}, pcts, "two colours with no percentage share equally")
	pcts = values.MixPercents([]float64{30, 0}, []bool{true, false})
	assert.Equal(t, []float64{30, 70}, pcts, "the one left out takes the rest")

	mixed := values.MixColours([]values.Colour{srgb(1, 0, 0), srgb(0, 0, 1)}, []float64{50, 50}, values.SRGB,
		values.HueShorter)
	assertChannels(t, [3]float64{0.5, 0, 0.5}, mixed, "red and blue in sRGB")
	assert.Equal(t, values.SRGB, mixed.Space)

	red := srgb(1, 0, 0).To(values.HSL)
	blue := srgb(0, 0, 1).To(values.HSL)
	short := values.MixPair(red, blue, 0.5, values.HSL, values.HueShorter)
	long := values.MixPair(red, blue, 0.5, values.HSL, values.HueLonger)
	assert.InDelta(t, 300, short.Ch[0], 1e-6, "the shorter way from 0 to 240 passes 300")
	assert.InDelta(t, 120, long.Ch[0], 1e-6, "the longer way passes 120")

	half := values.Colour{Space: values.SRGB, Ch: [3]float64{1, 1, 1}, Alpha: 0.5}
	withAlpha := values.MixColours([]values.Colour{half, srgb(0, 0, 0)}, []float64{50, 50}, values.SRGB,
		values.HueShorter)
	assert.InDelta(t, 0.75, withAlpha.Alpha, 1e-9, "alpha mixes too")
}

func TestASRGBColourIsTheComputedStylesAndItsLuminance(t *testing.T) {
	t.Parallel()
	c := values.Colour{Space: values.Lab, Ch: [3]float64{100, 0, 0}, Alpha: 0.5}.SRGB()
	assert.InDelta(t, 1, c.R, 1e-3)
	assert.InDelta(t, 1, c.G, 1e-3)
	assert.InDelta(t, 1, c.B, 1e-3)
	assert.InDelta(t, 0.5, c.A, 1e-9)

	assert.InDelta(t, 1, values.Luminance(values.Color{R: 1, G: 1, B: 1, A: 1}), 1e-6, "white")
	assert.InDelta(t, 0.2126, values.Luminance(values.Color{R: 1, A: 1}), 1e-4, "red")
	assert.InDelta(t, 0.2140, values.SRGBToLinear(0.5), 1e-4)

	pre := values.Premultiplied(values.Color{R: 1, G: 0, B: 0, A: 0.5})
	assert.InDelta(t, 0.5, float64(pre[0]), 1e-6, "premultiplied red")
	back := values.Straight(pre)
	assert.InDelta(t, 1, back.Ch[0], 1e-6, "straight again")
	assert.InDelta(t, 0.5, back.Alpha, 1e-6)
}

func TestTheTreeIsWorkedOutOnWhatTheElementGives(t *testing.T) {
	t.Parallel()
	plain := values.Plain{C: srgb(0, 1, 0)}
	assert.True(t, plain.Fixed())
	assertChannels(t, [3]float64{0, 1, 0}, plain.Eval(values.Env{}), "a plain colour is itself")

	current := values.Current{}
	assert.False(t, current.Fixed())
	assertChannels(t, [3]float64{0, 0, 0}, current.Eval(values.Env{}), "currentcolor unknown is black")
	assertChannels(t, [3]float64{0, 0, 1},
		current.Eval(values.Env{Cur: values.Color{B: 1, A: 1}, HasCur: true}), "currentcolor known")

	system := values.System{Light: values.Color{A: 1}, Dark: values.Color{R: 1, G: 1, B: 1, A: 1}}
	assertChannels(t, [3]float64{0, 0, 0}, system.Eval(values.Env{}), "a system colour in the light scheme")
	assertChannels(t, [3]float64{1, 1, 1}, system.Eval(values.Env{Dark: true}), "and in the dark one")

	either := values.LightDark{Light: plain, Dark: current}
	assert.False(t, either.Fixed())
	assertChannels(t, [3]float64{0, 1, 0}, either.Eval(values.Env{}), "light-dark() in the light scheme")
}

func TestAColourFunctionBindsItsOriginsChannelsAndTheElementsUnits(t *testing.T) {
	t.Parallel()
	// rgb(from currentcolor r calc(g * 2) 10)
	fn := values.Function{
		Space: values.SRGB, Scale: values.RGBScale, Origin: values.Current{},
		Channels: [3]values.Channel{
			{Form: values.ChannelNamed, Name: "r"},
			{Form: values.ChannelMath, Math: mustMul(t, values.ChannelName("g"), values.Num(2))},
			{Form: values.ChannelNumber, Number: 10},
		},
	}
	assert.False(t, fn.Fixed(), "currentcolor waits for the element")
	env := values.Env{Cur: values.Color{R: 1, G: 0.25, B: 0, A: 1}, HasCur: true}
	col := fn.Eval(env)
	assertChannels(t, [3]float64{1, 0.5, 10.0 / 255}, col, "r, g twice, 10 of 255")
	assert.False(t, col.Missing[0])

	// hsl(calc(1em) 50% none), the em worked out by the element
	ems := values.Function{
		Space: values.HSL, Scale: 1,
		Channels: [3]values.Channel{
			{Form: values.ChannelMathAngle, Math: values.Ems(1)},
			{Form: values.ChannelMathPct, Math: values.Pct(50), Pct: 100},
			{Form: values.ChannelNone},
		},
	}
	assert.False(t, ems.Fixed(), "em waits for the element")
	units := values.UnitsFunc(func(d values.Dim) values.Dim { return d.Absolute(&values.Units{Em: 90}) })
	col = ems.Eval(values.Env{Units: units})
	assertChannels(t, [3]float64{90, 50, 0}, col, "1em is 90 here; 50% of 100; none is 0")
	assert.True(t, col.Missing[2], "none stays missing")
	col = ems.Eval(values.Env{})
	assert.InDelta(t, 0, col.Ch[0], 1e-9, "with nothing of the element the em is 0 and the colour valid")

	alpha := values.WithAlpha{Origin: values.Plain{C: srgb(1, 1, 1)},
		Alpha: values.Channel{Form: values.ChannelNumber, Number: 0.25}}
	assert.True(t, alpha.Fixed())
	assert.InDelta(t, 0.25, alpha.Eval(values.Env{}).Alpha, 1e-9)
}

func TestMixContrastAndLayersAreWorkedOutOverTheirParts(t *testing.T) {
	t.Parallel()
	mix := values.Mix{Space: values.SRGB, Method: values.HueShorter,
		Parts: []values.Expr{values.Plain{C: srgb(1, 0, 0)}, values.Current{}}, Pcts: []float64{50, 50}}
	assert.False(t, mix.Fixed(), "a mix with currentcolor waits")
	col := mix.Eval(values.Env{Cur: values.Color{B: 1, A: 1}, HasCur: true})
	assertChannels(t, [3]float64{0.5, 0, 0.5}, col, "red with the current blue")

	contrast := values.Contrast{Of: values.Plain{C: srgb(1, 1, 1)}}
	assert.True(t, contrast.Fixed())
	assertChannels(t, [3]float64{0, 0, 0}, contrast.Eval(values.Env{}), "black on white")
	assertChannels(t, [3]float64{1, 1, 1}, values.Contrast{Of: values.Plain{C: srgb(0, 0, 0.5)}}.Eval(values.Env{}),
		"white on navy")

	layers := values.Layers{Parts: []values.Expr{
		values.Plain{C: values.Colour{Space: values.SRGB, Ch: [3]float64{1, 0, 0}, Alpha: 0.5}},
		values.Plain{C: srgb(0, 0, 1)},
	}}
	col = layers.Eval(values.Env{})
	assertChannels(t, [3]float64{0.5, 0, 0.5}, col, "half red over blue, the first on top")
	assert.InDelta(t, 1, col.Alpha, 1e-6)
}

func mustMul(t *testing.T, a, b values.Dim) values.Dim {
	t.Helper()
	d, ok := a.Multiply(b, false)
	require.True(t, ok)

	return d
}

func TestTheSpacesTableNamesEachChannel(t *testing.T) {
	t.Parallel()
	assert.Equal(t, [3]string{"r", "g", "b"}, values.Spaces[values.DisplayP3].Names)
	assert.Equal(t, [3]string{"l", "c", "h"}, values.Spaces[values.Oklch].Names)
	assert.Equal(t, values.ChanHue, values.Spaces[values.HSL].Kind[0])
	assert.InDelta(t, 150, values.Spaces[values.LCH].Pct[1], 1e-9, "100% chroma in lch is 150")
	assert.InDelta(t, values.RGBScale, values.ChannelScale(values.SRGB), 1e-9)
	assert.Equal(t, 1, int(values.ChannelScale(values.Lab)))
	_ = computed.CalcPush // the package the maths of a value already imports
}
