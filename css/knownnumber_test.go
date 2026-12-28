package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

func TestAMathFunctionIsANumberWhereAPropertyTakesOne(t *testing.T) {
	for _, c := range []struct{ name, value, computed string }{
		{"aspect-ratio", "calc(8 * 2) / calc(3 * 3)", "16 / 9"},
		{"aspect-ratio", "auto calc(16 / 8)", "auto 2 / 1"},
		{"aspect-ratio", "calc(-1)", "0 / 1"},
		{"border-image-slice", "calc(4 * 2) calc(10% + 5%) fill", "8 15% fill"},
		{"border-image-slice", "calc(1 - 5)", "0"},
		{"border-image-slice", "calc(NaN)", "0"},
	} {
		sheet, warnings := css.Parse("t.css", "p { "+c.name+": "+c.value+" }")

		assert.Empty(t, warnings, c.value)
		assert.Equal(t, c.computed, computedUnder(sheet, c.name), "%s: %s", c.name, c.value)
	}
}

func TestAnIterationCountIsAMathFunctionToo(t *testing.T) {
	animations := "spin 1s calc(1 + 2), fade 1s calc(1 / 3), turn 1s infinite, grow 1s"
	sheet, warnings := css.Parse("t.css", "p { animation: "+animations+" }")

	assert.Empty(t, warnings)
	assert.Equal(t, "3, 0.333333, infinite, 1", computedUnder(sheet, "animation-iteration-count"))
}

func TestABorderImagesSliceIsAMathFunctionInItsShorthand(t *testing.T) {
	sheet, warnings := css.Parse("t.css", "p { border-image: url(a.png) calc(2 * 3) fill / 2 }")

	assert.Empty(t, warnings)
	assert.Equal(t, "6 fill", computedUnder(sheet, "border-image-slice"))
	assert.Equal(t, "2", computedUnder(sheet, "border-image-width"))
}

func TestAMathFunctionOfAnotherTypeIsNoNumber(t *testing.T) {
	for _, declaration := range []string{
		"aspect-ratio: calc(1px)",
		"aspect-ratio: calc(10%)",
		"aspect-ratio: -1",
		"border-image-slice: calc(1px)",
		"border-image-slice: -1",
		"animation-iteration-count: calc(1s)",
		"animation-iteration-count: -1",
	} {
		_, warnings := css.Parse("t.css", "p { "+declaration+" }")

		assert.NotEmpty(t, warnings, declaration)
	}
}
