package css //nolint:testpackage // tests the unexported grammar and serialisation of overflow-clip-margin

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestOverflowClipMarginTakesABoxALengthOrBoth(t *testing.T) {
	for _, v := range []string{"10px", "-10px", "content-box", "10px content-box", "border-box 0px", "padding-box",
		"calc(0.5em - 100px)"} {
		assert.NoError(t, validate(computed.PropClipMargin, componentsOf(v)), v)
	}
	for _, v := range []string{"calc(100% - 50px)", "margin-box", "inset(10px)", "50px 50px", "10%",
		"content-box border-box"} {
		assert.Error(t, validate(computed.PropClipMargin, componentsOf(v)), v)
	}
}

func TestOverflowClipMarginIsWrittenBoxFirst(t *testing.T) {
	for _, c := range []struct{ src, specified, computed string }{
		{"10px", "10px", "10px"},
		{"0px", "0px", "0px"},
		{"content-box", "content-box", "content-box"},
		{"10px content-box", "content-box 10px", "content-box 10px"},
		{"0px border-box", "border-box", "border-box"},
		{"padding-box", "0px", "0px"},
		{"padding-box 10px", "10px", "10px"},
		{"1em border-box", "border-box 1em", "border-box 16px"},
		{"-10px", "-10px", "-10px"},
		{"-10px content-box", "content-box -10px", "content-box -10px"},
		{"-10px padding-box", "-10px", "-10px"},
		{"-10px border-box", "border-box -10px", "border-box -10px"},
	} {
		assert.Equal(t, c.specified, specified(computed.PropClipMargin, componentsOf(c.src)), c.src)

		tr, _, d, _ := animationPage(t, "div { font-size: 16px; overflow-clip-margin: "+c.src+" }")
		got, _ := Inspect(tr.Element(d)).ComputedValue(computed.PropClipMargin)

		assert.Equal(t, c.computed, got, c.src)
	}
}

func TestOverflowClipMarginComputesToItsBoxAndPixels(t *testing.T) {
	_, _, d, _ := animationPage(t, "div { overflow-clip-margin: border-box 12px }")

	assert.Equal(t, computed.ClipMargin{Box: computed.ClipFromBorder, Px: 12}, styleOf(d).ClipMargin)
}
