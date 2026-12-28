// Images that don't load, as Chrome draws them: the icon and alt text,
// cut to a sized box; a silver frame round the icon without alt text;
// nothing for an empty alt; unsized ones as wide as their icon and text;
// alt text spaced and smoothed as its image says.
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
.row { display: flex; gap: 16px; margin-bottom: 12px; align-items: flex-start; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"broken-image.css": {Data: []byte(sheet)}}, "broken-image.css"))
	img := func(style string, attrs ...string) *ui.Node {
		args := []ui.Arg{ui.Attr("src", "missing.png"), css.Style(style)}
		for i := 0; i+1 < len(attrs); i += 2 {
			args = append(args, ui.Attr(attrs[i], attrs[i+1]))
		}
		return html.Img(args...)
	}
	d.Body().Append(
		html.Div(ui.Class("row"),
			img("width: 120px; height: 60px", "alt", "A crypt door"),
			img("width: 40px; height: 20px", "alt", "Short"),
			img("width: 60px; height: 40px"),
			img("", "alt", ""),
		),
		html.Div(ui.Class("row"),
			img("", "alt", "no size given"),
			img(""),
		),
		html.Div(ui.Class("row"),
			img("width: 150px; height: 60px; letter-spacing: 1px; word-spacing: 6px", "alt", "Spaced out words"),
			img("letter-spacing: 2px; word-spacing: 4px", "alt", "two words"),
		),
		html.Div(ui.Class("row"),
			img("width: 150px; height: 40px; -webkit-font-smoothing: antialiased", "alt", "Thin alt text"),
			img("-webkit-font-smoothing: antialiased", "alt", "unsized"),
		),
	)
	pages.Run(d, 420, 280)
}
