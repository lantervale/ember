// The controls paint draws marks for, enabled above and disabled below,
// in the user agent's own looks: checkbox, radios, range, switch and
// select, as Chrome greys them.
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
html { background-color: #ffffff; }
body { padding: 12px; margin: 0; }
.row { display: flex; gap: 16px; align-items: center; margin-bottom: 12px; }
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
		html.Select(arg(html.Option(ui.Text("Walls")), html.Option(ui.Text("Floor")))...),
	)
}

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	d.Body().Append(controls(false), controls(true))
	pages.Run(d, 480, 110)
}
