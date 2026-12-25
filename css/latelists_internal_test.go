package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// listLonghands are the longhands of lists, each with values it takes: the
// entries of the animations and the transitions, the gap rules' lists and
// the border styles, which settle late when read through variables.
//
//nolint:gochecknoglobals // a test corpus
var listLonghands = map[string][]string{
	"animation-composition":      {"replace", "add, accumulate"},
	"animation-delay":            {"0s", "1s, -200ms", "calc(1s + 500ms)"},
	"animation-direction":        {"normal", "reverse, alternate"},
	"animation-duration":         {"0s", "1s, 2s", "auto"},
	"animation-fill-mode":        {"none", "forwards, both"},
	"animation-iteration-count":  {"1", "infinite, 2.5"},
	"animation-name":             {"none", "spin, none", `"quoted"`},
	"animation-play-state":       {"running", "paused, running"},
	"animation-timing-function":  {"ease", "linear, steps(4, end)", "cubic-bezier(0.1, 0.7, 1, 0.1)"},
	"transition-behavior":        {"normal", "allow-discrete, normal"},
	"transition-delay":           {"0s", "1s, 2s"},
	"transition-duration":        {"0s", "300ms, 1s"},
	"transition-property":        {"all", "none", "width, color", "--x"},
	"transition-timing-function": {"ease", "ease-in, step-start", "linear(0, 0.5 50%, 1)"},
	"border-top-style":           {"none", "solid", "dashed", "hidden"},
	"border-right-style":         {"none", "dotted", "double"},
	"border-bottom-style":        {"none", "groove", "ridge"},
	"border-left-style":          {"none", "inset", "outset"},
	"column-rule-width": {
		"medium", "thin", "2px", "1px, 2px", "repeat(auto, 1px 2px)", "1px, repeat(2, 2px 3px), 4px",
	},
	"row-rule-width": {"medium", "thick", "1em, 2px", "repeat(auto, 1px)"},
	"column-rule-color": {
		"currentcolor", "red", "red, blue", "repeat(auto, red blue)", "light-dark(red, blue), Canvas",
	},
	"row-rule-color": {
		"currentcolor", "rgb(0 0 255 / 50%)", "repeat(2, red), blue",
		"light-dark(red, blue)", "currentcolor, light-dark(Canvas, red)",
	},
}

// Every list longhand read through variables settles late; a plain list is
// not late.
func TestAListLonghandReadThroughVariablesIsLateAtParse(t *testing.T) {
	t.Parallel()

	for name, values := range listLonghands {
		require.NotNil(t, languageProps[name].late, name)
		d := declaration(t, name+": var(--l)")
		assert.NotNil(t, d.Late(), name)
		_, read := d.Specified()
		assert.False(t, read, name)
		plain := declaration(t, name+": "+values[0])
		assert.Nil(t, plain.Late(), "%s: %s", name, values[0])
	}
}

// Settling a list late computes what the token path computed: the same
// sheet, once as parsed and once with its late values taken away so the
// element substitutes the tokens, gives one style for every value of the
// longhand, the keywords of the cascade, a value it refuses and none, in
// both schemes, under a parent that sets the longhand's second value and a
// colour.
func TestALateListComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	for name, values := range listLonghands {
		values = append([]string{"inherit", "initial", "unset", "nope nope", "12px 3", ""}, values...)
		for _, scheme := range []string{"light", "dark"} {
			for _, value := range values {
				parent := "div { color-scheme: " + scheme + "; color: red; " + name + ": " + values[7] + " }"
				sheet := parent + " .p { --l: " + value + "; " + name + ": var(--l) }"
				late := plainStyleUnder(t, sheet, false)
				tokens := plainStyleUnder(t, sheet, true)

				assert.Equal(t, tokens, late, "%s: %s through a variable holding %q", scheme, name, value)
			}
		}
	}
}
