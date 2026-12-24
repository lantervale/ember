package css //nolint:testpackage // tests the unexported grammar of contain-intrinsic-size

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestContainIntrinsicSizeTakesNoneALengthOrAutoWithEither(t *testing.T) {
	valid := map[string][]string{
		"contain-intrinsic-width":  {"none", "1px", "2em", "auto 1px", "auto none"},
		"contain-intrinsic-height": {"none", "auto 3px"},
		"contain-intrinsic-size": {"none", "1px", "2em 3px", "none none", "1px none", "auto 1px 1px",
			"1px auto 1px", "auto 1px auto 1px", "auto none auto 2px"},
	}
	invalid := map[string][]string{
		"contain-intrinsic-height": {"legacy", "-1px", "1px 1px", "1px none", "auto 1px auto", "20%", "1px auto",
			"auto", "none auto"},
		"contain-intrinsic-size": {"legacy", "auto legacy", "10%", "2em 3px 5px", "1px 1%", "1px auto auto",
			"-1px", "auto", "auto 1px 1px auto", "1px 1px auto"},
	}

	for name, values := range valid {
		for _, v := range values {
			assert.NoError(t, validate(name, componentsOf(v)), "%s: %s", name, v)
		}
	}
	for name, values := range invalid {
		for _, v := range values {
			assert.Error(t, validate(name, componentsOf(v)), "%s: %s", name, v)
		}
	}
}

func TestContainIntrinsicSizeComputesToPixels(t *testing.T) {
	tr, _, d, _ := animationPage(t, `div { font-size: 10px; contain-intrinsic-size: auto 2em 3px }`)

	width, _ := Inspect(tr.Element(d)).ComputedValue("contain-intrinsic-width")
	height, _ := Inspect(tr.Element(d)).ComputedValue("contain-intrinsic-height")

	assert.Equal(t, "auto 20px", width)
	assert.Equal(t, "3px", height)

	tr, _, d, _ = animationPage(t, `div { contain-intrinsic-height: auto none }`)
	width, _ = Inspect(tr.Element(d)).ComputedValue("contain-intrinsic-width")
	height, _ = Inspect(tr.Element(d)).ComputedValue("contain-intrinsic-height")

	assert.Equal(t, "none", width)
	assert.Equal(t, "auto none", height)

	tr, _, d, _ = animationPage(t, `div { contain-intrinsic-inline-size: 4px; contain-intrinsic-block-size: auto 5px }`)
	width, _ = Inspect(tr.Element(d)).ComputedValue("contain-intrinsic-width")
	height, _ = Inspect(tr.Element(d)).ComputedValue("contain-intrinsic-height")

	assert.Equal(t, "4px", width)
	assert.Equal(t, "auto 5px", height)
}

func TestContainIntrinsicSizeInterpolatesLengthsOfTheSameKind(t *testing.T) {
	for _, c := range []struct{ from, to, want string }{
		{"10px", "30px", "20px"},
		{"auto 10px", "auto 30px", "auto 20px"},
		{"10px", "auto 30px", "auto 30px"},
		{"none", "30px", "30px"},
	} {
		tr, _, d, _ := animationPage(t, `@keyframes k { from { contain-intrinsic-width: `+c.from+
			` } to { contain-intrinsic-width: `+c.to+` } }
div { animation: k 2s linear -1s paused }`)

		got, _ := Inspect(tr.Element(d)).ComputedValue("contain-intrinsic-width")

		assert.Equal(t, c.want, got, "%s to %s", c.from, c.to)
	}
}

func TestContainIntrinsicSizeIsReadWholeFromItsLonghands(t *testing.T) {
	for _, c := range []struct{ css, want string }{
		{"contain-intrinsic-size: 10px 20px", "10px 20px"},
		{"contain-intrinsic-size: auto 5px", "auto 5px"},
		{"contain-intrinsic-size: auto 1px auto 1px", "auto 1px"},
		{"contain-intrinsic-width: auto none", "auto none none"},
	} {
		tr, _, d, _ := animationPage(t, "div { "+c.css+" }")

		got, _ := Inspect(tr.Element(d)).ComputedValue(computed.ShortContainIntrinsic)

		assert.Equal(t, c.want, got, c.css)
	}
}
