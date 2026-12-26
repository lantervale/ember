// A variable font's instances against Chrome's: one file drawn at
// weights from 100 to 900 and widths from 50% to 150%, by font-weight,
// font-stretch and font-variation-settings, at several sizes, and a face
// fixed at 400 made bold as Chrome makes it up. Chrome 156 on Linux
// advances by the varied widths but draws the default outlines, so the
// Linux threshold only bounds that.
package main

import (
	"fmt"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/internal/varfont/varfonttest"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
@font-face { font-family: Weighty; src: url(weighty.ttf); }
@font-face { font-family: Fixed; src: url(weighty.ttf); font-weight: 400; }
html { background-color: #fff; }
body { padding: 8px; font-family: Weighty; color: #000; }
div { white-space: nowrap; }
.fixed { font-family: Fixed; font-weight: 900; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{
		"faces.css":   {Data: []byte(sheet)},
		"weighty.ttf": {Data: varfonttest.Weighty()},
	}, "faces.css"))
	for _, size := range []int{13, 20, 32} {
		row := html.Div(css.Style(fmt.Sprintf("font-size: %dpx", size)))
		for _, w := range []int{100, 400, 650, 900} {
			row.Append(html.Span(css.Style(fmt.Sprintf("font-weight: %d", w)), ui.Text(fmt.Sprintf("Aé%d ", w))))
		}
		d.Body().Append(row)
	}
	for _, s := range []string{"font-stretch: 50%", "font-stretch: 150%",
		`font-variation-settings: "wght" 750, "wdth" 70`} {
		d.Body().Append(html.Div(css.Style("font-size: 22px; "+s), ui.Text("Handgloves AVOH")))
	}
	d.Body().Append(html.Div(ui.Class("fixed"), css.Style("font-size: 22px"), ui.Text("Fixed at 400, made bold")))
	pages.Run(d, 520, 320)
}
