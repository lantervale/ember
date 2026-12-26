//go:build chrome

package css_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestRevertMatchesChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
body { color: rgb(200, 0, 0); font-size: 14px; }
p, h1, ul { display: inline; margin: 0; padding: 0; color: rgb(0, 0, 200); font-weight: 300; }
.back { display: revert; margin: revert; padding-left: revert; color: revert; font-weight: revert; }
h1.back { font-size: 30px; font-size: revert; }
.short { margin: revert; }
.imp { display: revert !important; }
.twice { display: flex; }
.twice.back { display: revert; }
`))
	d.Body().Append(
		html.P(ui.Text("inline")),
		html.P(ui.Class("back"), ui.Text("a paragraph again")),
		html.H1(ui.Class("back"), ui.Text("a heading again")),
		html.Ul(ui.Class("back"), html.Li(ui.Text("a list again"))),
		html.P(ui.Class("short"), ui.Text("margins back through the shorthand")),
		html.Div(ui.Class("imp"), css.Style("display: inline"), ui.Text("important over inline")),
		html.Span(ui.Class("twice", "back"), ui.Text("a span")),
		html.Div(css.Style("color: revert; display: revert"), ui.Text("inline revert")),
	)
	matchChrome(t, d)
}

func TestRevertLayerMatchesChrome(t *testing.T) {
	d := usual.Document(ui.BrowserSheets(), css.CSS(`
@layer base, theme;
@layer base { p { color: rgb(0, 120, 0); margin-top: 7px; } }
@layer theme { p { color: rgb(0, 0, 200); margin-top: 3px; } .up { color: revert-layer; margin-top: revert-layer; } }
.top { color: revert-layer; display: revert-layer; }
p.top { display: inline; }
@layer theme { .deep { padding-left: 9px; } }
.deep { padding-left: revert-layer; }
@layer base { .only { padding-left: revert-layer; } }
`))
	d.Body().Append(
		html.P(ui.Text("the theme's")),
		html.P(ui.Class("up"), ui.Text("the base's")),
		html.P(ui.Class("top"), ui.Text("the theme's, then the browser's display")),
		html.P(ui.Class("deep"), ui.Text("the theme's padding")),
		html.Ul(ui.Class("only"), html.Li(ui.Text("the browser's padding"))),
		html.P(css.Style("color: revert-layer"), ui.Text("an inline revert-layer")),
	)
	matchChrome(t, d)
}
