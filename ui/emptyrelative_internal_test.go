package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestAnEmptyInlineOfPositionRelativeTakesNoRoom holds a tip placed by a span made only to
// place it, before and after the span gets a text: it scrolls with its list either way, and
// the empty span adds no line.
func TestAnEmptyInlineOfPositionRelativeTakesNoRoom(t *testing.T) {
	const sheet = `
		.list { width: 200px; height: 100px; overflow: scroll; }
		.placing { position: relative; }
		.tip { position: absolute; top: 0; left: 0; width: 20px; height: 10px; }
		.block { height: 400px; }
	`
	tip := Div(Class("tip"))
	placing := Span(Class("placing"), tip)
	block := Div(Class("block"))
	list := Div(Class("list"), placing, block)
	d := usualDocument(sheetText(sheet))
	d.Body().Append(list)
	size := geom.V2(300, 300)
	at := func(n *Node) float32 { return n.Box().Y - list.Box().Y }

	d.Layout(size)
	assert.Zero(t, at(tip))
	assert.Zero(t, at(block), "no line for the span")

	d.ScrollBy(list, geom.V2(0, 30))
	d.Layout(size)
	assert.InDelta(t, -30, at(tip), 0)

	text := Span(Text("some text"))
	placing.Append(text)
	d.Layout(size)
	assert.InDelta(t, -30, at(tip), 0, "and with a text in the span")
	assert.Positive(t, at(block)+30, "now it has a line")

	placing.Remove(text)
	d.Layout(size)
	assert.InDelta(t, -30, at(tip), 0)
	assert.InDelta(t, -30, at(block), 0)
}
