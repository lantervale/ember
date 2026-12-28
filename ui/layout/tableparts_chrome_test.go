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

func TestTablesOfAnyElementsMatchChrome(t *testing.T) {
	const parts = `.t { display: table; } .it { display: inline-table; } .r { display: table-row; }
.c { display: table-cell; padding: 2px 6px; border: 1px solid #000; } .g { display: table-row-group; }
.h { display: table-header-group; } .f { display: table-footer-group; } .cap { display: table-caption; }
.sp { border-spacing: 4px 6px; } .b { display: block; } p { margin: 0; }`
	c := func(text string, args ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class("c"), ui.Text(text)}, args...)...)
	}
	sc := func(text string) *ui.Node { return html.Span(ui.Class("c"), ui.Text(text)) }
	cases := map[string]*ui.Document{
		"a table of divs": styled(parts,
			html.Div(ui.Class("t", "sp"),
				html.Div(ui.Class("cap"), ui.Text("A caption")),
				html.Div(ui.Class("g"),
					html.Div(ui.Class("r"), c("one"), c("two two")),
					html.Div(ui.Class("r"), c("three three three"), c("four"))))),
		"a footer before a header": styled(parts,
			html.Div(ui.Class("t"),
				html.Div(ui.Class("f"), html.Div(ui.Class("r"), c("foot"), c("f"))),
				html.Div(ui.Class("g"), html.Div(ui.Class("r"), c("body"), c("b"))),
				html.Div(ui.Class("h"), html.Div(ui.Class("r"), c("head"), c("h"))))),
		"rows without groups, spans as cells": styled(parts,
			html.Section(ui.Class("t"),
				html.P(ui.Class("r"), html.Span(ui.Class("c"), ui.Text("a span")), html.Span(ui.Class("c"), ui.Text("another"))),
				html.P(ui.Class("r"), html.Span(ui.Class("c"), ui.Text("x")), html.Span(ui.Class("c"), ui.Text("y"))))),
		"cells without a row or a table": styled(parts,
			html.Div(css.Style("width: 300px"),
				html.P(ui.Text("Before.")), c("left"), ui.Text(" "), c("right, a longer one"), html.P(ui.Text("After.")))),
		"rows without a table": styled(parts,
			html.Div(css.Style("width: 300px"),
				html.Div(ui.Class("r"), c("one"), c("two")), html.Div(ui.Class("r"), c("three, longer"), c("four")))),
		"cells in a table without a row": styled(parts, html.Div(ui.Class("t", "sp"), c("one"), c("two"), c("three"))),
		"what is no cell in a row": styled(parts,
			html.Div(ui.Class("t", "sp"),
				html.Div(
					ui.Class("r"),
					c("cell"),
					html.Div(ui.Text("a block")),
					html.Span(ui.Text("a span")),
					ui.Text(" and text "),
					c("cell"),
				),
				html.Div(ui.Class("r"), c("x"), c("y"), c("z")))),
		"what is no row in a table": styled(parts,
			html.Div(ui.Class("t", "sp"),
				html.Div(ui.Class("r"), c("a"), c("b")), html.Div(ui.Text("a block between rows")),
				html.Div(ui.Class("r"), c("c"), c("d")))),
		"a table of text alone": styled(parts,
			html.Div(css.Style("width: 200px"),
				html.Div(ui.Class("t"), css.Style("padding: 4px; border: 2px solid #000"), ui.Text("Just some text in it.")),
				html.Div(ui.Class("t"), css.Style("width: 100%"), ui.Text("As wide as its container.")),
				html.Div(ui.Class("t"), css.Style("margin: 0 auto"), ui.Text("Centred.")))),
		"an inline table in a line": styled(parts,
			html.P(ui.Text("Before "), html.Span(ui.Class("it"), html.Span(ui.Class("r"), html.Span(ui.Class("c"), ui.Text("a")),
				html.Span(ui.Class("c"), ui.Text("b")))), ui.Text(" after."))),
		"a cell shown as a block": styled(parts+` table { border-spacing: 3px; } td { padding: 2px; }`,
			html.Table(html.Tbody(
				html.Tr(html.Td(ui.Text("one")), html.Td(ui.Class("b"), ui.Text("a block")), html.Td(ui.Class("b"), ui.Text("b")),
					html.Td(ui.Text("four"))),
				html.Tr(html.Td(ui.Text("x")), html.Td(ui.Text("y")), html.Td(ui.Text("z")))))),
		"a row shown as a block": styled(parts+` td { padding: 2px; }`,
			html.Table(html.Tbody(
				html.Tr(html.Td(ui.Text("one")), html.Td(ui.Text("two"))),
				html.Tr(ui.Class("b"), html.Td(ui.Text("three")), html.Td(ui.Text("four"))),
				html.Tr(html.Td(ui.Text("five")), html.Td(ui.Text("six")))))),
		"a table shown as a block": styled(parts+` td { padding: 2px; }`,
			html.Table(ui.Class("b"), html.Tbody(html.Tr(html.Td(ui.Text("one")), html.Td(ui.Text("two")))))),
		"a table in a cell of divs": styled(parts,
			html.Div(ui.Class("t"), html.Div(ui.Class("r"), c("outer"),
				html.Div(ui.Class("c"), html.Div(ui.Class("g"), html.Div(ui.Class("r"), c("in"), c("ner"))))))),
		"a sized table and sized cells": styled(parts,
			html.Div(ui.Class("t"), css.Style("width: 300px; height: 80px"),
				html.Div(ui.Class("r"), c("fixed", css.Style("width: 80px")), c("the rest")),
				html.Div(ui.Class("r"), c("x", css.Style("vertical-align: middle")), c("y", css.Style("vertical-align: bottom"))))),
		"floats and absolutes are no parts": styled(parts,
			html.Div(css.Style("width: 300px; position: relative"),
				html.Div(ui.Class("c"), css.Style("float: left"), ui.Text("floated")),
				html.Div(ui.Class("c"), css.Style("position: absolute; right: 0; top: 30px"), ui.Text("absolute")),
				c("a cell"), c("another"))),
		"cells in an inline stand in an inline table": styled(parts,
			html.P(html.Span(ui.Text("Before "), html.Span(ui.Text("a")), ui.Text(" "), html.Span(ui.Class("c"), ui.Text("one")),
				ui.Text(" "), html.Span(ui.Class("c"), ui.Text("two")), ui.Text(" "), html.Span(ui.Text("after")))),
			html.P(html.Span(css.Style("white-space: pre"), ui.Text("kept "), html.Span(ui.Class("c"), ui.Text("cell")),
				ui.Text(" kept")))),
		"rows in an inline": styled(parts,
			html.P(
				ui.Text("Lines "),
				html.Span(html.Span(ui.Class("r"), sc("a"), sc("b")), html.Span(ui.Class("r"), sc("c"), sc("d"))),
				ui.Text(" go on."),
			)),
		"white space alone in a row of pre": styled(parts+` .pre { white-space: pre; }`,
			html.Div(ui.Class("t", "pre"),
				html.Div(ui.Class("r"), ui.Text("\n  "), c("one"), ui.Text("\t "), c("two"), ui.Text("  ")),
				html.Div(ui.Class("r"), ui.Text(" "), html.Span(ui.Text("a")), ui.Text(" "), html.Span(ui.Text("b")), c("three")))),
		"cells in a flex container are items": styled(parts,
			html.Div(css.Style("display: flex; width: 300px; gap: 4px"), c("one"), c("two"), c("three"))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) { uichrome.Match(t, d, geom.V2(640, 400)) })
	}
}

