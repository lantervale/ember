package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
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

		return d.BorderBox(holder).H
	}
	line := func() float32 {
		alone := Div(Text("some text"))
		page := usualDocument()
		page.Body().Append(alone)
		page.Layout(size)

		return dom.BorderBoxOf(alone).H
	}()
	assert.Equal(t, 3*line+20, height(), "a block between them")

	between.AddClass("out")
	assert.Equal(t, line+20, height())

	between.RemoveClass("out")
	assert.Equal(t, 3*line+20, height())
}

// TestAPositionedElementBeforeAFloatIsDrawnUnderIt holds a backdrop written before a float
// that is positioned too: the later one is over it.
func TestAPositionedElementBeforeAFloatIsDrawnUnderIt(t *testing.T) {
	const sheet = `
		.holder { position: relative; height: 200px; }
		.backdrop { position: absolute; top: 0; left: 0; width: 100px; height: 100px; }
		.card { position: relative; float: left; width: 100px; height: 50%; }
	`
	card := Div(Class("card"))
	d := usualDocument(sheetText(sheet))
	d.Body().Append(Div(Class("holder"), Div(Class("backdrop")), card, Text("text"), Div()))

	d.Layout(geom.V2(400, 300))

	assert.True(t, d.ElementAt(d.BorderBox(card).Center()) == card, "the card is over the backdrop")
}

func TestAPositionedElementAfterTheLastBreakTakesNoLine(t *testing.T) {
	out := Div(Attr("style", "position: absolute"))
	broken := Div(Text("some text"), element(dom.Br), out)
	plain := Div(Text("some text"))
	d := usualDocument()
	d.Body().Append(plain, broken)

	d.Layout(geom.V2(400, 300))

	assert.Equal(t, d.BorderBox(plain).H, d.BorderBox(broken).H)
	assert.Equal(t, d.BorderBox(broken).Y+d.BorderBox(broken).H, d.BorderBox(out).Y, "it stands under the text")
}

// TestAPositionedElementAfterTheLastBreakIsNoLineToCount holds such an element in what counts
// lines or asks for their baseline, against the same without it.
func TestAPositionedElementAfterTheLastBreakIsNoLineToCount(t *testing.T) {
	for _, style := range []string{
		"display: inline-block",
		"display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow: hidden",
		"text-box-trim: trim-both; text-box-edge: cap alphabetic",
		"columns: 2; height: 60px; column-fill: auto; widows: 3; orphans: 1",
	} {
		page := func(held ...Arg) (*Node, *Node) {
			lines := []Arg{Attr("style", style)}
			for range 4 {
				lines = append(lines, Text("line"), element(dom.Br))
			}
			block := Div(append(lines, held...)...)
			beside := Span(Text("beside"))
			d := usualDocument()
			d.Body().Append(Div(beside, block))
			d.Layout(geom.V2(400, 300))

			return block, beside
		}
		block, beside := page(Div(Attr("style", "position: absolute")))
		want, wantBeside := page()

		assert.Equal(t, dom.BorderBoxOf(want), dom.BorderBoxOf(block), style)
		assert.Equal(t, dom.BorderBoxOf(wantBeside), dom.BorderBoxOf(beside), style)
	}
}

// TestAPositionedElementInALineIsDrawnUnderTheFloatAfterIt has a text start the line, so that
// the float is laid out ahead of the element.
func TestAPositionedElementInALineIsDrawnUnderTheFloatAfterIt(t *testing.T) {
	const sheet = `
		.holder { position: relative; }
		.backdrop { position: absolute; top: 0; left: 0; width: 100px; height: 100px; }
		.card { position: relative; float: left; width: 100px; height: 100px; }
	`
	backdrop, card := Div(Class("backdrop")), Div(Class("card"))
	holder := Div(Class("holder"), Text("text"), backdrop, card)
	d := usualDocument(sheetText(sheet))
	d.Body().Append(holder)
	onTop := func() *Node {
		d.Layout(geom.V2(400, 300))

		return d.ElementAt(d.BorderBox(card).Center())
	}

	assert.True(t, onTop() == card, "the card is after the backdrop")
	holder.Append(backdrop)
	assert.True(t, onTop() == backdrop, "the backdrop is after the card")
}
