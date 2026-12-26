// Text at 13, 16 and 24 px, dark on light and light on dark: the glyphs'
// weight, colour and placement against Chrome's, under a Document zoom
// (EMBER_UI_ZOOM, 1 by default) at which the glyphs' grid is not the
// list's own (decision 0297).
package main

import (
	"fmt"
	"os"
	"strconv"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
html { background-color: #fff; }
body { padding: 8px; }
.case { padding: 6px 10px; width: 300px; height: 48px; }
.dark { background-color: #fff; color: #000; }
.light { background-color: #1e1e1e; color: #fff; }
`

func main() {
	zoom := 1.0
	if z, err := strconv.ParseFloat(os.Getenv("EMBER_UI_ZOOM"), 64); err == nil && z > 0 {
		zoom = z
	}
	d := usual.Document(
		css.Stylesheet(fstest.MapFS{"glyphs.css": {Data: []byte(sheet)}}, "glyphs.css"),
		ui.Zoom(float32(zoom)),
	)
	for _, tone := range []string{"dark", "light"} {
		for _, size := range []int{13, 16, 24} {
			d.Body().Append(html.Div(ui.Class("case", tone), css.Style(fmt.Sprintf("font-size: %dpx", size)),
				ui.Text("Handgloves")))
		}
	}
	pages.Run(d, int(400*zoom), int(320*zoom))
}
