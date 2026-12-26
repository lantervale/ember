// SVG pictures against Chrome's: as img elements at the size their file
// asks for and at sizes the page gives, and as backgrounds under each
// form of background-size and each repeat, for the three kinds of file:
// one asking for a width and a height, one with a view box alone, which
// has proportions and no size, and one with neither. The pictures are
// svg's own samples (svg/testdata, its README has their licences) and
// bare.svg, ember's own.
package main

import (
	"embed"
	"strings"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
	_ "github.com/lantervale/ember/ui/svg"
)

//go:embed *.svg page.css
var files embed.FS

func main() {
	d := usual.Document(css.Stylesheet(files, "page.css"))
	img := func(src string, args ...ui.Arg) *ui.Node {
		return html.Img(append([]ui.Arg{ui.Attr("src", src)}, args...)...)
	}
	d.Body().Append(html.Div(ui.Class("imgs"),
		img("own-use.svg"), img("feather-settings.svg"), img("material-home.svg", ui.Attr("width", "40")),
		img("feather-settings.svg", css.Style("width: 64px")), img("own-no-viewbox.svg"),
		img("own-no-viewbox.svg", css.Style("width: 90px; height: 40px")),
		img("own-gradients.svg", css.Style("width: 80px")), img("heroicons-solid-cog.svg", ui.Attr("height", "56")),
		img("own-par.svg", css.Style("width: 60px; height: 60px")),
		img("own-strokes.svg", css.Style("width: 110px; height: 60px; object-fit: cover")),
		img("own-gradients.svg", css.Style("width: 60px; height: 90px; object-fit: contain; object-position: left bottom")),
		img("bare.svg", css.Style("width: 120px; height: 70px")), img("bare.svg", ui.Attr("width", "50")),
	))
	grid := html.Div(ui.Class("grid"))
	for _, kind := range []string{"sized", "shaped", "bare"} {
		for _, size := range []string{
			"auto", "length", "one", "high", "percent", "cover", "contain", "over", "tiled", "across", "down",
		} {
			grid.Append(html.Div(ui.Class(strings.Fields(kind + " " + size)...)))
		}
	}
	d.Body().Append(grid, html.Div(ui.Class("fill"), img("own-gradients.svg")))
	pages.Run(d, 860, 640)
}
