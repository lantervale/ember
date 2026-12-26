// A closed details whose body an author rule makes a flex row, which
// Chrome doesn't show, beside an open one that shows it.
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
body { margin: 0; padding: 12px; background-color: #f4f4f4; }
.body { display: flex; gap: 6px; padding: 6px; background-color: #3a6ea5; color: #fff; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	body := func(text string) *ui.Node {
		return html.Div(ui.Class("body"), html.Span(ui.Text(text)), html.Span(ui.Text("more")))
	}
	d.Body().Append(
		html.Details(html.Summary(ui.Text("closed")), body("hidden")),
		html.Details(ui.Open(), html.Summary(ui.Text("open")), body("shown")),
	)
	pages.Run(d, 240, 120)
}
