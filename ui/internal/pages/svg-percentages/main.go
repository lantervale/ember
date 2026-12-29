// Pictures of shapes with neither a view box nor a size of their own, drawn
// in percentages: of the room they are shown in, however that is given. As
// svg elements sized by their attributes, a class, their style, a percentage
// and nothing, and as a file in an img and a background.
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

//go:embed percent.svg page.css
var files embed.FS

const shapes = `<rect width="100%" height="100%" fill="#26c"/>
	<rect x="25%" y="25%" width="50%" height="50%" fill="#fd4"/>
	<circle cx="50%" cy="50%" r="6" fill="#d22"/>
	<line x1="0" y1="100%" x2="100%" y2="0" stroke="#fff" stroke-width="2%"/>`

func main() {
	d := usual.Document(css.Stylesheet(files, "page.css"))
	svg := func(args ...ui.Arg) *ui.Node { return html.Svg(shapes, args...) }
	width := func(w string) ui.Arg { return ui.Attr("width", w) }
	height := func(h string) ui.Arg { return ui.Attr("height", h) }
	d.Body().Append(
		html.Div(ui.Class("row"),
			svg(width("120"), height("60")),
			svg(ui.Class("sized")),
			svg(css.Style("width: 60px; height: 90px")),
			svg(width("50%"), height("40")),
			svg(width("120"), height("60"), ui.Class("narrow")),
			svg(width("120"), height("60"), css.Style("height: auto")),
		),
		html.Div(ui.Class("row"),
			svg(),
			svg(width("120"), height("60"), ui.Attr("preserveAspectRatio", "none")),
			svg(ui.Attr("viewBox", "0 0 40 20"), width("120"), height("60")),
		),
		html.Div(ui.Class("row"),
			html.Img(ui.Attr("src", "percent.svg"), css.Style("width: 150px; height: 50px")),
			html.Img(ui.Attr("src", "percent.svg")),
			html.Div(ui.Class("behind")),
		),
	)
	pages.Run(d, 880, 460)
}
