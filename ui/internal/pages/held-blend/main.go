// Blend modes and backdrop filters in the blocks an inline element holds: on a colour, each
// by the block itself and by a box in it, in a plain span, where they read the page, then in
// a faint one and in a masked one, where they read nothing outside the span.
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
html { background-color: #ffe08a; }
body { margin: 0; padding: 10px; display: flex; gap: 10px; }
.faint { opacity: 0.5; }
.masked { mask-image: linear-gradient(#000, #000); }
.block { width: 90px; height: 40px; margin-bottom: 10px; }
.box { width: 45px; height: 40px; }
.blends { background-color: #6fc6d8; mix-blend-mode: multiply; }
.filters { backdrop-filter: invert(1); }
`

func column(class string) *ui.Node {
	held := func(kids ...ui.Arg) *ui.Node { return html.Div(html.Span(ui.Class(class), html.Div(kids...))) }

	return html.Div(
		held(ui.Class("block", "blends")),
		held(ui.Class("block"), html.Div(ui.Class("box", "blends"))),
		held(ui.Class("block", "filters")),
		held(ui.Class("block"), html.Div(ui.Class("box", "filters"))),
	)
}

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"held-blend.css": {Data: []byte(sheet)}}, "held-blend.css"))
	d.Body().Append(column("plain"), column("faint"), column("masked"))
	pages.Run(d, 320, 220)
}