func TestCellBaselinesMatchChrome(t *testing.T) {
	const sheet = `table { border-spacing: 3px; } td { padding: 2px; border: 1px solid #000; vertical-align: baseline; }
.big { font-size: 28px; } .pad { padding-top: 14px; } .box { width: 20px; height: 26px; background: #888; }
.top { vertical-align: top; } .mid { vertical-align: middle; } .bot { vertical-align: bottom; }
.it { display: inline-table; }`
	td := func(text string, class ...string) *ui.Node {
		return html.Td(ui.Class(class...), html.Span(ui.Text(text)))
	}
	cases := map[string]*ui.Document{
		"sizes and padding on one baseline": styled(sheet,
			html.Table(html.Tbody(
				html.Tr(td("small"), td("Big", "big"), td("padded", "pad"),
					html.Td(html.Span(ui.Text("two")), html.Br(), html.Span(ui.Text("lines"))), td("top", "top")),
				html.Tr(td("x"), td("y", "mid"), td("z", "bot"), td("w"), td("v", "big"))))),
		"a cell of a block alone": styled(sheet,
			html.Table(html.Tbody(html.Tr(td("text"), html.Td(html.Div(ui.Class("box"))), td("Big", "big"))))),
		"an empty cell": styled(sheet, html.Table(html.Tbody(html.Tr(td("text"), html.Td(), td("Big", "big"))))),
		"an empty cell of its own height": styled(sheet,
			html.Table(html.Tbody(html.Tr(td("text"), html.Td(css.Style("height: 48px")), td("more"))),
				html.Tr(html.Td(css.Style("height: 40px")), html.Td(css.Style("height: 30px"))))),
		"a cell holding blocks": styled(sheet,
			html.Table(html.Tbody(html.Tr(html.Td(html.Div(html.Span(ui.Text("first"))), html.Div(html.Span(ui.Text("second")))),
				td("Big", "big"))))),
		"a cell spanning rows": styled(sheet,
			html.Table(html.Tbody(
				html.Tr(html.Td(ui.Attr("rowspan", "2"), html.Span(ui.Text("spans"))), td("Big", "big"), td("small")),
				html.Tr(td("a"), td("B", "big"))))),
		"a wrapped cell": styled(sheet,
			html.Table(
				css.Style("width: 160px"),
				html.Tbody(html.Tr(td("some words that wrap in their cell"), td("Big", "big"))),
			)),
		"an inline table on its first row's baseline": styled(sheet,
			html.Div(html.Span(ui.Text("Before ")), html.Table(ui.Class("it"), html.Tbody(
				html.Tr(td("one", "pad"), td("two")), html.Tr(td("three"), td("four")))), html.Span(ui.Text(" after.")))),
		"an inline table of middle cells": styled(sheet,
			html.Div(html.Span(ui.Text("Before ")), html.Table(ui.Class("it"), html.Tbody(
				html.Tr(td("one", "mid", "pad"), td("Two", "mid", "big")), html.Tr(td("three"), td("four")))),
				html.Span(ui.Text(" after.")))),
		"an inline table of a block alone": styled(sheet,
			html.Div(
				html.Span(ui.Text("Before ")),
				html.Table(ui.Class("it"), html.Tbody(html.Tr(html.Td(html.Div(ui.Class("box")))))),
				html.Span(ui.Text(" after.")),
			)),
		"an empty inline table": styled(sheet+` .e { width: 30px; height: 20px; }`,
			html.P(html.Span(ui.Text("Before ")), html.Span(ui.Class("it", "e")), html.Span(ui.Text(" after.")))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) { uichrome.Match(t, d, geom.V2(640, 400)) })
	}
}

