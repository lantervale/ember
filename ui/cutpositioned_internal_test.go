package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

func TestAPositionedElementAfterTheLastBlockOfAnInlineHasAPlace(t *testing.T) {
	d := usualDocument(sheetText(`.out { position: absolute; width: 30px; height: 10px }`))
	block, placed := Div(Text("a block")), Div(Class("out"))
	d.Body().Append(Span(block, placed))
	d.Layout(geom.V2(400, 300))

	below := d.BorderBox(block).Y + d.BorderBox(block).H
	assert.Equal(t, geom.Rect{X: d.BorderBox(block).X, Y: below, W: 30, H: 10}, d.BorderBox(placed))
}

func TestAPositionedElementMovesWithTheRelativeInlineItIsIn(t *testing.T) {
	const sheet = `
		.near { position: relative; left: 10px; top: 4px; }
		.block { width: 40px; height: 20px; }
		.out { position: absolute; width: 30px; height: 10px; }
		.placed { left: 7px; top: 3px; }
	`
	held := func(placed *Node, holders ...*Node) geom.Rect {
		d := usualDocument(sheetText(sheet))
		in := placed
		for _, holder := range holders {
			holder.Append(Div(Class("block")), in)
			in = holder
		}
		d.Body().Append(in)
		d.Layout(geom.V2(400, 300))

		return d.BorderBox(placed)
	}

	near := func() *Node { return Span(Class("near")) }
	below := held(Div(Class("out")), Span())
	assert.Equal(t, geom.Rect{X: 8, Y: 28, W: 30, H: 10}, below, "no offset")

	moved := held(Div(Class("out")), near())
	assert.Equal(t, geom.Rect{X: 18, Y: 32, W: 30, H: 10}, moved, "one offset")

	twice := held(Div(Class("out")), near(), near())
	assert.Equal(t, geom.Rect{X: 28, Y: 56, W: 30, H: 10}, twice, "one in the other, each after a block")

	placed := held(Div(Class("out", "placed")), near())
	assert.Equal(t, geom.Rect{X: 25, Y: 15, W: 30, H: 10}, placed, "from where the inline element starts")
}

// A see-through or a stacked inline element round a table is round all of it: what a cut
// inline element holds in a cell of the table takes neither again.
func TestAnInlineElementRoundATableFadesItsCellsOnce(t *testing.T) {
	const sheet = `
		.faint { opacity: 0.5; }
		.above { position: relative; z-index: 3; }
		.row { display: table-row; }
		.cell { display: table-cell; }
	`
	for name, cell := range map[string]func(held *Node) *Node{
		"an anonymous cell": func(held *Node) *Node { return held },
		"an element's cell": func(held *Node) *Node { return Div(Class("cell"), held) },
	} {
		block := Div(Text("a block"))
		held := cell(Span(Text("a"), block))
		d := usualDocument(sheetText(sheet))
		d.Body().Append(Span(Class("faint", "above"), Div(Class("row"), held)))
		d.Layout(geom.V2(400, 300))

		placed := d.tree.Of[block]
		for around := range placed.HeldIn() {
			assert.InDelta(t, 1, dom.Data(around).Style.Opacity, 0.001, name)
		}
		assert.False(t, placed.Stacked, name)
	}
}
