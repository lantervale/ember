// Faces made up against Chrome's: a family with one regular face drawn
// bold, italic and both at 12, 16, 24 and 40 px, as Chrome makes them
// up, beside the same text with font-synthesis: none, a face scaled by
// size-adjust and one unkerned by font-feature-settings.
package main

import (
	"fmt"
	"testing/fstest"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
@font-face { font-family: Plain; src: url(plain.ttf); }
@font-face { font-family: Scaled; src: url(plain.ttf); size-adjust: 130%; }
@font-face { font-family: Unkerned; src: url(plain.ttf); font-feature-settings: "kern" 0; }
html { background-color: #fff; }
body { padding: 8px; font-family: Plain; color: #000; }
div { white-space: nowrap; }
.b { font-weight: bold; }
.i { font-style: italic; }
.none { font-synthesis: none; }
.scaled { font-family: Scaled; }
.unkerned { font-family: Unkerned; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{
		"faces.css": {Data: []byte(sheet)},
		"plain.ttf": {Data: goregular.TTF},
	}, "faces.css"))
	for _, size := range []int{12, 16, 24, 40} {
		d.Body().Append(html.Div(css.Style(fmt.Sprintf("font-size: %dpx", size)),
			html.Span(ui.Text("Regular ")), html.Span(ui.Class("b"), ui.Text("Bold ")),
			html.Span(ui.Class("i"), ui.Text("Italic ")), html.Span(ui.Class("b", "i"), ui.Text("Both"))))
	}
	d.Body().Append(
		html.Div(ui.Class("b", "i", "none"), css.Style("font-size: 20px"), ui.Text("Neither made up: AVATAR")),
		html.Div(ui.Class("scaled"), css.Style("font-size: 20px"), ui.Text("Scaled by 130%: AVATAR")),
		html.Div(ui.Class("unkerned"), css.Style("font-size: 20px"), ui.Text("Unkerned: AVATAR")),
	)
	pages.Run(d, 520, 300)
}
