package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/dom"
)

// A select of appearance base-select is Chrome's customizable select: the
// page's font and colour, a thin border of its colour, its padding a
// quarter and a half em; a classic select keeps the controls' font.
func TestABaseSelectTakesThePagesFont(t *testing.T) {
	sheet := CSS(`body {
	font-size: 20px;
	color: rgb(0, 0, 255);
}

.base {
	appearance: base-select;
}`)
	doc := NewDocument(BrowserSheets(), sheet)

	base := Select(
		Class("base"),
		Option(Text("one")),
	)
	classic := Select(Option(Text("one")))
	doc.Body().Append(base, classic)
	doc.Layout(geom.V2(400, 300))

	size, _ := doc.ComputedValue(base, "font-size")
	color, _ := doc.ComputedValue(base, "color")
	border, _ := doc.ComputedValue(base, "border-top-width")
	padding, _ := doc.ComputedValue(base, "padding-left")
	display, _ := doc.ComputedValue(base, "display")
	assert.Equal(t, "20px", size, "the page's font size")
	assert.Equal(t, "#0000ff", color, "the page's colour")
	assert.Equal(t, "1px", border)
	assert.Equal(t, "10px", padding, "half an em")
	assert.Equal(t, "inline-flex", display)

	classicSize, _ := doc.ComputedValue(classic, "font-size")
	assert.Equal(t, "13.333333px", classicSize, "a classic select keeps the controls' font")
}

// A base-select's ::before and ::after are laid out inside it, round its
// label, by its own display (WPT's select-grid-before-after).
func TestABaseSelectLaysOutItsBeforeAndAfter(t *testing.T) {
	sheet := CSS(`select {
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
	doc := NewDocument(BrowserSheets(), sheet)

	sel := Select()
	doc.Body().Append(sel)
	doc.Layout(geom.V2(400, 300))

	data := dom.Data(sel)
	require.NotNil(t, data.Before, "a ::before")
	require.NotNil(t, data.After, "an ::after")

	box := sel.Box()
	before := data.Before.Box()
	after := data.After.Box()
	assert.Greater(t, before.W, float32(0), "the ::before has a box")
	assert.True(t, box.Contains(before.Center()), "the ::before inside the select")
	assert.Less(t, before.Center().X, box.Center().X, "in the first column")
	assert.Greater(t, after.Center().X, box.Center().X, "the ::after in the second column")
	assert.Greater(t, after.Center().Y, box.Center().Y, "and the second row")
}
