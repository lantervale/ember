package css_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

// keptMaths are declarations of math functions only the layout can work out, by the
// text they compute to.
func keptMaths() map[string]string {
	return map[string]string{
		"width: clamp(1px, 5%, 1em)":                  "clamp(1px, 5%, 16px)",
		"width: clamp(none, 5%, 1em)":                 "min(5%, 16px)",
		"width: max(1px, min(5%, 16px))":              "max(1px, min(5%, 16px))",
		"width: calc(max(1%, 1px) / 2)":               "calc(0.5 * max(1%, 1px))",
		"width: calc(-1 * max(1%, 1px))":              "calc(-1 * max(1%, 1px))",
		"width: calc(1px - max(1%, 1px))":             "calc(1px - max(1%, 1px))",
		"width: abs(-10%)":                            "10%",
		"width: calc(1% + round(up, 10%, 3%))":        "13%",
		"width: calc(2 * mod(10%, 3%))":               "2%",
		"width: calc(10px + min(10%, 20%))":           "calc(10px + min(10%, 20%))",
		"width: max(abs(10%), 1px)":                   "max(abs(10%), 1px)",
		"width: calc(2 * min(min(10%, 1px)))":         "calc(2 * min(10%, 1px))",
		"flex-basis: hypot(3%, 4%)":                   "5%",
		"flex-basis: max(0px, 5%)":                    "max(0px, 5%)",
		"flex-basis: hypot(0% + 3px, 0% + 4px)":       "calc(5px)",
		"background-position-x: max(1%, 2em), 5px":    "max(1%, 32px), 5px",
		"flex-basis: calc(2 * clamp(1px, 5%, 1em))":   "calc(2 * clamp(1px, 5%, 16px))",
		"flex-basis: round(10%, 3px)":                 "round(10%, 3px)",
		"min-width: rem(10%, 3px)":                    "rem(10%, 3px)",
		"object-position: max(10%, 2em)":              "max(10%, 32px) 50%",
		"offset-anchor: hypot(3%, 4px)":               "hypot(3%, 4px) 50%",
		"offset-position: min(1px + 1%)":              "calc(1% + 1px) 50%",
		"background-size: max(10%, 2em)":              "max(10%, 32px) auto",
		"border-top-left-radius: max(1%, 2em) 5px":    "max(1%, 32px) 5px",
		"translate: max(1%, 2em) 5px":                 "max(1%, 32px) 5px",
		"grid-template-columns: 10px max(1%, 2em)":    "10px max(1%, 32px)",
		"grid-auto-rows: fit-content(max(1%, 2em))":   "fit-content(max(1%, 32px))",
		"grid-auto-rows: minmax(max(1%, 2em), 100px)": "minmax(max(1%, 32px), 100px)",
	}
}

func TestAFunctionKeptForTheLayoutIsWrittenAsItComputes(t *testing.T) {
	t.Parallel()

	for declaration, computed := range keptMaths() {
		sheet, warnings := css.Parse("t.css", "p { "+declaration+" }")
		name, _, _ := strings.Cut(declaration, ":")

		assert.Empty(t, warnings, declaration)
		assert.Equal(t, computed, computedUnder(sheet, name), declaration)
	}
}

// A number made from a length is not kept as one, so the value is written as declared.
func TestAPositionWithANumberMadeFromALengthIsWrittenAsDeclared(t *testing.T) {
	t.Parallel()

	sheet, _ := css.Parse("t.css", "p { object-position: calc(1px * sign(10%)) 5px }")

	assert.Equal(t, "calc(1px * sign(10%)) 5px", computedUnder(sheet, "object-position"))
}

func TestAShorthandOfTwoListsIsSplitAtTheCommasOfItsLayers(t *testing.T) {
	t.Parallel()

	sheet, _ := css.Parse("t.css", "p { background-position: max(1%, 2em) 5px, right top }")

	assert.Equal(t, "max(1%, 32px) 5px, 100% 0%", computedUnder(sheet, "background-position"))
}
