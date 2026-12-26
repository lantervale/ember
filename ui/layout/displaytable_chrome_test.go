//go:build chrome

package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

func TestDisplayTableOnAnyElementMatchesChrome(t *testing.T) {
	const sheet = `.l { float: left; } .r { float: right; }
.box { width: 60px; height: 50px; background: #888; }
.wide { width: 300px; margin: 0 0 8px; border: 2px solid #000; }
.fix::before, .fix::after { content: ''; display: table; }
.fix::after { clear: both; }
.table { display: table; background: #ccc; }
.inline { display: inline-table; background: #ccc; }`
	cases := map[string]*ui.Document{
		"a clearfix holds the floats": styled(sheet,
			html.Div(ui.Class("wide", "fix"),
				html.Div(ui.Class("l", "box")), html.Div(ui.Class("r", "box"), css.Style("height: 70px"))),
			html.Div(ui.Class("wide", "fix"), html.Div(ui.Class("l", "box")), ui.Text("Beside.")),
			html.Div(ui.Class("wide"), html.Div(ui.Class("l", "box")), html.Div(css.Style("display: flow-root; clear: both"))),
			html.Div(ui.Class("wide"), ui.Text("After.")),
		),
		"a header and a menu of floats, each in a clearfix": styled(sheet+`
.menu li { float: left; list-style: none; line-height: 30px; padding: 0 10px; } .menu { margin: 0; padding: 0; }
.bar { background: #36f; } .banner { overflow: hidden; height: 40px; background: #333; }`,
			html.Div(css.Style("width: 400px"),
				html.Div(ui.Class("fix"), html.Div(ui.Class("l", "box")), html.Div(ui.Class("r", "box"))),
				html.Div(ui.Class("bar"), html.Div(ui.Class("fix"),
					html.Ul(ui.Class("menu"), html.Li(ui.Text("One")), html.Li(ui.Text("Two")), html.Li(ui.Text("Three"))))),
				html.Div(ui.Class("banner"))),
		),
		"shrinks to its content": styled(sheet,
			html.Div(ui.Class("wide"),
				html.Div(ui.Class("table"), ui.Text("Short.")),
				html.Div(ui.Class("table"), ui.Text(sentence+" "+sentence)),
				html.Div(ui.Class("table"), css.Style("margin: 0 auto"), ui.Text("Centred.")),
				html.Div(ui.Class("table"), css.Style("width: 100%"), ui.Text("As wide as said.")),
				html.Div(ui.Class("table"), css.Style("width: 120px; padding: 5px"), ui.Text("Sized by its border.")),
				ui.Text("Text "), html.Span(ui.Class("inline"), ui.Text("an inline table")), ui.Text(" and more.")),
		),
		"holds its floats and stands beside those before": styled(sheet,
			html.Div(ui.Class("wide"),
				html.Div(ui.Class("l", "box"), css.Style("margin-right: 8px")),
				html.Div(ui.Class("table"), css.Style("width: 200px"), html.Div(ui.Class("l", "box"), css.Style("height: 40px")),
					ui.Text("Round its float.")),
				html.Div(ui.Class("table"), html.P(css.Style("margin: 10px 0"), ui.Text("Its margins stay inside.")))),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			assert.Empty(t, d.Warnings())
		})
	}
}
