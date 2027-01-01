package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// A base-select's ::before and ::after are laid out inside it, round its
// label, by its own display (WPT's select-grid-before-after).
func TestABaseSelectLaysOutItsBeforeAndAfter(t *testing.T) {
	sheet := sheetText(`select {
	appearance: base-select;
	display: inline-grid;
	width: 200px;
	height: 200px;
	padding: 8px;
	border: none;
	grid-template-rows: 1fr 1fr;
	grid-template-columns: 1fr 1fr;
}

select::before {
	content: 'before';
	grid-row: 1;
	grid-column: 1;
}

select::after {
	content: 'after';
	grid-row: 2;
	grid-column: 2;
}`)
	doc := usualDocument(BrowserSheets(), sheet)

	sel := Select()
	doc.Body().Append(sel)
	doc.Layout(geom.V2(400, 300))

	data := dom.Data(sel)
	require.NotNil(t, data.Before, "a ::before")
	require.NotNil(t, data.After, "an ::after")

	box := doc.BorderBox(sel)
	before := doc.BorderBox(data.Before)
	after := doc.BorderBox(data.After)
	assert.Greater(t, before.W, float32(0), "the ::before has a box")
	assert.True(t, box.Contains(before.Center()), "the ::before inside the select")
	assert.Less(t, before.Center().X, box.Center().X, "in the first column")
	assert.Greater(t, after.Center().X, box.Center().X, "the ::after in the second column")
	assert.Greater(t, after.Center().Y, box.Center().Y, "and the second row")
}
