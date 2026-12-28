package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

// The texts are Chrome 158's.
func TestACountFromAMathFunctionIsRoundedAndHeldAtOne(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ name, value, computed string }{
		{"animation-timing-function", "steps(calc(10))", "steps(10)"},
		{"animation-timing-function", "steps(calc(10.5))", "steps(11)"},
		{"animation-timing-function", "steps(calc(0))", "steps(1)"},
		{"transition-timing-function", "steps(calc(10.1), start)", "steps(10, start)"},
		{"animation-timing-function", "steps(calc(1), jump-none)", "steps(2, jump-none)"},
		{"transition-timing-function", "steps(sibling-index(), jump-none)", "steps(2, jump-none)"},
		{"animation-timing-function", "steps(sibling-count(), jump-none)", "steps(2, jump-none)"},
		{"transition-timing-function", "steps(sibling-index())", "steps(1)"},
		{"grid-template-rows", "repeat(calc(3), 10px)", "repeat(3, 10px)"},
		{"grid-template-rows", "repeat(calc(2.5), 10px)", "repeat(3, 10px)"},
		{"grid-template-rows", "repeat(calc(-1), 10px)", "repeat(1, 10px)"},
	} {
		sheet, warnings := css.Parse("t.css", "p { "+c.name+": "+c.value+" }")

		assert.Empty(t, warnings, c.value)
		assert.Equal(t, c.computed, computedUnder(sheet, c.name), c.value)
	}
}

func TestStepsInACustomPropertyTakesThePlaceOfTheElement(t *testing.T) {
	t.Parallel()

	sheet, warnings := css.Parse(
		"t.css",
		"p { --e: steps(sibling-index(), jump-none); transition-timing-function: var(--e) }",
	)

	assert.Empty(t, warnings)
	assert.Equal(t, "steps(2, jump-none)", computedUnder(sheet, "transition-timing-function"))
}

func TestAFeatureTakesTheIntegerOfAMathFunction(t *testing.T) {
	t.Parallel()

	for value, features := range map[string]string{
		`"fooo" calc(10.6)`: "fooo=11",
		`"fooo" calc(0.2)`:  "-fooo",
	} {
		sheet, warnings := css.Parse("t.css", ".item { font-feature-settings: "+value+" }")

		assert.Empty(t, warnings, value)
		assert.Equal(t, features, styleUnder(t, sheet).Font.Features, value)
	}
}

func TestADropCapSinksToTheIntegerOfAMathFunction(t *testing.T) {
	t.Parallel()

	for value, sink := range map[string]int{"1.1 calc(10.6)": 11, "2 calc(0)": 1} {
		sheet, warnings := css.Parse("t.css", ".item { initial-letter: "+value+" }")

		assert.Empty(t, warnings, value)
		assert.Equal(t, sink, styleUnder(t, sheet).InitialLetter.Sink, value)
	}
}

func TestACountWithAnExponentOrBelowOneIsRefused(t *testing.T) {
	t.Parallel()

	for _, declaration := range []string{
		"animation-timing-function: steps(1e1)",
		"animation-timing-function: steps(calc(1px))",
		"grid-template-rows: repeat(1e1, 10px)",
		"grid-template-rows: repeat(0, 10px)",
		`font-feature-settings: "fooo" 1e1`,
		`font-feature-settings: "fooo" 1.1e1`,
		`font-feature-settings: "fooo" -1`,
		"initial-letter: 1.1 1e1",
		"initial-letter: 1.1 1.1e1",
	} {
		_, warnings := css.Parse("t.css", "p { "+declaration+" }")

		assert.Len(t, warnings, 1, declaration)
	}
}
