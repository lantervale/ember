//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

func TestPositionedBoxesInLinesMatchChrome(t *testing.T) {
	const page = `.w { width: 300px; margin-bottom: 20px } .a { position: absolute; width: 10px; height: 10px;
background: #c00 } .r { position: relative; left: 20px; top: 10px; padding: 2px } .i { left: 5px; top: 3px }`
	cases := map[string]*ui.Document{
		"an inline one after the text of its block": styled(page,
			html.Div(ui.Class("w"), ui.Text("some text"), html.Span(ui.Class("a"))),
			html.Div(ui.Class("w"), ui.Text("some text "), html.Span(ui.Class("a")), ui.Text(" more text")),
			html.Div(ui.Class("w"), ui.Text("some text that goes on and on and on and wraps round the box"),
				html.Span(ui.Class("a")))),
		"a block one after the text of its block": styled(page,
			html.Div(ui.Class("w"), ui.Text("some text"), html.Div(ui.Class("a"))),
			html.Div(ui.Class("w"), html.Div(ui.Class("a")), ui.Text("some text"))),
		"in an inline element moved by position relative": styled(page,
			html.Div(ui.Class("w"), ui.Text("before "), html.Span(ui.Class("r"), ui.Text("moved"),
				html.Span(ui.Class("a"), css.Style("left: 0; top: 0")))),
			html.Div(ui.Class("w"), ui.Text("before "), html.Span(ui.Class("r"), ui.Text("moved"),
				html.Span(ui.Class("a"), css.Style("right: 0; bottom: 0")))),
			html.Div(ui.Class("w"), ui.Text("before "), html.Span(ui.Class("r"), ui.Text("moved "),
				html.Span(ui.Class("a")), ui.Text(" after")))),
		"in inline elements moved inside each other": styled(page,
			html.Div(ui.Class("w"), html.Span(ui.Class("r"), ui.Text("outer "), html.Span(ui.Class("r", "i"),
				ui.Text("inner"), html.Span(ui.Class("a"), css.Style("left: 2px; top: 1px"))))),
			html.Div(
				ui.Class("w"),
				html.Span(ui.Class("r"), ui.Text("outer "), html.Span(css.Style("position: relative; top: 4px"),
					ui.Text("inner "), html.Span(ui.Class("a")), ui.Text("tail"))),
			)),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

func TestAnAbsoluteTableKeepsItsOwnSizeBetweenInsetsAsChromes(t *testing.T) {
	d := styled(`.cb { position: relative; height: 300px; } .t { position: absolute; left: 1px; right: 1px; }`,
		html.Div(ui.Class("cb"),
			html.Table(ui.Class("t"), css.Style("top: 0; bottom: 0"), html.Tr(html.Td(ui.Text("x")))),
			html.Div(ui.Class("t"), css.Style("display: table; top: 100px"), ui.Text("x")),
			html.Div(ui.Class("t"), css.Style("display: inline-table; top: 150px; justify-self: stretch"), ui.Text("x")),
			html.Div(ui.Class("t"), css.Style("top: 200px"), ui.Text("a block stretches")),
		))
	r := uichrome.Match(t, d, geom.V2(800, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