func TestGeneratedContentInTablePartsMatchesChrome(t *testing.T) {
	const sheet = `td { padding: 2px; }
.row tr::before { content: "no"; } .row tr::after { content: "end"; display: table-cell; }
.body tbody::before { content: "a row of its own"; } .table::before { content: "above"; }
.table::after { content: "below"; display: table-row; }
.cap::before { content: "a caption"; display: table-caption; }`
	grid := func(class string) *ui.Node {
		a, b := html.Tr(), html.Tr()
		a.Append(html.Td(ui.Text("one")), html.Td(ui.Text("two")))
		b.Append(html.Td(ui.Text("three")), html.Td(ui.Text("four")))
		return html.Table(ui.Class(class), html.Tbody(a, b))
	}
	for _, class := range []string{"row", "body", "table", "cap"} {
		t.Run(class, func(t *testing.T) { uichrome.Match(t, styled(sheet, grid(class)), geom.V2(640, 400)) })
	}
}

func TestTableColumnsMatchChrome(t *testing.T) {
	const sheet = `table { border-spacing: 3px 5px; } td { padding: 2px; }
.w { width: 90px; } .pc { width: 40%; } .fixed { table-layout: fixed; width: 300px; }
.t { display: table; } .r { display: table-row; } .c { display: table-cell; padding: 2px; }
.col { display: table-column; } .cg { display: table-column-group; }`
	row := func(cells ...string) *ui.Node {
		tr := html.Tr()
		for _, c := range cells {
			tr.Append(html.Td(ui.Text(c)))
		}
		return tr
	}
	cases := map[string]*ui.Document{
		"columns over their tracks": styled(sheet,
			html.Table(html.Col(), html.Col(ui.Class("w")), html.Col(),
				html.Tbody(row("one", "two", "three"), row("four", "five", "six")))),
		"a column spanning two, in a group": styled(sheet,
			html.Table(
				html.Colgroup(html.Col(ui.Attr("span", "2")), html.Col(ui.Class("w"))),
				html.Colgroup(ui.Attr("span", "2")),
				html.Tbody(row("one", "two", "three", "four", "five"), row("a", "b", "c", "d", "e")),
			)),
		"a group's width is its columns'": styled(sheet,
			html.Table(html.Colgroup(ui.Class("w"), html.Col(), html.Col()), html.Tbody(row("one", "two", "three")))),
		"a percentage column": styled(sheet,
			html.Table(css.Style("width: 400px"), html.Col(ui.Class("pc")), html.Col(), html.Tbody(row("one", "two")))),
		"columns in a fixed table": styled(sheet,
			html.Table(ui.Class("fixed"), html.Col(ui.Class("w")), html.Col(), html.Col(),
				html.Tbody(row("one", "two", "three")))),
		"a column's width attribute": styled(sheet,
			html.Table(
				html.Col(ui.Attr("width", "120")),
				html.Col(ui.Attr("width", "30%")),
				html.Tbody(row("one", "two", "three")),
			)),
		"more columns than cells": styled(sheet,
			html.Table(html.Col(), html.Col(ui.Class("w")), html.Col(ui.Class("w")), html.Tbody(row("one", "two")))),
		"columns of divs": styled(sheet,
			html.Div(ui.Class("t"),
				html.Div(ui.Class("cg"), html.Div(ui.Class("col", "w")), html.Div(ui.Class("col"))),
				html.Div(ui.Class("r"), html.Div(ui.Class("c"), ui.Text("one")), html.Div(ui.Class("c"), ui.Text("two"))))),
		"columns under a caption, a head and a foot": styled(sheet,
			html.Table(html.Caption(ui.Text("A caption")), html.Col(), html.Col(ui.Class("w")),
				html.Thead(row("h", "i")), html.Tbody(row("one", "two")), html.Tfoot(row("f", "g")))),
		"a fixed table's first row with padding and borders": styled(sheet+` .p td { padding: 0 30px; border: 3px solid; }`,
			html.Table(ui.Class("fixed", "p"), html.Tbody(
				html.Tr(
					html.Td(),
					html.Td(ui.Class("w"), ui.Text("sized")),
					html.Td(css.Style("box-sizing: border-box; width: 80px")),
				),
				row("one", "two", "three")))),
		"a fixed table's percentages": styled(sheet+` .p td { padding: 0 25px; }`,
			html.Table(ui.Class("fixed", "p"), css.Style("width: 200px"), html.Col(ui.Class("pc")), html.Col(),
				html.Tbody(html.Tr(html.Td(ui.Text("a")), html.Td(ui.Text("b")), html.Td(css.Style("width: 20%"), ui.Text("c")))))),
		"cells whose max-width holds their width": styled(sheet+` .m { width: 300px; max-width: 100px; }`,
			html.Table(html.Tbody(html.Tr(html.Td(ui.Class("m"), ui.Text("a")), html.Td(ui.Text("b"))))),
			html.Table(css.Style("table-layout: fixed"), html.Tbody(html.Tr(html.Td(ui.Class("m"), ui.Text("a"))))),
			html.Table(ui.Class("fixed"), html.Tbody(html.Tr(html.Td(ui.Class("m"), ui.Text("a")), html.Td(ui.Text("b")))))),
		"a fixed table of sized columns alone": styled(sheet,
			html.Table(ui.Class("fixed"), html.Col(ui.Class("w")), html.Col(css.Style("width: 30px")),
				html.Tbody(row("one", "two")))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) { uichrome.Match(t, d, geom.V2(640, 400)) })
	}
}

