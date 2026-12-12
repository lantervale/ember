package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func TestAPercentageAndALengthImageWidthInterpolateIntoAMixedOne(t *testing.T) {
	pct := style.ImageWidth{Kind: style.WidthPercent, V: 10}
	px := style.ImageWidth{Kind: style.WidthLength, V: 20}

	got, ok := imageWidths.lerp(style.All(pct), style.All(px), 0.3)

	assert.True(t, ok, "a percentage and a length interpolate")
	assert.Equal(t, style.ImageWidth{Kind: style.WidthMixed, V: 6, Pct: 7}, got.Top)
}

func TestAMixedImageWidthIsWrittenAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct {
		w    style.ImageWidth
		want string
	}{
		{style.ImageWidth{Kind: style.WidthMixed, V: 6, Pct: 7}, "calc(7% + 6px)"},
		{style.ImageWidth{Kind: style.WidthMixed, V: -6, Pct: 13}, "calc(13% + -6px)"},
		{style.ImageWidth{Kind: style.WidthMixed, V: 20, Pct: 0}, "calc(0% + 20px)"},
		{style.ImageWidth{Kind: style.WidthMixed, V: 0, Pct: 10}, "10%"},
	} {
		assert.Equal(t, c.want, imageWidthText(c.w))
	}
}

func TestABorderImageWidthOfALengthAndAPercentageKeepsBoth(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetStyle("border-image-width: calc(20% + 10px)")
	Compute(page(d), nil)

	got := styleOf(d).BorderImageWidth.Top

	assert.Equal(t, style.ImageWidth{Kind: style.WidthMixed, V: 10, Pct: 20}, got)
}

func TestAnInterpolatedImageWidthIsWrittenWithoutFloatNoise(t *testing.T) {
	pct := style.ImageWidth{Kind: style.WidthPercent, V: 10}
	px := style.ImageWidth{Kind: style.WidthLength, V: 20}

	got, _ := imageWidths.lerp(style.All(pct), style.All(px), 0.6)

	assert.Equal(t, "calc(4% + 12px)", imageWidthText(got.Top))
}

func TestADecimalIsWrittenWithSixSignificantDigitsAtMost(t *testing.T) {
	for _, c := range []struct {
		v    float32
		want string
	}{
		{3.9999998, "4"}, {12.5, "12.5"}, {0.333333343, "0.333333"}, {1234567, "1234570"}, {0, "0"},
	} {
		assert.Equal(t, c.want, decimal(c.v), "%v", c.v)
	}
}
