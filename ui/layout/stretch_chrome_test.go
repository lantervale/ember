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

// browsed is a Document of nodes styled by sheet read as a browser's.
func browsed(sheet string, nodes ...*ui.Node) *ui.Document {
	d := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	d.Body().Append(nodes...)
	return d
}

func TestStretchSizesMatchChrome(t *testing.T) {
	const page = `.box { width: 400px; height: 300px; position: relative; border: 1px solid }
.s { width: stretch; margin: 0 10px; padding: 4px; border: 2px solid } .w { width: -webkit-fill-available }
.h { height: stretch; margin: 6px 0 } .wh { height: -webkit-fill-available } .b { box-sizing: border-box }`
	cases := map[string]*ui.Document{
		"an inline block": browsed(page, html.Div(ui.Class("box"),
			html.Span(ui.Class("s"), css.Style("display: inline-block"), ui.Text("one")),
			html.Span(ui.Class("w", "b"), css.Style("display: inline-block; margin-left: 30px"), ui.Text("two")))),
		"a block, a table and a float": browsed(page+` .t { display: table } .f { float: left }`,
			html.Div(ui.Class("box"), html.Div(ui.Class("s"), ui.Text("block")), html.Div(ui.Class("s", "t"), ui.Text("table")),
				html.Div(ui.Class("s", "f"), ui.Text("float")))),
		"a block's height": browsed(page, html.Div(ui.Class("box"), html.Div(ui.Class("h"), ui.Text("tall"))),
			html.Div(ui.Class("box"), html.Div(ui.Class("wh", "b"), css.Style("padding: 5px"), ui.Text("tall")))),
		"an absolutely positioned box": browsed(page+` .a { position: absolute; left: 20px; top: 30px }`,
			html.Div(ui.Class("box"), html.Div(ui.Class("a", "s", "h"), ui.Text("placed")))),
		"a height without a definite containing block": browsed(page,
			html.Div(html.Div(ui.Class("h"), ui.Text("auto")))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

func TestStretchOnItemsAndLimitsMatchesChrome(t *testing.T) {
	const page = `.c { width: 300px; height: 100px; margin-bottom: 4px; border: 1px solid }
.s { margin: 0 10px 0 5px; padding: 3px; border: 2px solid red } table { border-spacing: 0 } td { padding: 0 }`
	c := func(style string, kids ...*ui.Node) *ui.Node {
		args := []ui.Arg{ui.Class("c"), css.Style(style)}
		for _, k := range kids {
			args = append(args, k)
		}
		return html.Div(args...)
	}
	s := func(style, text string) *ui.Node { return html.Div(ui.Class("s"), css.Style(style), ui.Text(text)) }
	plain := func(style, text string) *ui.Node { return html.Div(css.Style(style), ui.Text(text)) }
	long := "aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa aaaa"
	cases := map[string]*ui.Document{
		"a flex item": browsed(page,
			c("display: flex", s("width: stretch", "a"), plain("width: 50px", "b")),
			c("display: flex", s("flex-basis: stretch", "a"), plain("width: 50px", "b")),
			c("display: flex", s("height: stretch", "a"), plain("height: 50px", "b")),
			c("display: flex; align-items: start", s("height: stretch", "a"), plain("height: 50px", "b")),
			c("display: flex; flex-direction: column", s("height: stretch", "a"), plain("height: 20px", "b")),
			c("display: flex; flex-direction: column; align-items: start", s("width: stretch", "a"))),
		"a grid item": browsed(page,
			c("display: grid; grid-template-columns: 100px 150px", s("width: stretch; justify-self: start", "a"),
				s("height: stretch; align-self: start", "b")),
			c("display: grid; grid-template-columns: auto 150px", s("width: stretch", "a"), plain("", "b"))),
		"min and max sizes": browsed(page,
			c("", s("min-width: stretch; width: 10px", "a"), s("max-width: stretch; width: 900px", "b"),
				s("display: inline-block; min-width: stretch", "c")),
			c("", s("float: left; max-width: stretch", long)),
			c("height: 60px", s("min-height: stretch", "a")),
			c("height: 60px", s("max-height: stretch; height: 900px", "a"))),
		"a table cell and a column, as auto": browsed(page,
			html.Table(ui.Class("c"), css.Style("width: 300px"),
				html.Tr(html.Td(ui.Class("s"), css.Style("width: stretch"), ui.Text("a")), html.Td(ui.Text("b")))),
			html.Table(ui.Class("c"), css.Style("width: 300px"),
				html.Colgroup(html.Col(css.Style("width: stretch")), html.Col()),
				html.Tr(html.Td(ui.Text("a")), html.Td(ui.Text("b")))),
			html.Table(ui.Class("c"), css.Style("width: 300px; height: 80px"),
				html.Tr(html.Td(ui.Class("s"), css.Style("height: stretch"), ui.Text("a")), html.Td(ui.Text("b"))))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 800))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