func TestTableHeightsMatchChrome(t *testing.T) {
	const sheet = `table { border-spacing: 2px; } td { padding: 2px; } .b { padding: 6px; border: 4px solid; }`
	one := func() *ui.Node { return html.Tbody(html.Tr(html.Td(ui.Text("a")), html.Td(ui.Text("b")))) }
	cases := map[string]*ui.Document{
		"a height is the border box's": styled(sheet, html.Table(ui.Class("b"), css.Style("height: 100px"), one())),
		"captions stand outside the height": styled(sheet,
			html.Table(css.Style("height: 100px"), html.Caption(ui.Text("above")), one(),
				html.Caption(css.Style("caption-side: bottom"), ui.Text("below")))),
		"max-height holds the height": styled(sheet, html.Table(css.Style("height: 200px; max-height: 80px"), one())),
		"min-height is a floor":       styled(sheet, html.Table(css.Style("min-height: 90px"), one())),
		"min-height over height":      styled(sheet, html.Table(css.Style("height: 10px; min-height: 60px"), one())),
		"max-height never shortens the rows": styled(sheet,
			html.Table(css.Style("max-height: 10px"), html.Tbody(html.Tr(html.Td(css.Style("height: 50px"), ui.Text("tall")))))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) { uichrome.Match(t, d, geom.V2(640, 400)) })
	}
}

