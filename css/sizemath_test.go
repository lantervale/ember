package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

// simplifiedSizes are the longhands written from their style that hold a length and a
// percentage together.
func simplifiedSizes() []string {
	return []string{
		"flex-basis", "min-width", "min-height", "max-width", "max-height",
		"column-gap", "row-gap", "text-indent", "translate", "border-top-left-radius",
		"background-position-x", "grid-auto-rows", "grid-template-columns",
	}
}

// simplifiedMaths are math functions over a percentage, by what they compute to.
func simplifiedMaths() map[string]string {
	return map[string]string{
		"min(1px + 1%)":             "calc(1% + 1px)",
		"hypot(0% + 3px, 0% + 4px)": "calc(5px)",
		"calc(min(10%, 20%) * 2)":   "20%",
		"max(10%, 2em)":             "max(10%, 32px)",
		"calc(1em + min(5px, 1%))":  "calc(16px + min(5px, 1%))",
	}
}

func TestASizeOfAMathFunctionIsWrittenSimplified(t *testing.T) {
	t.Parallel()

	for _, name := range simplifiedSizes() {
		for written, computed := range simplifiedMaths() {
			sheet, warnings := css.Parse("t.css", "p { "+name+": "+written+" }")

			assert.Empty(t, warnings)
			assert.Equal(t, computed, computedUnder(sheet, name), "%s: %s", name, written)
		}
	}
}
