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

// A shrink-to-fit box holding a table or a block whose width is
// calc-size() is as wide as the calculation makes it, its basis its own
// min- or max-content width: it measured the child as if its width were
// its basis keyword. From WPT's css/css-values/calc-size/calc-size-table.html,
// where one cell 60px wide makes both bases 60.
func TestAShrinkToFitBoxHoldsABoxAsWideAsItsCalcSizeWidth(t *testing.T) {
	cases := map[string]float32{
		"calc-size(max-content, size)":        60,
		"calc-size(max-content, size * 2)":    120,
		"calc-size(max-content, size + 25px)": 85,
		"calc-size(min-content, size)":        60,
		"calc-size(min-content, size + 25px)": 85,
		"calc-size(max-content, 90px)":        90,
	}
	for width, want := range cases {
		t.Run(width, func(t *testing.T) {
			doc := usual.Document(ui.BrowserSheets(), css.CSS(`.shrink {
	display: inline-block;
}

table {
	border-spacing: 0;
}

td {
	padding: 0;
	width: 60px;
	height: 20px;
}`))
			table := html.Table(
				css.Style("width: "+width),
				html.Tr(html.Td()),
			)
			shrink := html.Div(
				ui.Class("shrink"),
				table,
			)
			doc.Body().Append(shrink)

			doc.Layout(geom.V2(800, 600))

			assert.InDelta(t, want, doc.BorderBox(table).W, 0.01, "the table")
			assert.InDelta(t, want, doc.BorderBox(shrink).W, 0.01, "the box around it")
		})
		t.Run(width+" of a block", func(t *testing.T) {
			doc := usual.Document(ui.BrowserSheets(), css.CSS(`.shrink {
	display: inline-block;
}

.cell {
	display: inline-block;
	width: 60px;
	height: 20px;
}`))
			block := html.Div(
				css.Style("width: "+width),
				html.Span(ui.Class("cell")),
			)
			shrink := html.Div(
				ui.Class("shrink"),
				block,
			)
			doc.Body().Append(shrink)

			doc.Layout(geom.V2(800, 600))

			assert.InDelta(t, want, doc.BorderBox(block).W, 0.01, "the block")
			assert.InDelta(t, want, doc.BorderBox(shrink).W, 0.01, "the box around it")
		})
	}
}
