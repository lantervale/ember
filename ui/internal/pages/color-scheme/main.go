// A page drawn in the dark scheme: the canvas, its text, a link and a
// mark in their system colours, the controls a browser's sheet draws,
// enabled above and disabled below, a card of light-dark() colours and,
// beside it, one that keeps the light scheme.
package main

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
:root { color-scheme: dark; }
body { padding: 12px; margin: 0; }
.row { display: flex; gap: 16px; align-items: center; margin-bottom: 12px; }
.card { width: 120px; height: 40px; border: 4px solid light-dark(#3a6fd8, #f0c040);
  background-color: light-dark(#ffffff, #1e1e2e); }
.light { color-scheme: light; background-color: Canvas; border: 4px solid ButtonBorder; width: 60px; height: 40px; }
`

func controls(off bool) *ui.Node {
	arg := func(args ...ui.Arg) []ui.Arg {
		if off {
			args = append(args, ui.Attr("disabled", ""))
		}
		return args
	}
	return html.Div(ui.Class("row"),
		html.Input(arg(ui.Type("checkbox"), ui.Attr("checked", ""))...),
		html.Input(arg(ui.Type("checkbox"))...),
		html.Input(arg(ui.Type("radio"), ui.Attr("checked", ""))...),
		html.Input(arg(ui.Type("radio"))...),
		html.Input(arg(ui.Type("range"), ui.Value("30"))...),
		html.Input(arg(ui.Type("checkbox"), ui.Attr("switch", ""), ui.Attr("checked", ""))...),
		html.Input(arg(ui.Type("checkbox"), ui.Attr("switch", ""))...),
		html.Input(arg(css.Style("width: 60px"))...),
		html.Button(arg(css.Style("width: 40px; height: 22px"))...),
	)
}

func main() {
	d := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	d.Body().Append(
		html.Div(ui.Class("row"), html.Div(ui.Class("card")), html.Div(ui.Class("light")),
			html.Mark(css.Style("display: inline-block; width: 30px; height: 16px")),
			html.Progress(ui.Value("40"), ui.Attr("max", "100"))),
		controls(false), controls(true),
	)
	pages.Run(d, 560, 160)
}
