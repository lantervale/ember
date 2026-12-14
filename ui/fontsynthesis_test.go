package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFontSynthesisSetsItsLonghands(t *testing.T) {
	sheet := "div { font-synthesis: position oblique-only weight }"

	assert.Equal(t, "auto", computedFontPart(t, sheet, "font-synthesis-weight"))
	assert.Equal(t, "oblique-only", computedFontPart(t, sheet, "font-synthesis-style"))
	assert.Equal(t, "none", computedFontPart(t, sheet, "font-synthesis-small-caps"))
	assert.Equal(t, "auto", computedFontPart(t, sheet, "font-synthesis-position"))
	assert.Equal(t, "weight oblique-only position", computedFontPart(t, sheet, "font-synthesis"))
}

func TestFontSynthesisIsWrittenFromItsLonghands(t *testing.T) {
	for sheet, want := range map[string]string{
		"div { }":                      "weight style small-caps position",
		"div { font-synthesis: none }": "none",
		"div { font-synthesis-weight: none; font-synthesis-position: none }": "style small-caps",
		"div { font-synthesis: small-caps; font-synthesis-style: auto }":     "style small-caps",
	} {
		assert.Equal(t, want, computedFontPart(t, sheet, "font-synthesis"), sheet)
	}
}

func TestFontSynthesisRefusesWhatItsGrammarDoesNot(t *testing.T) {
	for _, declared := range []string{"auto", "none weight", "style oblique-only", "weight weight"} {
		sheet := "div { font-synthesis: weight; font-synthesis: " + declared + " }"

		assert.Equal(t, "weight", computedFontPart(t, sheet, "font-synthesis"), declared)
	}
	sheet := "div { font-synthesis-weight: none; font-synthesis-weight: oblique-only }"
	assert.Equal(t, "none", computedFontPart(t, sheet, "font-synthesis-weight"))
}
