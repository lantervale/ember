package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAPositionedInlineInARightToLeftLineStandsAtItsSide holds an absolute inline element
// before a text, then after it, in a line that starts on the right.
func TestAPositionedInlineInARightToLeftLineStandsAtItsSide(t *testing.T) {
	const sheet = `
		.holder { width: 300px; direction: rtl; }
		.mark { position: absolute; width: 30px; height: 10px; }
	`
	mark, text := Span(Class("mark")), Span(Text("some text"))
	holder := Div(Class("holder"), mark, text)
	d := usualDocument(sheetText(sheet))
	d.Body().Append(holder)
	size := geom.V2(400, 300)

	d.Layout(size)
	start := d.BorderBox(holder).X + d.BorderBox(holder).W
	assert.InDelta(t, start, d.BorderBox(mark).X+d.BorderBox(mark).W, 0.01, "at the start of the line")

	holder.Append(mark)
	d.Layout(size)
	assert.InDelta(t, d.BorderBox(text).X, d.BorderBox(mark).X+d.BorderBox(mark).W, 0.01, "past the text, on its left")
}
