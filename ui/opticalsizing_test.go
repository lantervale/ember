package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFontOpticalSizingIsInheritedAndTheFontShorthandResetsIt(t *testing.T) {
	assert.Equal(t, "auto", computedFontPart(t, "div {}", "font-optical-sizing"))
	assert.Equal(t, "none", computedFontPart(t, "body { font-optical-sizing: none }", "font-optical-sizing"))
	assert.Equal(t, "auto", computedFontPart(t, "div { font-optical-sizing: none; font: 12px serif }",
		"font-optical-sizing"))
	assert.Equal(t, "", computedFontPart(t, "div { font: 12px serif; font-optical-sizing: none }", "font"))
}
