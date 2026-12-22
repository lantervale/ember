package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestAPercentageAndALengthImageWidthInterpolateIntoAMixedOne(t *testing.T) {
	pct := computed.ImageWidth{Kind: computed.WidthPercent, V: 10}
	px := computed.ImageWidth{Kind: computed.WidthLength, V: 20}

	got, ok := imageWidths.lerp(computed.All(pct), computed.All(px), 0.3)

	assert.True(t, ok, "a percentage and a length interpolate")
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthMixed, V: 6, Pct: 7}, got.Top)
}

func TestAMixedImageWidthIsWrittenAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct {
		w    computed.ImageWidth
		want string
	}{
		{computed.ImageWidth{Kind: computed.WidthMixed, V: 6, Pct: 7}, "calc(7% + 6px)"},
		{computed.ImageWidth{Kind: computed.WidthMixed, V: -6, Pct: 13}, "calc(13% + -6px)"},
		{computed.ImageWidth{Kind: computed.WidthMixed, V: 20, Pct: 0}, "calc(0% + 20px)"},
		{computed.ImageWidth{Kind: computed.WidthMixed, V: 0, Pct: 10}, "10%"},
	} {
		assert.Equal(t, c.want, imageWidthText(c.w))
	}
}

func TestABorderImageWidthOfALengthAndAPercentageKeepsBoth(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetStyle("border-image-width: calc(20% + 10px)")
	Compute(page(d), nil)

	got := styleOf(d).BorderImageWidth.Top

	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthMixed, V: 10, Pct: 20}, got)
}

func TestAColourChannelOfMathInEmResolvesOnTheElement(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetStyle("font-size: 16px; color: rgb(calc(50% + (sign(1em - 10px) * 10%)) 0 0 / 0.5)")
	Compute(page(d), nil)

	got := styleOf(d).Color.SRGB()

	assert.InDelta(t, 0.6, got[0], 1e-3, "sign(16px - 10px) is 1: 60%")
	assert.InDelta(t, 0.5, styleOf(d).Color.A, 1e-3)
}
