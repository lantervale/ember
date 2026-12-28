package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAPositionedElementStandsBetweenItsNeighbours has one last in an element and one between
// two, in a line that runs from the right.
func TestAPositionedElementStandsBetweenItsNeighbours(t *testing.T) {
	placed := func() Arg { return Span(Attr("style", "position: absolute; width: 5px; height: 5px")) }
	backwards := Attr("style", "direction: rtl; unicode-bidi: bidi-override")

	framed, after := Span(Attr("style", "padding: 0 7px"), placed()), Span(Text("aa"))
	line := Div(framed, after)
	first, second := Span(Text("aa")), Span(backwards, Text("bb"))
	rtl := Div(Attr("style", "direction: rtl; width: 200px"), first, placed(), second)
	d := usualDocument()
	d.Body().Append(line, rtl)

	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, line.Box().X+14, after.Box().X, 0.01, "after the frame of the element before it")
	assert.InDelta(t, rtl.Box().X+200, first.Box().X+first.Box().W, 0.01, "the first text starts at the right")
	assert.InDelta(t, first.Box().X, second.Box().X+second.Box().W, 0.01, "the second goes on from it")
}

// TestAnElementOfNothingButAPositionedOneIsLaidOut has no text to wrap at, in a box so narrow
// that a line breaks wherever it may.
func TestAnElementOfNothingButAPositionedOneIsLaidOut(t *testing.T) {
	placed := Span(Attr("style", "position: absolute; width: 5px; height: 5px"))
	framed := Span(Attr("style", "padding: 0 7px"), Span(Attr("style", "padding: 0 7px")), placed)
	line := Div(Attr("style", "width: 3px"), framed)
	d := usualDocument()
	d.Body().Append(line)

	assert.NotPanics(t, func() { d.Layout(geom.V2(400, 300)) })
	assert.InDelta(t, 28, framed.Box().W, 0.01)
}
