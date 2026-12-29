// Icons coloured by rules on their svg elements: fill, stroke, their opacities and stroke-width, by
// attribute, rule and style, from above, with currentcolor, a gradient and one that is missing.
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

//go:embed page.css
var files embed.FS

const (
	shapes  = `<path d="M2 14 L8 2 L14 14 Z"/><circle cx="8" cy="9" r="2" fill="#fff"/>`
	grouped = `<g><rect x="1" y="1" width="6" height="6"/><g stroke="#e80"><rect x="9" y="1" width="6" height="6"/></g></g>
		<rect x="1" y="9" width="14" height="6"/>`
	gradient = `<defs><linearGradient id="sky"><stop offset="0" stop-color="#08f"/><stop offset="1" stop-color="#fd4"/>
		</linearGradient></defs><rect x="1" y="1" width="14" height="14"/>`
)

func main() {
	d := usual.Document(css.Stylesheet(files, "page.css"))
	icon := func(markup, classes string, args ...ui.Arg) *ui.Node {
		return html.Svg(markup, append(args, ui.Attr("viewBox", "0 0 16 16"), ui.Class("icon", classes))...)
	}

	d.Body().Append(
		html.Div(ui.Class("row"),
			icon(shapes, ""),
			icon(shapes, "current"),
			icon(shapes, "current", ui.Attr("fill", "none")),
			icon(shapes, "", ui.Attr("fill", "#0a7")),
			icon(shapes, "current", css.Style("fill: #e80")),
			icon(shapes, "outlined"),
			icon(shapes, "faint"),
		),
		html.Div(ui.Class("row", "from-above"),
			icon(shapes, ""),
			icon(shapes, "", ui.Attr("fill", "none")),
			icon(shapes, "", css.Style("color: #e80")),
			icon(grouped, ""),
			icon(grouped, "outlined"),
			icon(gradient, "sky"),
			icon(gradient, "missing"),
		),
	)
	pages.Run(d, 420, 130)
}
