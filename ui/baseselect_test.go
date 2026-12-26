package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A select of appearance base-select is Chrome's customizable select: the
// page's font and colour, a thin border of its colour, its padding a
// quarter and a half em; a classic select keeps the controls' font.
func TestABaseSelectTakesThePagesFont(t *testing.T) {
	doc := usual.Document(ui.BrowserSheets())
	css.AddSheet(doc, `body {
	font-size: 20px;
	color: rgb(0, 0, 255);
}

.base {
	appearance: base-select;
}`)

	base := html.Select(
		ui.Class("base"),
		html.Option(ui.Text("one")),
	)
	classic := html.Select(html.Option(ui.Text("one")))
	doc.Body().Append(base, classic)
	doc.Layout(geom.V2(400, 300))

	size, _ := css.ComputedValue(doc, base, "font-size")
	color, _ := css.ComputedValue(doc, base, "color")
	border, _ := css.ComputedValue(doc, base, "border-top-width")
	padding, _ := css.ComputedValue(doc, base, "padding-left")
	display, _ := css.ComputedValue(doc, base, "display")
	assert.Equal(t, "20px", size, "the page's font size")
	assert.Equal(t, "#0000ff", color, "the page's colour")
	assert.Equal(t, "1px", border)
	assert.Equal(t, "10px", padding, "half an em")
	assert.Equal(t, "inline-flex", display)

	classicSize, _ := css.ComputedValue(doc, classic, "font-size")
	assert.Equal(t, "13.3333px", classicSize, "a classic select keeps the controls' font")
}
