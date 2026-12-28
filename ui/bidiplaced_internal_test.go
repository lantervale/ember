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

	assert.InDelta(t, d.BorderBox(line).X+14, d.BorderBox(after).X, 0.01, "after the frame of the element before it")
	assert.InDelta(t, d.BorderBox(rtl).X+200, d.BorderBox(first).X+d.BorderBox(first).W, 0.01,
		"the first text starts at the right")
	assert.InDelta(t, d.BorderBox(first).X, d.BorderBox(second).X+d.BorderBox(second).W, 0.01,
		"the second goes on from it")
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
	assert.InDelta(t, 28, d.BorderBox(framed).W, 0.01)
}

// TestABadgeDoesNotPartAPictureFromTheEndOfItsLink has a line that the picture still fits in
// and the end of its framed link not: the end stays with the picture all the same.
func TestABadgeDoesNotPartAPictureFromTheEndOfItsLink(t *testing.T) {
	picture := Span(Attr("style", "display: inline-block; width: 25px; height: 12px"))
	badge := Span(Attr("style", "position: absolute; width: 5px; height: 5px"))
	link := Span(Attr("style", "border: solid; border-width: 0 7px 0 3px"), picture, badge)
	line := Div(Attr("style", "width: 30px"), link, Text("aa"))
	d := usualDocument()
	d.Body().Append(line)

	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, 35, d.BorderBox(link).W, 0.01)
	assert.InDelta(t, d.BorderBox(picture).X+25, d.BorderBox(badge).X, 0.01)
}

// TestAFramedLinkGoesToTheNextLineWithItsPicture has a line that the start of the link still
// fits in and its picture not.
func TestAFramedLinkGoesToTheNextLineWithItsPicture(t *testing.T) {
	word := Span(Text("aa"))
	picture := Span(Attr("style", "display: inline-block; width: 25px; height: 12px"))
	link := Span(Attr("style", "border: solid; border-width: 0 7px 0 3px"), picture)
	line := Div(Attr("style", "width: 40px"), word, Text(" "), link)
	d := usualDocument()
	d.Body().Append(line)

	d.Layout(geom.V2(400, 300))

	assert.Greater(t, d.BorderBox(link).Y, d.BorderBox(word).Y, "below the word")
	assert.InDelta(t, d.BorderBox(line).X, d.BorderBox(link).X, 0.01)
	assert.InDelta(t, 35, d.BorderBox(link).W, 0.01, "one box, both borders with the picture")
}
