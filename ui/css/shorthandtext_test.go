package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAFourSidesShorthandComputesToItsShortestForm(t *testing.T) {
	for _, c := range []struct{ css, name, want string }{
		{"margin: 1px 2px 3px 4px", "margin", "1px 2px 3px 4px"},
		{"margin: 1px 2px 3px", "margin", "1px 2px 3px"},
		{"margin: 1px 2px", "margin", "1px 2px"},
		{"margin: 5px", "margin", "5px"},
		{"padding: 1px 2px 1px 3px", "padding", "1px 2px 1px 3px"},
		{"inset: auto 2px", "inset", "auto 2px"},
		{"border-style: solid none", "border-style", "solid none"},
	} {
		tr, _, d, _ := animationPage(t, "div { "+c.css+" }")

		got, ok := Inspect(tr.Element(d)).ComputedValue(c.name)

		assert.True(t, ok, c.css)
		assert.Equal(t, c.want, got, c.css)
	}
}

func TestABareZeroLengthComputesToPixels(t *testing.T) {
	tr, _, d, _ := animationPage(t, "div { margin: 0; line-height: 0 }")

	margin, _ := Inspect(tr.Element(d)).ComputedValue("margin-top")
	lineHeight, _ := Inspect(tr.Element(d)).ComputedValue("line-height")

	assert.Equal(t, "0px", margin)
	assert.Equal(t, "0", lineHeight)
}

func TestALogicalShorthandReadsTheSidesOfItsElementsFlow(t *testing.T) {
	tr, _, d, _ := animationPage(t, "div { direction: rtl; margin: 0 2px 0 1px }")

	inline, _ := Inspect(tr.Element(d)).ComputedValue("margin-inline")
	block, _ := Inspect(tr.Element(d)).ComputedValue("margin-block")

	assert.Equal(t, "2px 1px", inline)
	assert.Equal(t, "0px", block)
}

func TestAPairShorthandComputesToOneValueWhenBothAreTheSame(t *testing.T) {
	tr, _, d, _ := animationPage(t, "div { overflow: hidden; overscroll-behavior: contain none }")

	overflow, _ := Inspect(tr.Element(d)).ComputedValue("overflow")
	overscroll, _ := Inspect(tr.Element(d)).ComputedValue("overscroll-behavior")

	assert.Equal(t, "hidden", overflow)
	assert.Equal(t, "contain none", overscroll)
}

func TestAShorthandReadsItsMovingLonghands(t *testing.T) {
	tr, _, d, _ := animationPage(t, `@keyframes k { from { margin-left: 0px } to { margin-left: 20px } }
div { animation: k 2s linear -1s paused }`)

	got, _ := Inspect(tr.Element(d)).ComputedValue("margin")

	assert.Equal(t, "0px 0px 0px 10px", got)
}
