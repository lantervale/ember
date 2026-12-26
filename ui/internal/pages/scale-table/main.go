// A table of 1,000 elements: rows of three cells, as kit's BenchmarkScale builds
// it, for paint and GPU measurements and captures.
package main

import (
	"fmt"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
	"github.com/lantervale/ember/ui/kit"
)

func main() {
	d := usual.Document(kit.Theme())
	body := html.Tbody()
	for i := range 1000 / 4 {
		body.Append(html.Tr(html.Td(ui.Text(fmt.Sprintf("tile %d", i))), html.Td(ui.Text("walls")), html.Td(ui.Text("true"))))
	}
	d.Body().Append(html.Table(css.Style("background-color: var(--window-color); color: var(--light-text)"), body))
	pages.Run(d, 800, 600)
}
