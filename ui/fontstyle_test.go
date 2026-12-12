package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFontStyleComputesItsObliqueAngleAsChromeWritesIt(t *testing.T) {
	for declared, want := range map[string]string{
		"italic":                      "italic",
		"oblique":                     "oblique",
		"oblique 0deg":                "normal",
		"oblique calc(10deg - 10deg)": "normal",
		"oblique -14deg":              "oblique -14deg",
		"oblique 10grad":              "oblique 9deg",
		"oblique calc(100deg)":        "oblique 90deg",
		"oblique calc(30deg * 2)":     "oblique 60deg",
	} {
		sheet := "div { font-style: " + declared + " }"

		assert.Equal(t, want, computedFontPart(t, sheet, "font-style"), declared)
	}
}

func TestFontStyleRefusesWhatItsGrammarDoesnt(t *testing.T) {
	for _, declared := range []string{"auto", "italic oblique", "oblique 100deg", "oblique 10px"} {
		sheet := "div { font-style: italic; font-style: " + declared + " }"

		assert.Equal(t, "italic", computedFontPart(t, sheet, "font-style"), declared)
	}
}

func TestFontStyleMovesByItsSlantAndItalicFlips(t *testing.T) {
	slanting := "@keyframes s { from { font-style: normal } to { font-style: oblique 10deg } }\n" +
		"div { animation: s 100s linear -30s }"
	backward := "@keyframes b { from { font-style: oblique 20deg } to { font-style: normal } }\n" +
		"div { animation: b 100s linear -50s }"
	italic := "@keyframes i { from { font-style: italic } to { font-style: oblique 10deg } }\n" +
		"div { animation: i 100s linear -30s }"
	added := "@keyframes a { from { font-style: oblique 5deg } to { font-style: oblique 15deg } }\n" +
		"div { font-style: oblique 10deg; animation: a 100s linear -50s; animation-composition: add }"

	assert.Equal(t, "oblique 3deg", computedFontPart(t, slanting, "font-style"))
	assert.Equal(t, "oblique 10deg", computedFontPart(t, backward, "font-style"))
	assert.Equal(t, "italic", computedFontPart(t, italic, "font-style"))
	assert.Equal(t, "oblique 20deg", computedFontPart(t, added, "font-style"))
}
