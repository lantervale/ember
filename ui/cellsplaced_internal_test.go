package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// TestACellLeavesTheWidthAnotherRowGaveIt has the second row of a table stand as one wide
// cell for a while, which has the table laid out another way (spanned) and widens the
// cells of the first.
func TestACellLeavesTheWidthAnotherRowGaveIt(t *testing.T) {
	size := geom.V2(400, 300)
	first, beside := element(dom.Td, Text("a")), element(dom.Td, Text("b"))
	other := element(dom.Tr, element(dom.Td, Text("some words")), element(dom.Td, Text("and more")))
	table := element(dom.Table, element(dom.Tbody, element(dom.Tr, first, beside), other))
	d := usualDocument(sheetText(`
		td { vertical-align: middle; }
		.inline { display: inline-block; }
	`))
	d.Body().Append(table)
	d.Layout(size)
	place, next := d.BorderBox(first), d.BorderBox(beside)

	other.AddClass("inline")
	d.Layout(size)
	require.Greater(t, d.BorderBox(first).W, place.W, "the other row widens it")

	other.RemoveClass("inline")
	d.Layout(size)
	assert.Equal(t, place, d.BorderBox(first))
	assert.Equal(t, next, d.BorderBox(beside))
}
