// Boxes at parts of a pixel that are transformed: made larger, smaller, turned, moved, one in
// another, and two whose will-change says they will be. Chrome puts each on a whole pixel first.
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

func box(classes ...string) *ui.Node {
	b := html.Div(ui.Class("box"))
	for _, class := range classes {
		b.AddClass(class)
	}
	b.Append(html.Div(ui.Class("bar")), html.Div(ui.Text("Handgloves")))

	return b
}

func main() {
	d := usual.Document(css.Stylesheet(files, "page.css"))
	for _, place := range []string{"low", "mid", "high"} {
		kinds := []string{"larger", "smaller", "turned", "moved", "scaled", "promised", "promised-moved"}
		for _, kind := range kinds {
			d.Body().Append(box(place, kind))
		}
		outer := box(place, "nested")
		outer.Append(box())
		d.Body().Append(outer)
	}
	pages.Run(d, 1200, 220)
}
