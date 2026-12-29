// Pictures drawn from what an svg holds in the page's tree, as a web page has it: shapes, a
// text, a group and a clip path of its own, icons that use the symbols of a sheet that shows
// nowhere, and a gradient that another svg has.
package main

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
	_ "github.com/lantervale/ember/ui/svg"
)

const sheet = `
	body { margin: 0; background: #fff; }
	.row { display: flex; gap: 14px; padding: 12px; }
	.symbols { display: none; }
	.blue { color: #26c; }
	.red { color: #c22; }
`

// shape is an element of SVG with attributes given by name then value.
func shape(name string, attributes ...string) *ui.Node {
	n := dom.NewElementNS("http://www.w3.org/2000/svg", name)
	for i := 0; i < len(attributes); i += 2 {
		n.SetAttr(attributes[i], attributes[i+1])
	}

	return n
}

func holding(n *ui.Node, children ...*ui.Node) *ui.Node {
	n.Append(children...)

	return n
}

func icon(class, size string) *ui.Node {
	picture := shape("svg", "width", size, "height", size, "viewBox", "0 0 24 24", "class", class)

	return holding(picture, shape("use", "href", "#home"))
}

func main() {
	home := holding(
		shape("symbol", "id", "home", "viewBox", "0 0 24 24"),
		shape("path", "d", "M3 11 12 3l9 8v10h-6v-6H9v6H3z", "fill", "currentColor"),
	)
	sky := holding(
		shape("linearGradient", "id", "sky", "x2", "1", "y2", "1"),
		shape("stop", "stop-color", "#08f"),
		shape("stop", "offset", "1", "stop-color", "#f80"),
	)
	symbols := holding(shape("svg", "class", "symbols"), home)
	clip := holding(shape("clipPath", "id", "round"), shape("circle", "cx", "60", "cy", "40", "r", "34"))
	drawing := holding(
		shape("svg", "width", "120", "height", "80"),
		sky,
		clip,
		holding(
			shape("g", "clip-path", "url(#round)"),
			shape("rect", "width", "120", "height", "80", "fill", "url(#sky)"),
			shape("rect", "x", "20", "y", "30", "width", "80", "height", "12", "fill", "#fff"),
		),
	)
	borrows := holding(
		shape("svg", "width", "90", "height", "60"),
		shape("ellipse", "cx", "45", "cy", "30", "rx", "42", "ry", "26", "fill", "url(#sky)"),
	)

	d := usual.Document(css.CSS(sheet))
	d.Body().Append(
		symbols,
		html.Div(ui.Class("row"), icon("blue", "24"), icon("red", "48"), icon("", "64")),
		html.Div(ui.Class("row"), drawing, borrows),
	)
	pages.Run(d, 320, 200)
}
