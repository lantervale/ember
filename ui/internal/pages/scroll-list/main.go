// A 1,000-row list in a kit.Scroll filling the window, the rows kit's
// BenchmarkScrolling builds (its scroller 400 points high), to scroll for
// paint and GPU measurements, captures and GIFs.
package main

import (
	"fmt"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui/internal/pages"
	"github.com/lantervale/ember/ui/kit"
)

func main() {
	d := usual.Document(kit.Theme())
	css.SetStyle(d.HTML(), "background-color: var(--window-color)")
	col := kit.Column()
	for i := range 1000 {
		col.Append(kit.Row(kit.Label(fmt.Sprintf("tile %d", i)), kit.Button("Edit")))
	}
	d.Body().Append(kit.Scroll(css.Style("height: 600px; background-color: var(--window-color)"), col))
	pages.Run(d, 800, 600)
}
