package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTextEmphasisStyleComputesItsShapeByTheWritingMode(t *testing.T) {
	for declared, want := range map[string]string{
		"filled circle":   "circle",
		"open":            "open circle",
		"triangle filled": "triangle",
		`"*"`:             `"*"`,
		"open open":       "none",
	} {
		sheet := "div { text-emphasis-style: " + declared + " }"

		assert.Equal(t, want, computedFontPart(t, sheet, "text-emphasis-style"), declared)
	}
	vertical := "div { writing-mode: vertical-lr; text-emphasis-style: filled }"

	assert.Equal(t, "sesame", computedFontPart(t, vertical, "text-emphasis-style"))
}

func TestTextEmphasisPositionLeavesRightUnsaid(t *testing.T) {
	for declared, want := range map[string]string{
		"right under": "under",
		"over left":   "over left",
		"auto":        "auto",
		"auto left":   "over",
	} {
		sheet := "div { text-emphasis-position: " + declared + " }"

		assert.Equal(t, want, computedFontPart(t, sheet, "text-emphasis-position"), declared)
	}
}

func TestTextEmphasisSetsAStyleAndAColour(t *testing.T) {
	sheet := "div { color: blue; text-emphasis: red dot }"

	assert.Equal(t, "dot", computedFontPart(t, sheet, "text-emphasis-style"))
	assert.Equal(t, "dot #ff0000", computedFontPart(t, sheet, "text-emphasis"))
	assert.Equal(t, "none #0000ff", computedFontPart(t, "div { color: blue; text-emphasis-color: currentcolor }",
		"text-emphasis"))
}
