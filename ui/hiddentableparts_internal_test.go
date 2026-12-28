package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// TestALinkInATablePartThatHidesTakesNoFocus hides each part of a table round a link: the
// table makes no box for a hidden part, so none of the old ones may stay.
func TestALinkInATablePartThatHidesTakesNoFocus(t *testing.T) {
	size := geom.V2(400, 300)
	for _, part := range []string{"td", "tr", "tbody", "caption", "table"} {
		link := element(dom.A, Attr("href", "#"), Text("go"))
		cell := element(dom.Td, Div(link))
		row := element(dom.Tr, cell, element(dom.Td, Text("beside")))
		body := element(dom.Tbody, row, element(dom.Tr, element(dom.Td, Text("below"))))
		caption := element(dom.Caption, Text("a table"))
		table := element(dom.Table, caption, body)
		if part == "caption" {
			cell.Children()[0].Remove()
			caption.Append(Div(link))
		}
		d := usualDocument(sheetText(`.none { display: none; }`))
		d.Body().Append(table)
		d.Layout(size)
		d.retarget()
		require.Len(t, d.targets[d.flip], 1, part)
		place := d.BorderBox(link)

		hides := map[string]*Node{
			"td":      cell,
			"tr":      row,
			"tbody":   body,
			"caption": caption,
			"table":   table,
		}[part]
		hides.AddClass("none")
		d.Layout(size)
		d.retarget()
		assert.Empty(t, d.targets[d.flip], part)

		hides.RemoveClass("none")
		d.Layout(size)
		d.retarget()
		assert.Len(t, d.targets[d.flip], 1, part)
		assert.Equal(t, place, d.BorderBox(link), part)
	}
}

// TestATableThatHidStandsAsBefore hides a table, or what holds it, and shows it again.
func TestATableThatHidStandsAsBefore(t *testing.T) {
	size := geom.V2(400, 300)
	held := Div(Text("in a cell"))
	cell := element(dom.Td, held)
	table := element(dom.Table, element(dom.Tbody, element(dom.Tr, cell, element(dom.Td, Text("beside")))))
	outer := Div(table)
	d := usualDocument(sheetText(`.none { display: none; }`))
	d.Body().Append(outer)
	d.Layout(size)
	place, inside := d.BorderBox(cell), d.BorderBox(held)
	require.Positive(t, place.W)

	for _, hides := range []*Node{table, outer} {
		hides.AddClass("none")
		d.Layout(size)
		assert.Equal(t, geom.Rect{}, d.BorderBox(cell))

		hides.RemoveClass("none")
		d.Layout(size)
		assert.Equal(t, place, d.BorderBox(cell))
		assert.Equal(t, inside, d.BorderBox(held))
	}
}
