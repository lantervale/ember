package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBackgroundPositionComputesByAxis(t *testing.T) {
	for _, c := range []struct{ css, name, want string }{
		{"background-position: right 10px top", propBackgroundPositionX, "calc(100% - 10px)"},
		{"background-position: right 10px top", propBackgroundPositionY, "0%"},
		{"background-position: center, left 5px bottom", shortBackgroundPosition, "50% 50%, 5px 100%"},
		{"background-position-x: 10px, right; background-position-y: 20px", shortBackgroundPosition,
			"10px 20px, 100% 20px"},
		{"background: url(a.png) 30% 4px", shortBackgroundPosition, "30% 4px"},
		{"background-position-x: left -20%", propBackgroundPositionX, "-20%"},
	} {
		tr, _, d, _ := animationPage(t, "div { "+c.css+" }")

		got, _ := Inspect(tr.Element(d)).ComputedValue(c.name)

		assert.Equal(t, c.want, got, c.css)
	}
	assert.NoError(t, validate(propBackgroundPositionX, componentsOf("x-start, x-end 4px")))
	assert.Error(t, validate(propBackgroundPositionX, componentsOf("top")))
	assert.Error(t, validate(propBackgroundPositionY, componentsOf("10px 20px")))
}

func TestBackgroundSizeComputesToBothSides(t *testing.T) {
	for _, c := range []struct{ value, want string }{
		{"1px", "1px auto"},
		{"auto auto", "auto"},
		{"auto 4%", "auto 4%"},
		{"cover, contain", "cover, contain"},
		{"2% 3%", "2% 3%"},
	} {
		tr, _, d, _ := animationPage(t, "div { background-size: "+c.value+" }")

		got, _ := Inspect(tr.Element(d)).ComputedValue("background-size")

		assert.Equal(t, c.want, got, c.value)
	}
}

func TestBackgroundPositionXInterpolatesToAnEdge(t *testing.T) {
	tr, _, d, _ := animationPage(t, `@keyframes k {
	from { background-position-x: 0% } to { background-position-x: right } }
div { animation: k 2s linear -1s paused }`)

	got, _ := Inspect(tr.Element(d)).ComputedValue(propBackgroundPositionX)

	assert.Equal(t, "50%", got)
}
