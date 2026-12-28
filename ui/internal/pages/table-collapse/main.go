// Tables with rows and columns taken out: empty-cells: hide leaving its
// empty cells undrawn over the layers behind them, the cell holding white
// space with them and the one holding a no-break space drawn; and
// visibility: collapse taking a row, a column and a row group out with
// their room, their cells unpainted; the table round the collapsed column,
// a flex item, keeps its width from before, as Chrome's, while one stretched
// in a grid area narrows by it.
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
body { padding: 12px; display: flex; flex-wrap: wrap; gap: 16px; align-items: flex-start; font-size: 13px; }
table { border-spacing: 5px; background-color: #e4ecf7; }
td { padding: 4px 8px; border: 2px solid #345; background-color: #fde9c8; }
.hide { empty-cells: hide; }
.hide tr.lit { background-color: #7c7; }
.hide col.lit { background-color: #f6c; }
.gone { visibility: collapse; }
col.tint { background-color: #9cf; }
.bare { background-color: transparent; }
.area { display: grid; grid-template-columns: 150px; background-color: #ddd; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"table-collapse.css": {Data: []byte(sheet)}}, "table-collapse.css"))
	td := func(text string, args ...ui.Arg) *ui.Node {
		return html.Td(append([]ui.Arg{ui.Text(text)}, args...)...)
	}
	d.Body().Append(
		html.Table(ui.Class("hide"), html.Colgroup(html.Col(), html.Col(ui.Class("lit")), html.Col()),
			html.Tbody(
				html.Tr(td("one"), html.Td(), td("three")),
				html.Tr(ui.Class("lit"), html.Td(), td(" "), td(" ")),
				html.Tr(td("seven"), td("eight"), html.Td(html.Span())))),
		html.Table(ui.Class("bare"), html.Colgroup(html.Col(), html.Col(ui.Class("gone")), html.Col(ui.Class("tint"))),
			html.Tbody(
				html.Tr(td("one"), td("two"), td("three")),
				html.Tr(ui.Class("gone"), td("four"), td("five"), td("six")),
				html.Tr(td("seven", ui.Attr("rowspan", "2")), td("eight", ui.Attr("colspan", "2"))),
				html.Tr(td("ten"), td("eleven")))),
		html.Table(html.Thead(html.Tr(td("head"), td("of it"))), html.Tbody(ui.Class("gone"), html.Tr(td("gone"), td("too"))),
			html.Tbody(html.Tr(td("body"), td("stays")))),
		html.Div(ui.Class("area"), html.Table(html.Col(), html.Col(ui.Class("gone")), html.Col(ui.Class("tint")),
			html.Tbody(html.Tr(td("a"), td("b"), td("c")), html.Tr(td("d", ui.Attr("colspan", "2")), td("e"))))),
	)
	pages.Run(d, 520, 240)
}
