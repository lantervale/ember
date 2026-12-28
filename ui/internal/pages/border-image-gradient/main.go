// A gradient as a border image: drawn at the border image area's size,
// then cut in nine as any picture; stretched, rounded, with its middle
// filled, grown by an outset, a radial and a repeating one, and one over
// a border with a radius, which a border image leaves square.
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
body { padding: 12px; display: flex; flex-wrap: wrap; gap: 12px; }
.b { width: 84px; height: 56px; border: 10px solid; }
.stretch { border-image: linear-gradient(#e63946, #1d3557) 10; }
.round { border-image: linear-gradient(to right, #000, #fff) 30% round; }
.fill { border-image: linear-gradient(45deg, #f1c40f, #8e44ad) 10 fill; }
.outset { border-image: linear-gradient(0.6turn, #16a085, #f39c12) 10 / 10px / 6px; }
.radial { border-image: radial-gradient(circle at 30% 40%, #2980b9, #ecf0f1) 25%; }
.repeat { border-image: repeating-linear-gradient(30deg, #333 0 8px, #ddd 8px 16px) 10 repeat; }
.radius { border-radius: 16px; border-image: linear-gradient(#43cea2, #185a9d) 10; }
.thin { border-width: 4px; border-image: conic-gradient(from 20deg, #e63946, #f1c40f, #16a085, #e63946) 4; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	for _, class := range []string{"stretch", "round", "fill", "outset", "radial", "repeat", "radius", "thin"} {
		d.Body().Append(html.Div(ui.Class("b", class)))
	}
	pages.Run(d, 420, 176)
}
