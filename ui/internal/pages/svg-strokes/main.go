// How lines and paths are drawn in svg elements, by the rules of the page: how a line ends and meets
// another, its dashes, what of a path is in it, and what is painted first; said of the svg, of a shape,
// over an attribute, and of what a use shows.
package main

import (
	"embed"
	"slices"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
	_ "github.com/lantervale/ember/ui/svg"
)

//go:embed page.css
var files embed.FS

func shape(name string, attributes ...string) *ui.Node {
	n := dom.NewElementNS("http://www.w3.org/2000/svg", name)
	for pair := range slices.Chunk(attributes, 2) {
		n.SetAttr(pair[0], pair[1])
	}

	return n
}

// drawing has a corner, a star that crosses itself and a line, the last with attributes of its own.
func drawing(class string) *ui.Node {
	picture := shape("svg", "class", "drawing "+class, "viewBox", "0 0 48 48")
	picture.Append(
		shape("path", "class", "corner", "d", "M6 20L14 6L22 20", "fill", "none"),
		shape("path", "class", "star", "d", "M35 4L41 22L26 11H44L29 22Z"),
		shape("path", "class", "line", "d", "M8 36H40", "stroke-linecap", "round", "stroke-dasharray", "6 9"),
	)

	return picture
}

// lent is a drawing that shows a symbol of the sheet.
func lent() *ui.Node {
	picture := shape("svg", "class", "drawing dashed", "viewBox", "0 0 48 48")
	picture.Append(shape("use", "href", "#mark", "width", "48", "height", "48"))

	return picture
}

func sheet() *ui.Node {
	mark := shape("symbol", "id", "mark", "viewBox", "0 0 48 48")
	mark.Append(shape("path", "class", "marked", "d", "M8 8H40V40H8Z", "fill", "none"))
	symbols := shape("svg", "class", "sheet")
	symbols.Append(mark)

	return symbols
}

func main() {
	d := usual.Document(css.Stylesheet(files, "page.css"))
	d.Body().Append(
		sheet(),
		html.Div(ui.Class("row"),
			drawing("plain"), drawing("round"), drawing("square"), drawing("sharp"), drawing("dashed"), drawing("moved"),
		),
		html.Div(ui.Class("row"),
			drawing("parts"), drawing("hollow"), drawing("under"), drawing("ruled"), drawing("solid"), lent(),
		),
	)
	pages.Run(d, 500, 160)
}
