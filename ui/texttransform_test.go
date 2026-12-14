package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTextTransformComputesItsWordsInChromesOrder(t *testing.T) {
	for declared, want := range map[string]string{
		"full-width":                          "full-width",
		"full-size-kana full-width":           "full-width full-size-kana",
		"full-size-kana lowercase full-width": "lowercase full-width full-size-kana",
		"math-auto":                           "math-auto",
		"Uppercase":                           "uppercase",
	} {
		sheet := "div { text-transform: " + declared + " }"

		assert.Equal(t, want, computedFontPart(t, sheet, "text-transform"), declared)
	}
	refused := []string{"math-auto full-width", "uppercase lowercase", "full-width full-width", "none full-width"}
	for _, declared := range refused {
		sheet := "div { text-transform: uppercase; text-transform: " + declared + " }"

		assert.Equal(t, "uppercase", computedFontPart(t, sheet, "text-transform"), declared)
	}
}
