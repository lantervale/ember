package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedVariations(t *testing.T, sheet string) string {
	t.Helper()
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "font-variation-settings")

	return value
}

func TestFontVariationsComputeOneValueAnAxisInTagOrder(t *testing.T) {
	sheet := `div { font-variation-settings: "wght" 700, "bbbb" 1.5, "wght" 300 }`

	assert.Equal(t, `"bbbb" 1.5, "wght" 300`, computedVariations(t, sheet))
	assert.Equal(t, "normal", computedVariations(t, "div {}"))
}

func TestFontVariationsMoveAxisByAxisWhenBothEndsSetTheSameAxes(t *testing.T) {
	same := `@keyframes v {
		from { font-variation-settings: "aaaa" 0, "bbbb" 10 }
		to { font-variation-settings: "bbbb" 20, "aaaa" 30 }
	}` +
		"\ndiv { animation: v 100s linear -30s }"
	other := `@keyframes w { from { font-variation-settings: "aaaa" 0 } to { font-variation-settings: "cccc" 10 } }` +
		"\ndiv { animation: w 100s linear -30s }"

	assert.Equal(t, `"aaaa" 9, "bbbb" 13`, computedVariations(t, same))
	assert.Equal(t, `"aaaa" 0`, computedVariations(t, other))
}

func TestFontVariationsAddAxisByAxis(t *testing.T) {
	sheet := `@keyframes v { from { font-variation-settings: "test" 100 } to { font-variation-settings: "test" 200 } }` +
		"\ndiv { font-variation-settings: \"test\" 50; animation: v 100s linear -50s; animation-composition: add }"

	assert.Equal(t, `"test" 200`, computedVariations(t, sheet))
}
