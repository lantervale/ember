package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

// The texts are Chrome 158's.
func TestTimesAreWrittenInSeconds(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ name, value, computed string }{
		{"animation-duration", "1500ms, 2s", "1.5s, 2s"},
		{"animation-duration", "calc(NaN * 1s)", "0s"},
		{"animation-duration", "calc(infinity * 1s)", "1.79769e+308s"},
		{"animation-duration", "calc(-infinity * 1s)", "0s"},
		{"animation-duration", "max(1s, 2ms)", "1s"},
		{"animation-duration", "0.0001ms", "1e-07s"},
		{"animation-delay", "-1500ms, 2s", "-1.5s, 2s"},
		{"animation-delay", "calc(-infinity * 1s)", "-1.79769e+308s"},
		{"animation-delay", "calc(1ms * sibling-index())", "0.001s"},
		{"transition-duration", "1ms", "0.001s"},
		{"transition-duration", "calc(-1s)", "0s"},
		{"transition-delay", "0.1234567s", "0.123457s"},
		{"transition-delay", "123456789ms", "123457s"},
		{"transition-timing-function", "ease, cubic-bezier(0.1, 0, 1, 2)", "ease, cubic-bezier(0.1, 0, 1, 2)"},
	} {
		sheet, warnings := css.Parse("t.css", "p { "+c.name+": "+c.value+" }")

		assert.Empty(t, warnings, c.value)
		assert.Equal(t, c.computed, computedUnder(sheet, c.name), c.value)
	}
}
