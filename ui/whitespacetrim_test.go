package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedWhiteSpace(t *testing.T, sheet, property string) string {
	t.Helper()
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, property)

	return value
}

func TestWhiteSpaceSaysItsLonghandsAsChromeDoes(t *testing.T) {
	for declared, want := range map[string]string{
		"collapse":                      "normal",
		"nowrap preserve":               "pre",
		"wrap preserve-breaks":          "pre-line",
		"nowrap preserve-breaks":        "preserve-breaks nowrap",
		"discard-before collapse wrap":  "discard-before",
		"discard-before preserve":       "preserve discard-before",
		"discard-inner nowrap preserve": "preserve nowrap discard-inner",
		"discard-after discard-before":  "discard-before discard-after",
		"pre":                           "pre",
	} {
		sheet := "div { white-space: " + declared + " }"

		assert.Equal(t, want, computedWhiteSpace(t, sheet, "white-space"), declared)
	}
}

func TestWhiteSpaceSetsItsTrim(t *testing.T) {
	trimmed := "div { white-space: discard-inner discard-before }"
	reset := "div { white-space-trim: discard-after; white-space: pre }"

	assert.Equal(t, "discard-before discard-inner", computedWhiteSpace(t, trimmed, "white-space-trim"))
	assert.Equal(t, "none", computedWhiteSpace(t, reset, "white-space-trim"))
	assert.Equal(t, "none", computedWhiteSpace(t, "div {}", "white-space-trim"))
}

func TestWhiteSpaceRefusesWhatItsGrammarDoesnt(t *testing.T) {
	for _, declared := range []string{
		"balance",
		"normal discard-before",
		"pre-line discard-before",
		"discard-before discard-before",
	} {
		sheet := "div { white-space: pre; white-space: " + declared + " }"

		assert.Equal(t, "pre", computedWhiteSpace(t, sheet, "white-space"), declared)
	}
}