func TestCollapsedBordersMatchChrome(t *testing.T) {
	const sheet = `table { border-collapse: collapse; } td { padding: 2px; border: 1px solid black; }
.b3 td { border-width: 3px; } .tb { border: 6px solid blue; } .thin { border: 1px solid blue; }
.wide { border: 5px solid red; } .none { border-style: none; } .hidden { border-style: hidden; }
.dashed { border: 3px dashed green; } .double { border: 4px double green; } .rb { border: 7px solid green; }
.pad { padding: 10px; border-spacing: 9px; } .w { width: 300px; } .h { height: 120px; }
.odd td { border-width: 1px 2px 3px 4px; }
.t { display: table; border-collapse: collapse; } .r { display: table-row; }
.c { display: table-cell; border: 3px solid black; padding: 2px; } .rtl { direction: rtl; }
.start { border-inline-start: 9px solid; } .tl { border-left: 2px solid; border-right: 8px solid; }
.cb { box-sizing: content-box; width: 100px; height: 60px; padding: 30px; background: #888; }
.bb { box-sizing: border-box; }`
	row := func(class string, cells ...*ui.Node) *ui.Node {
		tr := html.Tr(ui.Class(class))
		for _, c := range cells {
			tr.Append(c)
		}
		return tr
	}
	td := func(text string, args ...ui.Arg) *ui.Node {
		return html.Td(append([]ui.Arg{ui.Text(text)}, args...)...)
	}
	grid := func(class ...string) *ui.Node {
		return html.Table(ui.Class(class...), html.Tbody(row("", td("one"), td("two"), td("three")),
			row("", td("four"), td("five"), td("six"))))
	}
	cases := map[string]*ui.Document{
		"cells share their borders":   styled(sheet, grid()),
		"wide borders are halved":     styled(sheet, grid("b3")),
		"the table's own border":      styled(sheet, grid("tb")),
		"a table border thinner":      styled(sheet, grid("b3", "thin")),
		"each side its width":         styled(sheet, grid("odd")),
		"padding and spacing are not": styled(sheet, grid("pad", "b3")),
		"in a width and a height":     styled(sheet, grid("w", "h", "b3")),
		"padding, a content-box width and no rows": styled(sheet,
			html.Div(html.Table(ui.Class("cb")), grid("cb", "bb"))),
		"a wide cell wins its edges": styled(sheet,
			html.Table(html.Tbody(row("", td("one"), td("two", ui.Class("wide")), td("three")),
				row("", td("four"), td("five"), td("six"))))),
		"a wide cell at the table's edge": styled(sheet,
			html.Table(html.Tbody(row("", td("one"), td("two"), td("three")),
				row("", td("four", ui.Class("wide")), td("five"), td("six"))))),
		"hidden wins, none loses": styled(sheet,
			html.Table(
				ui.Class("b3"),
				html.Tbody(row("", td("one", ui.Class("hidden")), td("two"), td("three", ui.Class("none"))),
					row("", td("four"), td("five", ui.Class("none")), td("six", ui.Class("hidden")))),
			)),
		"a row's border": styled(sheet,
			html.Table(html.Tbody(row("rb", td("one"), td("two")), row("", td("three"), td("four"))))),
		"a row group's border": styled(sheet,
			html.Table(html.Thead(ui.Class("rb"), row("", td("h"), td("i"))), html.Tbody(row("", td("one"), td("two")),
				row("", td("three"), td("four"))))),
		"a column's border": styled(sheet,
			html.Table(
				html.Colgroup(html.Col(), html.Col(ui.Class("rb"))),
				html.Tbody(row("", td("one"), td("two"), td("three")),
					row("", td("four"), td("five"), td("six"))),
			)),
		"a column group's border": styled(sheet,
			html.Table(html.Colgroup(ui.Class("rb"), html.Col(), html.Col()), html.Colgroup(html.Col()),
				html.Tbody(row("", td("one"), td("two"), td("three")), row("", td("four"), td("five"), td("six"))))),
		"spans": styled(sheet,
			html.Table(ui.Class("b3"), html.Tbody(row("", td("one", ui.Attr("colspan", "2"), ui.Class("wide")), td("three")),
				row("", td("four", ui.Attr("rowspan", "2")), td("five"), td("six", ui.Class("dashed"))),
				row("", td("eight"), td("nine"))))),
		"a caption above": styled(sheet,
			html.Table(ui.Class("tb"), html.Caption(ui.Text("A caption")), html.Tbody(row("", td("one"), td("two"))))),
		"divs": styled(sheet,
			html.Div(ui.Class("t"), html.Div(ui.Class("r"), html.Div(ui.Class("c"), ui.Text("one")),
				html.Div(ui.Class("c"), ui.Text("two"))), html.Div(ui.Class("r"), html.Div(ui.Class("c"), ui.Text("three")),
				html.Div(ui.Class("c"), ui.Text("four"))))),
		"an empty table keeps its border":      styled(sheet, html.Table(ui.Class("tb", "w", "h"))),
		"right to left, each side its width":   styled(sheet, grid("odd", "rtl")),
		"right to left, the table's own sides": styled(sheet, grid("tl", "rtl")),
		"right to left, a cell's start wins": styled(sheet,
			html.Table(
				ui.Class("rtl"),
				html.Tbody(row("", td("one", ui.Class("start")), td("two"), td("three", ui.Class("start"))),
					row("", td("four"), td("five", ui.Class("wide")), td("six"))),
			)),
		"right to left, rows, columns and spans": styled(sheet,
			html.Table(ui.Class("rtl", "b3"), html.Colgroup(html.Col(ui.Class("start")), html.Col(ui.Class("rb"))),
				html.Tbody(row("tl", td("one", ui.Attr("colspan", "2")), td("three")),
					row("", td("four", ui.Attr("rowspan", "2"), ui.Class("odd")), td("five"), td("six", ui.Class("tl"))),
					row("", td("eight"), td("nine"))))),
		"right to left, a row of direction ltr": styled(sheet,
			html.Table(ui.Class("rtl"), html.Tbody(row("", td("one", ui.Class("tl")), td("two", ui.Class("start"))),
				html.Tr(css.Style("direction: ltr"), td("three", ui.Class("start")), td("four"))))),
		"blocks in the cells": styled(sheet,
			html.Table(ui.Class("b3", "tb"), html.Tbody(row("", html.Td(html.Div(css.Style("width: 50px; height: 30px"))),
				html.Td(html.Div(css.Style("width: 20%; height: 10px"))))))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) { uichrome.Match(t, d, geom.V2(640, 400)) })
	}
}

