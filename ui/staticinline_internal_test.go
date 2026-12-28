package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAPositionedInlineAmongBlocksFollowsTextAlign is a page changed step by step: an
// absolute inline element among blocks stands where a line of its container would start.
// The places are Chrome's (TestAPositionedInlineAmongBlocksStandsWhereTheTextWouldStart).
func TestAPositionedInlineAmongBlocksFollowsTextAlign(t *testing.T) {
	const sheet = `
		.holder { width: 300px; }
		.block { height: 20px; }
		.out { position: absolute; width: 30px; height: 10px; }
		.centre { text-align: center; }
		.side { float: left; width: 100px; height: 50px; }
	`
	out := Span(Class("out"))
	first := Div(Class("block"))
	holder := Div(Class("holder"), first, out)
	d := usualDocument(sheetText(sheet))
	d.Body().Append(holder)
	place := func() geom.Vec2 {
		d.Layout(geom.V2(400, 300))

		return geom.V2(d.BorderBox(out).X, d.BorderBox(out).Y).Sub(geom.V2(d.BorderBox(holder).X, d.BorderBox(holder).Y))
	}
	assert.Equal(t, geom.V2(0, 20), place())

	holder.AddClass("centre")
	assert.Equal(t, geom.V2(150, 20), place())

	first.AddClass("side")
	assert.Equal(t, geom.V2(200, 0), place(), "in the middle of the room beside the float")

	first.RemoveClass("side")
	holder.SetAttr("style", "text-indent: 40px")
	assert.Equal(t, geom.V2(190, 20), place())

	holder.SetAttr("style", "width: 100.015625px")
	assert.Equal(t, geom.V2(50, 20), place(), "half of 6401 units is 3200")
}
