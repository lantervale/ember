package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTextIndentTakesHangingAndEachLine(t *testing.T) {
	for declared, want := range map[string]string{
		"10px":                                 "10px",
		"each-line hanging calc(10px + 0.5em)": "18px hanging each-line",
		"20% each-line":                        "20% each-line",
		"hanging hanging 10px":                 "0px",
		"10px 20px":                            "0px",
	} {
		sheet := "div { font-size: 16px; text-indent: " + declared + " }"

		assert.Equal(t, want, computedFontPart(t, sheet, "text-indent"), declared)
	}
}

func TestTextIndentMovesItsLengthWhenBothEndsTakeTheSameKeywords(t *testing.T) {
	same := "@keyframes i { from { text-indent: 0px hanging } to { text-indent: 50px hanging } }\n" +
		"div { animation: i 100s linear -40s }"
	other := "@keyframes j { from { text-indent: 0px each-line } to { text-indent: 50px hanging } }\n" +
		"div { animation: j 100s linear -30s }"

	assert.Equal(t, "20px hanging", computedFontPart(t, same, "text-indent"))
	assert.Equal(t, "0px each-line", computedFontPart(t, other, "text-indent"))
}

func TestTextIndentAddsItsLengthUnderAddComposition(t *testing.T) {
	sheet := "@keyframes a { from { text-indent: 10px hanging } to { text-indent: 30px hanging } }\n" +
		"div { text-indent: 5px hanging; animation: a 100s linear -50s; animation-composition: add }"

	assert.Equal(t, "25px hanging", computedFontPart(t, sheet, "text-indent"))
}
