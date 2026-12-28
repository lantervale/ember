package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAPositionedElementTakesNoLineFromTheTextsRoundIt takes an element between two texts
// out of the flow and back, in a container that holds a block too.
func TestAPositionedElementTakesNoLineFromTheTextsRoundIt(t *testing.T) {
	const sheet = `
		.holder { width: 300px; }
		.block { height: 20px; }
		.out { position: absolute; }
	`
	between := Div(Text("x"))
	holder := Div(Class("holder"), Text("some "), between, Text("text"), Div(Class("block")))
	d := usualDocument(sheetText(sheet))
	d.Body().Append(holder)
	size := geom.V2(400, 300)
	height := func() float32 {
		d.Layout(size)

		return holder.Box().H
	}
	line := func() float32 {
		alone := Div(Text("some text"))
		page := usualDocument()
		page.Body().Append(alone)
		page.Layout(size)

		return alone.Box().H
	}()
	assert.Equal(t, 3*line+20, height(), "a block between them")

	between.AddClass("out")
	assert.Equal(t, line+20, height())

	between.RemoveClass("out")
	assert.Equal(t, 3*line+20, height())
}
