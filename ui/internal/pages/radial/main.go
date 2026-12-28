// Radial gradients: the pixel HUD's two, each size keyword for a circle
// and an ellipse, a centre off the middle, rings of hard stops, and
// explicit sizes: a circle's radius, an ellipse's two, in lengths and
// percentages.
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
.g { width: 88px; height: 56px; background-color: #3a6fd8; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"radial.css": {Data: []byte(sheet)}}, "radial.css"))
	g := func(bg string) *ui.Node { return html.Div(ui.Class("g"), css.Style("background-image: "+bg)) }
	d.Body().Append(
		html.Div(ui.Class("row"),
			g("radial-gradient(#3a2a1e 40%, #120c09)"),
			g("radial-gradient(circle at 50% 50%, transparent 30%, rgba(0,0,0,.55) 85%)"),
			g("radial-gradient(circle closest-side, #f1c40f, #c0392b)"),
			g("radial-gradient(closest-side, #f1c40f, #c0392b)"),
		),
		html.Div(ui.Class("row"),
			g("radial-gradient(circle farthest-side at 30% 40%, #fff, #000)"),
			g("radial-gradient(ellipse closest-corner at 20px 20px, #2a9d8f, #264653)"),
			g("radial-gradient(circle, #e63946 0 20%, #f1faee 20% 40%, #a8dadc 40% 60%, #457b9d 60%)"),
			html.Div(ui.Class("g"),
				css.Style("border-radius: 16px; background-image: radial-gradient(circle at 70% 30%, #fff 0, #e9c46a 30%, "+
					"#9b5f2b 100%)")),
		),
		html.Div(ui.Class("row"),
			g("radial-gradient(20px 40px, #f1c40f, #c0392b)"),
			g("radial-gradient(30px at 70% 30%, #2a9d8f, #264653)"),
			g("radial-gradient(60% 30% at 50% 50%, #fff, #000)"),
			g("radial-gradient(circle 24px at 20px 20px, #e63946 0 50%, #f1faee 50% 75%, #457b9d 75%)"),
		),
	)
	pages.Run(d, 440, 216)
}
