// Text stretched more along its line than across it, and less: its baseline is on a pixel of the
// screen.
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

func main() {
	d := usual.Document(css.Stylesheet(files, "page.css"))
	for _, stretch := range []string{"flat", "flatter", "flattest", "low", "wide", "narrow", "tall", "taller"} {
		d.Body().Append(html.P(ui.Class(stretch), ui.Text("Handgloves in a stretched box")))
	}
	pages.Run(d, 460, 300)
}
