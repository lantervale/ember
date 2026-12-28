package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAnInlinePlacesFromTheRightInARightToLeftBlock has a word before the inline element: the
// space after its own word stands at the other end of the line, and is no part of its box.
func TestAnInlinePlacesFromTheRightInARightToLeftBlock(t *testing.T) {
	tip := Div(Attr("style", "position: absolute; inset: 0"))
	word := Span(Text("aa"))
	placing := Span(Attr("style", "position: relative"), word, Text(" "), tip)
	page := Div(Attr("style", "width: 200px; direction: rtl"), Text("xx "), placing)
	d := usualDocument()
	d.Body().Append(page)

	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, word.Box().X, tip.Box().X, 0.01)
	assert.InDelta(t, word.Box().W, tip.Box().W, 0.01)
	assert.InDelta(t, page.Box().X+200, tip.Box().X+tip.Box().W, 0.01)
}
