// Selects whose options stand in optgroups, closed: each as wide as its
// options, those of a group counted behind four spaces, never the
// labels, showing the option chosen in a group, the first enabled one
// past a disabled group, or a placeholder. An open list is not compared:
// Chrome on macOS shows it as a native menu no screenshot takes.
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
html { background-color: #ffffff; }
body { padding: 12px; margin: 0; }
.row { display: flex; gap: 12px; align-items: center; margin-bottom: 12px; }
.big { font-size: 20px; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	d.Body().Append(
		html.Div(ui.Class("row"),
			html.Select(html.Option(ui.Text("Fists")),
				html.Optgroup("Blades", html.Option(ui.Text("Sword")), html.Option(ui.Text("Dagger"), ui.Selected()))),
			html.Select(html.Option(ui.Text("Sword")),
				html.Optgroup("A label wider than its options", html.Option(ui.Text("Wand")))),
			html.Select(html.Optgroup("Cursed", ui.Disabled(), html.Option(ui.Text("Skull"))), html.Option(ui.Text("Bow"))),
		),
		html.Div(ui.Class("row"),
			html.Select(ui.Class("big"), html.Optgroup("Magic", html.Option(ui.Text("Wand")), html.Option(ui.Text("Staff")))),
			html.Select(html.Optgroup("Empty"), html.Optgroup("Long", html.Option(ui.Text("Bone flail of the crypt")))),
			html.Select(ui.Placeholder("Pick one"), html.Optgroup("Ranged", html.Option(ui.Text("Bow")))),
		),
	)
	pages.Run(d, 520, 100)
}
