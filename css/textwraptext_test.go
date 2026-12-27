package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
)

// As Chrome 158 writes each, declared and computed alike.
func TestATextWrapIsWrittenInAsFewWordsAsSayIt(t *testing.T) {
	t.Parallel()

	for written, want := range map[string]string{
		"wrap":           "wrap",
		"nowrap":         "nowrap",
		"auto":           "wrap",
		"wrap auto":      "wrap",
		"auto wrap":      "wrap",
		"nowrap auto":    "nowrap",
		"auto nowrap":    "nowrap",
		"balance":        "balance",
		"wrap balance":   "balance",
		"balance wrap":   "balance",
		"wrap pretty":    "pretty",
		"stable wrap":    "stable",
		"nowrap balance": "nowrap balance",
		"balance nowrap": "nowrap balance",
		"pretty nowrap":  "nowrap pretty",
	} {
		declarations, warnings := css.ParseInline("text-wrap: "+written, css.Browser())
		require.Empty(t, warnings, written)
		require.Len(t, declarations, 1, written)
		assert.Equal(t, want, css.SpecifiedOf(declarations[0]), written)

		sheet, _ := css.Parse("t.css", "p { text-wrap: "+written+" }")
		assert.Equal(t, want, computedUnder(sheet, "text-wrap"), written)
	}
}

func TestATextWrapIsWrittenFromWhateverSetsItsLonghands(t *testing.T) {
	t.Parallel()

	for body, want := range map[string]string{
		"":                   "wrap",
		"text-wrap: initial": "wrap",
		"white-space: pre":   "nowrap",
		"text-wrap: nowrap balance; white-space: normal": "balance",
		"text-wrap-style: pretty; white-space: nowrap":   "nowrap pretty",
	} {
		sheet, warnings := css.Parse("t.css", "body { text-wrap: inherit } p { "+body+" }")
		require.Empty(t, warnings, body)

		assert.Equal(t, want, computedUnder(sheet, "text-wrap"), body)
	}
}
