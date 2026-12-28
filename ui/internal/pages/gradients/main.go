// Linear gradients: angles, sides and corners, three stops and more,
// positioned and hard stops, gradients under rounded borders,
// transition hints, in sRGB and in Oklab, on a linear and a radial one,
// and the repeating forms of the three kinds.
package main

import (
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
html { background-color: #fff; }
body { padding: 12px; }
.row { display: flex; gap: 12px; margin-bottom: 12px; }
.g { width: 80px; height: 56px; }
.ring { border: 6px solid #2c2c2c; border-radius: 18px; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"gradients.css": {Data: []byte(sheet)}}, "gradients.css"))
	g := func(class, bg string) *ui.Node {
		return html.Div(ui.Class("g", class), css.Style("background-image: "+bg))
	}
	d.Body().Append(
		html.Div(ui.Class("row"),
			g("", "linear-gradient(#e63946, #1d3557)"),
			g("", "linear-gradient(to right, #000, #fff)"),
			g("", "linear-gradient(45deg, #f1c40f, #8e44ad)"),
			g("", "linear-gradient(0.6turn, #16a085, #f39c12)"),
			g("", "linear-gradient(to bottom left, #2980b9, #ecf0f1)"),
		),
		html.Div(ui.Class("row"),
			g("", "linear-gradient(to right, red, yellow, lime, cyan, blue)"),
			g("", "linear-gradient(to right, #222 20%, #ddd 30%, #c0392b 70%, #fff)"),
			g("", "linear-gradient(to bottom, #3498db 50%, #e67e22 50%)"),
			g("", "linear-gradient(to right, #8e44ad 20px, #27ae60 20px 50px, #f1c40f 50px)"),
			g("", "linear-gradient(120deg, rgba(0,0,0,0) 10%, rgba(41,128,185,0.8) 90%)"),
		),
		html.Div(ui.Class("row"),
			g("ring", "linear-gradient(#ff7e5f, #feb47b)"),
			g("ring", "linear-gradient(to right, #43cea2, #185a9d)"),
			html.Div(
				ui.Class("g"),
				css.Style("border-radius: 22px; background-image: linear-gradient(135deg, #667eea, #764ba2)"),
			),
			html.Div(ui.Class("g"),
				css.Style("border-radius: 10px; background: linear-gradient(to top, #000 0%, #555 40%, #eee 100%)")),
		),
		html.Div(ui.Class("row"),
			g("", "linear-gradient(to right, #e63946, 20%, #1d3557)"),
			g("", "linear-gradient(to right, #000, 80%, #fff)"),
			g("", "linear-gradient(to right in oklab, #f1c40f, 30%, #8e44ad)"),
			g("", "radial-gradient(circle, #16a085, 25%, #f39c12)"),
			g("", "linear-gradient(to bottom, #2980b9 20%, 30%, #ecf0f1 80%)"),
		),
		html.Div(ui.Class("row"),
			g("", "repeating-linear-gradient(#e63946, #1d3557 20px)"),
			g("", "repeating-linear-gradient(30deg, #333 0 8px, #ddd 8px 16px)"),
			g("", "repeating-linear-gradient(to right, #f1c40f 10px, #8e44ad 30px, #f1c40f 50px)"),
			g("", "repeating-radial-gradient(circle at 30% 40%, #16a085 0 5px, #f39c12 5px 12px)"),
			g("", "repeating-conic-gradient(from 20deg, #2980b9 0 30deg, #ecf0f1 30deg 60deg)"),
		),
	)
	pages.Run(d, 520, 376)
}
