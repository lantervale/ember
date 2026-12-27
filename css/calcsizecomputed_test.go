package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

func TestAComputedCalcSizeIsItsCalculationSimplifiedInPixels(t *testing.T) {
	t.Parallel()

	for written, want := range map[string]string{
		"calc-size(auto, size)":                             "calc-size(auto, size)",
		"calc-size(min-content, size * 2)":                  "calc-size(min-content, 2 * size)",
		"calc-size(fit-content, 30px + size / 2)":           "calc-size(fit-content, 30px + (0.5 * size))",
		"calc-size(any, 25em)":                              "calc-size(any, 400px)",
		"calc-size(any, 50px + 30%)":                        "calc-size(any, 30% + 50px)",
		"calc-size(any, min(30px, 2em))":                    "calc-size(any, 30px)",
		"calc-size(calc-size(2in, 30px), 25em)":             "calc-size(calc-size(192px, 30px), 400px)",
		"calc-size(calc-size(fit-content, size * 2), size)": "calc-size(calc-size(fit-content, 2 * size), size)",
	} {
		for _, name := range []string{"width", "min-width", "max-height", "flex-basis"} {
			declaration := name + ": " + written
			sheet, warns := css.Parse("t.css", "p { "+declaration+" }")
			if len(warns) != 0 {
				continue // a max size takes no auto
			}
			assert.Equal(t, want, computedUnder(sheet, name), declaration)
		}
	}
}

// WPT's composition tests compare it with a moving one, which is kept multiplied out.
func TestAMinOrMaxSizeReadsMultipliedOut(t *testing.T) {
	t.Parallel()

	for written, want := range map[string]string{
		"calc-size(fit-content, (100px + size) * 0.5 + (200px + size) * 0.5)": "calc-size(fit-content, 150px + size)",
		"calc-size(max-content, (100px + size) * 0.5 + 100px)":                "calc-size(max-content, 150px + (0.5 * size))",
		"calc-size(fit-content, 97.5px + size * 1)":                           "calc-size(fit-content, 97.5px + size)",
		"calc-size(fit-content, 200px + (100px + size) * 0)":                  "calc-size(fit-content, 200px + (0 * size))",
	} {
		for _, name := range []string{"min-width", "max-height"} {
			declaration := name + ": " + written
			sheet, warns := css.Parse("t.css", "p { "+declaration+" }")

			assert.Empty(t, warns, declaration)
			assert.Equal(t, want, computedUnder(sheet, name), declaration)
		}
	}
}
