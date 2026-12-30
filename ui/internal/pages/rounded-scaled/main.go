// Rounded borders drawn through a mask, those of a text field, of other widths, styles and
// colours, dashed ones, larger, smaller, stretched and turned: the mask lies on the pixels of
// the screen.
package main

import (
	"embed"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

//go:embed page.css
var files embed.FS

func row(scale string) *ui.Node {
	r := html.Div(ui.Class("row", scale))
	r.Append(html.Input(ui.Type("text"), ui.Class("field")))
	for _, border := range []string{"uneven-sides", "inset", "groove", "dashed", "mixed"} {
		r.Append(html.Div(ui.Class(border)))
	}

	return r
}

func main() {
	d := usual.Document(css.Stylesheet(files, "page.css"))
	for _, scale := range []string{"quarter", "under", "uneven", "turned"} {
		d.Body().Append(row(scale))
	}
	pages.Run(d, 520, 210)
}
