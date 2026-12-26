//go:build chrome

package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// tableTags are the elements whose presentational attributes Chrome reads under its own
// user-agent sheet: left in ember's, exported as the page's, its rules would win over them.
const tableTags = textTags + "|table|td|th|caption"

func cells(row []ui.Arg, cells ...*ui.Node) *ui.Node {
	tr := html.Tr(row...)
	tr.Append(cells...)
	return html.Tbody(tr)
}

func block(w, h string) *ui.Node {
	return html.Div(css.Style("width: " + w + "; height: " + h + "; background: #888"))
}

func TestPresentationalAttributesLayOutAsInChrome(t *testing.T) {
	field := func() *ui.Node {
		return html.Div(css.Style("display: inline-block; width: 300px; height: 30px; background: #888"))
	}
	search := func(width string) *ui.Node {
		return html.Div(css.Style("width: "+width),
			html.Table(ui.Attr("cellpadding", "0"), ui.Attr("cellspacing", "0"), cells([]ui.Arg{ui.Attr("valign", "top")},
				html.Td(ui.Attr("width", "25%"), ui.Text(" ")),
				html.Td(ui.Attr("align", "center"), ui.Attr("nowrap", ""), field(), html.Br(), ui.Text("two buttons")),
				html.Td(ui.Attr("width", "25%"), ui.Attr("align", "left"), ui.Attr("nowrap", ""), ui.Text("Advanced")))))
	}
	cases := map[string]*ui.Document{
		"a hidden field": page(
			html.Form(html.Input(ui.Type("hidden"), ui.Attr("value", "fr")),
				html.Input(ui.Attr("value", "q"), css.Style("width: 120px")), html.Input(ui.Type("hidden")), ui.Text(" after"))),
		"absolute units": styled(`div { height: 10pt; margin: 2mm 0; background: #888 }
.pt { width: 72pt } .pc { width: 6pc } .in { width: 1.5in } .cm { width: 2.54cm } .mm { width: 30mm } .q { width: 120Q }
p { font-size: 10pt; line-height: 14pt; padding: 0 1pc }`,
			html.Div(ui.Class("pt")), html.Div(ui.Class("pc")), html.Div(ui.Class("in")), html.Div(ui.Class("cm")),
			html.Div(ui.Class("mm")), html.Div(ui.Class("q")), html.P(ui.Text(sentence))),
		"sized cells": page(
			html.Table(ui.Attr("width", "400"), cells(nil,
				html.Td(ui.Attr("width", "100"), ui.Text("a")), html.Td(ui.Text("b")),
				html.Td(ui.Attr("width", "25%"), ui.Attr("height", "40"), ui.Text("c")))),
			html.Table(ui.Attr("width", "80%"), ui.Attr("cellpadding", "6"), ui.Attr("cellspacing", "0"), cells(nil,
				html.Td(ui.Text("padded")), html.Td(ui.Text("cells")))),
			html.Table(ui.Attr("cellspacing", "9"), ui.Attr("height", "60"), cells(nil,
				html.Td(ui.Text("spaced")), html.Td(ui.Text("cells")))),
			html.Div(css.Style("width: 120px"), html.Table(cells(nil,
				html.Td(ui.Attr("nowrap", ""), ui.Text("a cell that does not wrap its text")), html.Td(ui.Text(sentence))))),
		),
		"percentage columns": page(
			search("560px"), search("700px"), search("340px"),
			html.Table(
				cells(nil, html.Td(ui.Attr("width", "20%"), ui.Text("one")), html.Td(ui.Attr("width", "30%"), ui.Text("two"))),
			),
			html.Table(
				cells(nil, html.Td(ui.Attr("width", "60%"), ui.Text("one")), html.Td(ui.Attr("width", "60%"), ui.Text("two")),
					html.Td(ui.Text("three"))),
			),
			html.Table(ui.Attr("width", "500"), cells(nil, html.Td(ui.Attr("width", "30%"), ui.Text("one")),
				html.Td(ui.Attr("width", "120"), ui.Text("two")), html.Td(ui.Text("three")), html.Td(ui.Text("and four")))),
			html.Table(ui.Attr("width", "500"), cells(nil, html.Td(ui.Attr("width", "30%"), ui.Text("one")),
				html.Td(ui.Attr("width", "20%"), ui.Text("two")))),
			html.Table(html.Tbody(
				html.Tr(html.Td(ui.Attr("width", "50%"), ui.Text("one")), html.Td(ui.Text("two"))),
				html.Tr(html.Td(ui.Attr("colspan", "2"), ui.Text("a cell across both columns of the table"))))),
		),
		"aligned blocks": page(
			html.Div(ui.Attr("align", "center"), block("100px", "20px"), ui.Text("centred"),
				html.Table(cells(nil, html.Td(ui.Text("a table")))), html.P(ui.Text("and a paragraph")),
				html.Div(css.Style("margin-left: 30px; width: 50px; height: 10px"))),
			html.Div(ui.Attr("align", "right"), block("100px", "20px"), ui.Text("to the right"),
				html.Table(cells(nil, html.Td(ui.Text("a table"))))),
			html.P(ui.Attr("align", "center"), ui.Text("a paragraph")),
			html.H2(ui.Attr("align", "right"), ui.Text("a heading")),
			html.Table(ui.Attr("width", "100%"), cells(nil,
				html.Td(ui.Attr("align", "center"), block("80px", "20px"), ui.Text("centred")),
				html.Td(ui.Attr("align", "right"), block("80px", "20px"), ui.Text("right")),
				html.Td(block("80px", "20px"), ui.Text("left")))),
			html.Table(ui.Attr("align", "center"), cells(nil, html.Td(ui.Text("a centred table")))),
			html.Center(html.Table(cells(nil, html.Td(ui.Text("in a center")))), block("120px", "20px"), ui.Text("text"),
				html.Div(html.Div(css.Style("width: 60px; height: 10px")))),
		),
		"valign": page(
			html.Table(cells([]ui.Arg{ui.Attr("valign", "top")},
				html.Td(block("40px", "80px")), html.Td(ui.Text("top")), html.Td(ui.Attr("valign", "bottom"), ui.Text("bottom")),
				html.Td(ui.Attr("valign", "middle"), ui.Text("middle")), html.Td(block("20px", "20px")),
				html.Td(ui.Attr("valign", "bottom"), block("20px", "20px")))),
			html.Table(html.Tbody(ui.Attr("valign", "bottom"),
				html.Tr(html.Td(block("40px", "60px")), html.Td(ui.Text("bottom"))),
				html.Tr(ui.Attr("valign", "top"), html.Td(block("40px", "60px")), html.Td(ui.Text("top"))))),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			matchesChromesOwn(t, d, geom.V2(800, 900), tableTags)
			assert.Empty(t, d.Warnings())
		})
	}
}