func TestCollapsedRowsAndColumnsMatchChrome(t *testing.T) {
	const sheet = `table { border-spacing: 4px 6px; } td { padding: 2px 6px; border: 1px solid #000; }
.x { visibility: collapse; } .w { width: 300px; }`
	td := func(text string, args ...ui.Arg) *ui.Node {
		return html.Td(append([]ui.Arg{ui.Text(text)}, args...)...)
	}
	grid := func(table ...ui.Arg) *ui.Node {
		return html.Table(append(table,
			html.Tbody(html.Tr(td("one"), td("two two"), td("three")), html.Tr(td("four"), td("five"), td("six")),
				html.Tr(td("seven", ui.Attr("rowspan", "2")), td("eight eight eight", ui.Attr("colspan", "2"))),
				html.Tr(td("x"), td("y"))))...)
	}
	cols := func(classes ...string) *ui.Node {
		g := html.Colgroup()
		for _, c := range classes {
			g.Append(html.Col(ui.Class(c)))
		}
		return g
	}
	cases := map[string]*ui.Document{
		"a column":                   styled(sheet, grid(cols("", "x", ""))),
		"the first and last columns": styled(sheet, grid(cols("x", "", "x"))),
		"a column group": styled(sheet,
			grid(html.Colgroup(html.Col()), html.Colgroup(ui.Class("x"), html.Col(), html.Col()))),
		"a column of a sized table":  styled(sheet, grid(ui.Class("w"), cols("", "x", ""))),
		"a column of a shrunk table": styled(sheet, html.Div(css.Style("float: left"), grid(cols("", "x", "")))),
		"a column of a table in a flex row": styled(sheet, html.Div(css.Style("display: flex; align-items: flex-start"),
			grid(cols("", "x", "")), grid(html.Col(), html.Col(ui.Class("x"))))),
		"a column of a table in a grid": styled(sheet, html.Div(css.Style("display: grid; grid-template-columns: 260px 1fr"),
			grid(cols("", "x", "")), grid(html.Col(), html.Col(ui.Class("x"))))),
		"a column of a table in an auto grid": styled(sheet,
			html.Div(css.Style("display: grid; grid-template-columns: auto auto; justify-content: start"),
				grid(cols("", "x", "")), grid(html.Col(ui.Class("x")), html.Col()))),
		"a column of a table in a narrow centred grid": styled(sheet, html.Div(
			css.Style("display: grid; grid-template-columns: 60px 260px; justify-items: center; gap: 4px"),
			grid(cols("", "x", "")), grid(cols("x", "", "")))),
		"a column of a sized table in a flex row": styled(sheet, html.Div(css.Style("display: flex; align-items: flex-start"),
			grid(ui.Class("w"), cols("", "x", "")), grid(css.Style("width: 150px"), html.Col(), html.Col(ui.Class("x"))))),
		"a column of a growing table in a flex row": styled(sheet, html.Div(css.Style("display: flex; width: 600px"),
			grid(css.Style("flex: 1"), cols("", "x", "")), grid(html.Col(), html.Col(ui.Class("x"))))),
		"a column of a table in a flex column": styled(sheet,
			html.Div(css.Style("display: flex; flex-direction: column; width: 400px"),
				grid(cols("", "x", "")), grid(ui.Class("w"), html.Col(), html.Col(ui.Class("x"))))),
		"rows": styled(sheet,
			html.Table(html.Tbody(html.Tr(ui.Class("x"), td("one"), td("two")), html.Tr(td("three"), td("four")),
				html.Tr(ui.Class("x"), td("five"), td("six")), html.Tr(td("seven"), td("eight")),
				html.Tr(ui.Class("x"), td("nine"), td("ten"))))),
		"a row a cell spans": styled(sheet, html.Table(html.Tbody(
			html.Tr(td("tall", ui.Attr("rowspan", "3")), td("a")), html.Tr(ui.Class("x"), td("b")), html.Tr(td("c"))))),
		"a row group": styled(sheet,
			html.Table(html.Thead(html.Tr(td("head"), td("h"))), html.Tbody(ui.Class("x"), html.Tr(td("one"), td("two"))),
				html.Tbody(html.Tr(td("three"), td("four"))))),
		"a row group of a table in a wrapping flex row": styled(
			`body { display: flex; flex-wrap: wrap; gap: 16px; align-items: flex-start; }
table { border-spacing: 5px; } td { padding: 4px 8px; border: 2px solid; } .x { visibility: collapse; }`,
			html.Div(css.Style("width: 400px; height: 100px")),
			html.Table(html.Thead(html.Tr(td("head"), td("of it"))), html.Tbody(ui.Class("x"), html.Tr(td("gone"), td("too"))),
				html.Tbody(html.Tr(td("body"), td("stays"))))),
		"a row group of tables given their heights": styled(sheet+` .c { margin-bottom: 10px; }`, func() []*ui.Node {
			var boxes []*ui.Node
			for _, style := range []string{"display: flex; align-items: flex-start", "display: flex",
				"display: flex; flex-direction: column", "display: flex; flex-direction: column; height: 200px",
				"display: grid", "display: grid; grid-template-rows: 150px 150px"} {
				boxes = append(
					boxes,
					html.Div(ui.Class("c"), css.Style(style), html.Table(html.Tbody(html.Tr(td("head"), td("of it"))),
						html.Tbody(ui.Class("x"), html.Tr(td("gone"), td("too"))), html.Tbody(html.Tr(td("body"), td("stays")))),
						html.Div(ui.Text("after"))),
				)
			}
			return boxes
		}()...),
		"a framed table's column group and row group": styled(sheet+` .f { border: 3px solid; padding: 5px; }`,
			html.Table(ui.Class("f"), html.Colgroup(html.Col()), html.Colgroup(ui.Class("x"), html.Col(), html.Col()),
				html.Tbody(html.Tr(td("one"), td("two two"), td("three")))),
			html.Table(ui.Class("f"), html.Col(), html.Col(ui.Class("x")), html.Tbody(ui.Class("x"), html.Tr(td("a"), td("b"))),
				html.Tbody(html.Tr(ui.Class("x"), td("a"), td("b")), html.Tr(ui.Class("x"), td("a"), td("b")),
					html.Tr(td("a"), td("b"))))),
		"a row and a column of a sized table": styled(sheet,
			html.Table(ui.Class("w"), css.Style("height: 120px"), cols("", "x"),
				html.Tbody(html.Tr(td("one"), td("two")), html.Tr(ui.Class("x"), td("three"), td("four")),
					html.Tr(td("five"), td("six"))))),
		"a collapsed row group of a block alone": styled(sheet,
			html.Div(css.Style("display: table"),
				html.Div(ui.Class("x"), css.Style("display: table-row-group"), html.Div(ui.Text("a block"))),
				html.Div(css.Style("display: table-row-group"), html.Div(css.Style("display: table-row"),
					html.Div(css.Style("display: table-cell"), ui.Text("one")))))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) { uichrome.Match(t, d, geom.V2(640, 400)) })
	}
}

