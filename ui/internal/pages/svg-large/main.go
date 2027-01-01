// Pictures of shapes larger than the window, which are drawn in tiles: an svg element that hangs over two
// sides of it, a background placed out of its corner, and an img cut to a circle.
package main

import (
	"embed"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
	_ "github.com/lantervale/ember/ui/svg"
)

//go:embed page.css rings.svg
var files embed.FS

const waves = `<path d="M0 20C30 0 40 40 100 20V100H0Z" fill="#9cd"/>
<path d="M0 45C30 20 60 70 100 40V100H0Z" fill="#48a" fill-opacity=".7"/>
<path d="M4 4L96 92" stroke="#c30" stroke-width="1.5" stroke-dasharray="4 2"/>`

func main() {
	d := usual.Document(css.Stylesheet(files, "page.css"))
	d.Body().Append(
		html.Svg(waves, ui.Class("waves"), ui.Attr("viewBox", "0 0 100 100")),
		html.Div(ui.Class("placed")),
		html.Div(ui.Class("cut"), html.Img(ui.Attr("src", "rings.svg"))),
	)
	pages.Run(d, 420, 300)
}