// hintTags are tableTags and the other elements whose attributes Chrome reads under its
// own sheet.
const hintTags = tableTags + "|thead|tbody|tfoot|tr|col|colgroup|hr|font|img"

func TestTheOldAttributesOfTablesRulesAndPicturesLayOutAsInChrome(t *testing.T) {
	a := ui.Attr
	src := a("src", "tile.png")
	grid := func(args ...ui.Arg) *ui.Node {
		return html.Table(append(args, html.Tbody(
			html.Tr(html.Td(ui.Text("one")), html.Td(ui.Text("two"))),
			html.Tr(html.Td(ui.Text("three")), html.Td(ui.Text("four")))))...)
	}
	cases := map[string]*ui.Document{
		"table borders": aligning("",
			grid(a("border", "1")), grid(a("border", "4"), a("cellspacing", "0")), grid(a("border", "")),
			grid(a("border", "2"), a("bordercolor", "red")), grid(a("rules", "all")),
			grid(a("rules", "rows"), a("border", "3")), grid(a("rules", "cols")), grid(a("frame", "box")),
			grid(a("frame", "hsides"), a("border", "5")), grid(a("border", "5"), a("frame", "vsides")),
			grid(a("frame", "void"), a("rules", "all")),
			html.Table(a("rules", "groups"), html.Colgroup(html.Col()), html.Colgroup(html.Col()),
				html.Thead(html.Tr(html.Td(ui.Text("a")), html.Td(ui.Text("b")))),
				html.Tbody(html.Tr(html.Td(ui.Text("c")), html.Td(ui.Text("d"))))),
		),
		"floated tables and pictures": aligning("",
			html.Div(css.Style("width: 500px"), grid(a("align", "left")), grid(a("align", "right")), ui.Text(sentence),
				html.Br(a("clear", "all")), ui.Text("below both")),
			html.Div(css.Style("width: 500px"), html.Img(src, a("align", "left"), a("hspace", "10"), a("vspace", "5")),
				html.Img(src, a("align", "right"), a("border", "2")), ui.Text(sentence+" "+sentence),
				html.Br(a("clear", "left")), ui.Text("after")),
			html.P(ui.Text("Hxg "), html.Img(src, a("align", "top")), ui.Text(" "), html.Img(src, a("align", "absmiddle")),
				ui.Text(" "), html.Img(src, a("align", "middle")), ui.Text(" "), html.Img(src, a("align", "texttop")),
				ui.Text(" "), html.Img(src, a("align", "absbottom")), ui.Text(" "), html.Img(src, a("align", "bottom")),
				ui.Text(" "), html.Img(src, a("hspace", "5%"))),
		),
		"rules": aligning("",
			html.Hr(a("size", "1")), html.Hr(a("size", "8")), html.Hr(a("noshade", ""), a("size", "3")),
			html.Hr(a("width", "50%")), html.Hr(a("width", "120"), a("align", "left")), html.Hr(a("width", "0")),
			html.Hr(a("width", "120"), a("align", "right")), html.Hr(a("width", "120"), a("align", "center")),
			html.Hr(a("color", "red"), a("size", "5")),
		),
		"font": aligning("",
			html.P(html.Font(a("size", "1"), ui.Text("one ")), html.Font(a("size", "2"), ui.Text("two ")),
				html.Font(a("size", "4"), ui.Text("four ")), html.Font(a("size", "+3"), ui.Text("six ")),
				html.Font(a("size", "7"), ui.Text("seven")), html.Font(a("size", "-1"), ui.Text(" less"))),
			html.P(html.Font(a("face", "Go Mono"), a("color", "green"), ui.Text(sentence))),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			matchesChromesOwn(t, d, geom.V2(800, 900), hintTags)
			assert.Empty(t, d.Warnings())
		})
	}
}