func TestAPercentageWidthOnACellSpanningColumnsMatchesChrome(t *testing.T) {
	const sheet = `table { border-spacing: 0; width: 400px; margin-bottom: 8px; } td { padding: 0; } .a { width: auto; }
.s { border-spacing: 4px; } .s td { padding: 2px 5px; border: 1px solid; }`
	td := func(text, width string, args ...ui.Arg) *ui.Node {
		args = append(args, ui.Text(text))
		if width != "" {
			args = append(args, css.Style("width: "+width))
		}
		return html.Td(args...)
	}
	span := ui.Attr("colspan", "2")
	d := styled(sheet,
		html.Table(
			html.Tbody(html.Tr(td("aa", "50%", span), td("b", "")), html.Tr(td("c", ""), td("dddd", ""), td("e", ""))),
		),
		html.Table(
			html.Tbody(html.Tr(td("aa", "75%", span), td("b", "10%")), html.Tr(td("c", "20%"), td("dddd", ""), td("e", ""))),
		),
		html.Table(ui.Class("a"), html.Tbody(html.Tr(td("aa", "50%", span), td("a longer cell", "")),
			html.Tr(td("c", ""), td("dd", ""), td("e", "")))),
		html.Table(ui.Class("s"), html.Tbody(html.Tr(td("three wide", "60%", ui.Attr("colspan", "3")), td("x", "")),
			html.Tr(td("a", ""), td("bb", ""), td("ccc", ""), td("d", "")))),
	)
	uichrome.Match(t, d, geom.V2(640, 400))
}
