// Boxes overflowing both ways with scrollbar-color auto, drawn with
// Chrome's classic bars in their gutters: in a light and a dark color
// scheme, at rest and scrolled to their end, one right to left, and boxes
// overflowing one way alone.
package main

import (
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
body { margin: 0; padding: 8px; }
.s { display: inline-block; vertical-align: top; width: 150px; height: 100px; margin: 6px; overflow: auto; }
.s > div { width: 300px; height: 400px; background-color: #d8c8a8; border: 4px solid #6b8f5a; box-sizing: border-box; }
.dark { color-scheme: dark; }
.rtl { direction: rtl; }
.tall > div { width: 100px; }
.wide > div { height: 60px; }
`

const dark = "dark"

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	end := geom.V2(1000, 1000)
	scrolled := map[int]geom.Vec2{1: end, 3: end}
	for i, c := range [][]string{{}, {}, {dark}, {dark}, {"rtl"}, {"tall"}, {"wide"}, {dark, "tall"}} {
		s := html.Div(ui.Class(append([]string{"s"}, c...)...), html.Div())
		d.Body().Append(s)
		if at, ok := scrolled[i]; ok {
			dom.Data(s).SetScroll(at)
		}
	}
	pages.Run(d, 680, 260)
}
