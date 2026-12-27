package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

func TestASpacingThatAddsNothingComputesToOneWord(t *testing.T) {
	t.Parallel()

	for declaration, want := range map[string]string{
		"":                      "0px",
		"word-spacing: normal":  "0px",
		"word-spacing: 0":       "0px",
		"word-spacing: 0em":     "0px",
		"word-spacing: 0%":      "0%",
		"word-spacing: 10px":    "10px",
		"word-spacing: initial": "0px",
		"word-spacing: inherit": "0px",
	} {
		sheet, _ := css.Parse("t.css", "p { "+declaration+" }")
		assert.Equal(t, want, computedUnder(sheet, "word-spacing"), declaration)
	}

	for declaration, want := range map[string]string{
		"":                       "normal",
		"letter-spacing: normal": "normal",
		"letter-spacing: 0px":    "normal",
		"letter-spacing: 0%":     "0%",
		"letter-spacing: -2px":   "-2px",
	} {
		sheet, _ := css.Parse("t.css", "p { "+declaration+" }")
		assert.Equal(t, want, computedUnder(sheet, "letter-spacing"), declaration)
	}
}
