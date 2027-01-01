package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAnIndentedTextThatFitsTakesOneLine gives a text that fits an indent whose room its
// own width does not tell: a percentage, or one on the right.
func TestAnIndentedTextThatFitsTakesOneLine(t *testing.T) {
	for _, style := range []string{
		"text-indent: 25px",
		"text-indent: 10%",
		"text-indent: calc(5% + 5px)",
		"text-indent: 25px; direction: rtl",
		"text-indent: 25px; direction: rtl; display: inline-block",
	} {
		plain := Div(Text("some text here"))
		indented := Div(Attr("style", style), Text("some text here"))
		d := usualDocument()
		d.Body().Append(plain, indented)

		d.Layout(geom.V2(400, 300))

		assert.Equal(t, d.BorderBox(plain).H, d.BorderBox(indented).H, style)
	}
}
