package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// outsideTheFlow are what an element may say to leave the flow, or to hold what does: none
// counts on one of display: contents, which has no box.
var outsideTheFlow = []string{ //nolint:gochecknoglobals // a table of the tests
	"position: absolute",
	"position: fixed",
	"position: relative",
	"float: left",
	"transform: rotate(3deg)",
}

func TestTheFirstTextOfABlockIsFoundThroughContents(t *testing.T) {
	const sheet = `
		.letter::first-letter { font-size: 40px; }
		.line::first-line { font-size: 40px; }
		.none { display: contents; }
	`
	widths := func(said string) (float32, float32) {
		d := usualDocument(sheetText(sheet))
		letter := Span(Text("Hello"))
		line := Span(Text("Hello"))
		d.Body().Append(
			Div(Class("letter"), Span(Class("none"), styleText(said), letter)),
			Div(Class("line"), Span(Class("none"), styleText(said), line)),
		)
		d.Layout(geom.V2(400, 300))

		return d.BorderBox(letter).W, d.BorderBox(line).W
	}

	wantLetter, wantLine := widths("")
	for _, said := range outsideTheFlow {
		letter, line := widths(said)

		assert.InDelta(t, wantLetter, letter, 0.01, "the first letter in one of %s", said)
		assert.InDelta(t, wantLine, line, 0.01, "the first line in one of %s", said)
	}
}

func TestAContentsElementHoldsNoPositionedBox(t *testing.T) {
	const sheet = `
		.holder { position: relative; width: 100px; height: 30px; }
		.none { display: contents; }
		.box { position: absolute; left: 10px; top: 3px; width: 20px; height: 5px; }
		.fixed { position: fixed; }
	`
	for _, said := range outsideTheFlow {
		d := usualDocument(sheetText(sheet))
		absolute, fixed := Div(Class("box")), Div(Class("box", "fixed"))
		holder := Div(Class("holder"), Div(Class("none"), styleText(said), absolute, fixed))
		d.Body().Append(holder)
		d.Layout(geom.V2(400, 300))

		assert.Same(t, holder, d.containingBlock(absolute, dom.Data(absolute).Style), said)
		assert.Nil(t, d.containingBlock(fixed, dom.Data(fixed).Style), said)
		assert.Equal(t, geom.V2(d.BorderBox(holder).X, d.BorderBox(holder).Y), d.containerOrigin(absolute), said)
	}
}

// The one place where it does count, asked of Chrome 158 by its pictures: the line under a
// text stops at an element said to leave the flow, though it has no box.
func TestAnUnderlineStopsAtContentsSaidToLeaveTheFlow(t *testing.T) {
	for said, lines := range map[string]int{
		"color: red":              1,
		"position: relative":      1,
		"transform: rotate(3deg)": 1,
		"position: absolute":      0,
		"position: fixed":         0,
		"float: left":             0,
	} {
		d := usualDocument()
		none := Span(styleText("display: contents; "+said), Text("Hello"))
		d.Body().Append(Div(styleText("text-decoration: underline"), none))
		d.Layout(geom.V2(400, 300))

		assert.Len(t, dom.Data(none).Style.Decorations, lines, said)
	}
}
