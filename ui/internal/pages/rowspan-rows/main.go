// Row backgrounds under cells that span rows, in high contrast: each row
// paints only behind its own cells, a spanning cell keeping its first
// row's colour over its whole box, as Chrome paints rows; with
// border-spacing, the gaps show the table's background.
package main

import (
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
html { background-color: #fff; }
body { padding: 12px; }
table { border-spacing: 0; margin-bottom: 12px; background-color: #3060c0; }
table.gaps { border-spacing: 6px; }
td { width: 60px; height: 24px; padding: 0; }
.black { background-color: #000; }
.white { background-color: #fff; }
.red { background-color: #e02020; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"rows.css": {Data: []byte(sheet)}}, "rows.css"))
	table := func(class string) *ui.Node {
		return html.Table(ui.Class(class), html.Tbody(
			html.Tr(ui.Class("black"), html.Td(ui.Attr("rowspan", "2")), html.Td(), html.Td()),
			html.Tr(ui.Class("white"), html.Td(), html.Td()),
			html.Tr(ui.Class("red"), html.Td(), html.Td(ui.Attr("rowspan", "2")), html.Td()),
			html.Tr(ui.Class("black"), html.Td(), html.Td()),
		))
	}
	d.Body().Append(html.Div(css.Style("display: flex; gap: 16px; align-items: flex-start"), table(""), table("gaps")))
	pages.Run(d, 460, 160)
}
