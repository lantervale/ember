package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

// The texts are Chrome 158's, but for its largest number, a double's.
func TestAFunctionOfAnEndlessNumberOrNoneIsWorkedOutAsInCSS(t *testing.T) {
	t.Parallel()

	const (
		none    = "0"
		endless = "3.40282e+38"
	)
	for value, computed := range map[string]string{
		"round(NaN, 5)":            none,
		"round(infinity, 5)":       endless,
		"round(-infinity, -5)":     "-" + endless,
		"round(up, infinity, 5)":   endless,
		"round(infinity, 0)":       none,
		"round(pi, 2)":             "4",
		"pow(1, infinity)":         none,
		"pow(-1, -infinity)":       none,
		"pow(1, NaN)":              none,
		"pow(NaN, 0)":              none,
		"pow(infinity, 0)":         "1",
		"pow(2, infinity)":         endless,
		"hypot(infinity, NaN)":     none,
		"hypot(NaN, infinity)":     none,
		"hypot(infinity, 5)":       endless,
		"log(2, 1)":                none,
		"log(2, 0)":                none,
		"calc(1 / log(1, 0.5))":    endless,
		"calc(1 / log(1, 2))":      endless,
		"calc(1 + 0 * log(1, 1))":  none,
		"calc(1 + 0 * log(2, -2))": none,
		"log(8, 2)":                "3",
	} {
		sheet, warnings := css.Parse("t.css", "p { scale: "+value+" }")

		assert.Empty(t, warnings, value)
		assert.Equal(t, computed, computedUnder(sheet, "scale"), value)
	}
}
