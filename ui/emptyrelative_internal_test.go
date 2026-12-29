package ui

import (
	"slices"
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
	at := func(n *Node) float32 { return d.BorderBox(n).Y - d.BorderBox(list).Y }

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

	text.Remove()
	d.Layout(size)
	assert.InDelta(t, -30, at(tip), 0)
	assert.InDelta(t, -30, at(block), 0)
}

// TestAnEmptyInlineOfPositionRelativeIsNoLineToCount holds such an inline where lines are
// counted or give a baseline, against the same without it.
func TestAnEmptyInlineOfPositionRelativeIsNoLineToCount(t *testing.T) {
	nothing := func() []Arg { return nil }
	low := func() []Arg { return []Arg{Div(Attr("style", "height: 9px"))} }
	text := func() []Arg { return []Arg{Div(Text("abc"))} }
	for _, c := range []struct {
		style string
		held  func() []Arg
	}{
		{"display: inline-block; width: 40px; height: 20px", nothing},
		{"display: inline-block; width: 40px", low},
		{"display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 1; overflow: hidden", text},
	} {
		place := func(first ...Arg) (float32, float32) {
			block := Div(Attr("style", c.style))
			for _, arg := range slices.Concat(first, c.held()) {
				arg.Apply(block)
			}
			row := Div(Text("abc"), block, Text("def"))
			d := usualDocument()
			d.Body().Append(row)
			d.Layout(geom.V2(400, 300))

			return d.BorderBox(row).H, d.BorderBox(block).Y
		}
		tip := Div(Attr("style", "position: absolute"))
		placing := Span(Attr("style", "position: relative"), tip)

		height, at := place(placing)
		wantHeight, wantAt := place()

		assert.InDelta(t, wantHeight, height, 0.01, c.style)
		assert.InDelta(t, wantAt, at, 0.01, c.style)
	}
}

// TestATopInPercentMovesAnInlineInABlockWithAHeight moves an inline element by a share of its
// block's height, its text and what it places with it, and not at all where the block has none.
func TestATopInPercentMovesAnInlineInABlockWithAHeight(t *testing.T) {
	tip := Div(Attr("style", "position: absolute; top: 0"))
	inside := Span(Text("text"))
	moved := Span(Attr("style", "position: relative; top: 50%"), inside, tip)
	block := Div(Attr("style", "height: 100px"), moved)
	d := usualDocument()
	d.Body().Append(block)
	place := func() []float32 {
		d.Layout(geom.V2(400, 300))
		y := d.BorderBox(block).Y

		return []float32{d.BorderBox(moved).Y - y, d.BorderBox(inside).Y - y, d.BorderBox(tip).Y - y}
	}

	assert.Equal(t, []float32{50, 50, 50}, place())
	block.SetAttr("style", "")
	assert.Equal(t, []float32{0, 0, 0}, place())
}
