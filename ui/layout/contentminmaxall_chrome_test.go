//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestContentKeywordMinAndMaxSizesOfEveryBoxLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
.box { background: #ddd; }
.float { float: left; clear: left; }
.inline { display: inline-block; }
.flex { display: flex; }
.grid { display: grid; grid-template-columns: 300px; }
.cb { position: relative; height: 60px; }
.abs { position: absolute; top: 0; left: 0; }
`))
	limits := []string{"width: 20px; min-width: max-content", "max-width: min-content",
		"width: 20px; min-width: calc-size(max-content, size + 10px)", "height: 4px; min-height: max-content",
		"height: 4px; min-height: calc-size(min-content, size + 6px)"}
	for _, s := range limits {
		item := func() *ui.Node { return html.Div(ui.Class("box"), css.Style(s), ui.Text("Two words here")) }
		floated := item()
		floated.Append()
		d.Body().Append(
			html.Div(html.Div(ui.Class("box", "float"), css.Style(s), ui.Text("Two words here"))),
			html.Div(html.Span(ui.Class("box", "inline"), css.Style(s), ui.Text("Two words here"))),
			html.Div(ui.Class("flex"), item()),
			html.Div(
				ui.Class("grid"),
				html.Div(ui.Class("box"), css.Style(s+"; justify-self: start"), ui.Text("Two words here")),
			),
			html.Div(ui.Class("cb"), html.Div(ui.Class("box", "abs"), css.Style(s), ui.Text("Two words here"))),
			html.Div(item()),
		)
	}
	r := uichrome.Match(t, d, geom.V2(800, 1600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
