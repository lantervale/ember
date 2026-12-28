// Faded inline elements holding blocks: a span at half opacity whose
// lines and the bordered block between them fade together, and a faded
// span inside another, its block faded by both; then a faded span that
// holds an absolute box and a float, over a box of a higher z-index than
// the span's. The blocks draw nothing over what they draw, which ui fades
// apart where Chrome fades it whole.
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
body { margin: 0; padding: 10px; font-size: 14px; line-height: 20px; color: #2b2722; }
.f { opacity: 0.5; background-color: #f6dfdf; }
.b { margin: 6px 0; padding: 6px; color: #3c5a8a; border: 3px solid #b0493c; }
.g { opacity: 0.4; }
.r { position: relative; margin-top: 6px; height: 40px; }
.a { position: absolute; left: 120px; top: 0; z-index: 5; width: 60px; height: 30px; background-color: #b0493c; }
.l { float: right; width: 60px; height: 30px; background-color: #3c5a8a; }
.o { position: absolute; left: 150px; top: 10px; z-index: 1; width: 60px; height: 30px; background-color: #6f9a5a; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"inline-opacity.css": {Data: []byte(sheet)}}, "inline-opacity.css"))
	d.Body().Append(
		html.Div(ui.Text("Before "), html.Span(ui.Class("f"), ui.Text("a faded span"),
			html.Div(ui.Class("b"), ui.Text("a block inside it")), ui.Text("and its last line")), ui.Text(" after.")),
		html.Div(html.Span(ui.Class("f"), ui.Text("outer "), html.Span(ui.Class("g"), ui.Text("inner"),
			html.Div(ui.Class("b"), ui.Text("faded twice")), ui.Text("inner end")), ui.Text(" outer end"))),
		html.Div(ui.Class("r"),
			html.Span(ui.Class("f"), ui.Text("holds two"), html.Div(ui.Class("a")), html.Div(ui.Class("l"))),
			html.Div(ui.Class("o"))),
	)
	pages.Run(d, 420, 290)
}
