//go:build chrome

package layout_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rows is a paragraph of n one-word lines, broken by newlines: Chrome reports a br that
// follows a column break from its paragraph's first column.
func rows(style string, n int) *ui.Node {
	args := []ui.Arg{css.Style("white-space: pre; " + style)}
	for i := range n {
		if i > 0 {
			args = append(args, ui.Text("\n"))
		}
		args = append(args, html.Span(ui.Text(fmt.Sprint("line ", i+1))))
	}
	return html.P(args...)
}

// tableRows are n rows of one cell each, named by prefix and their number.
func tableRows(prefix string, n int) []ui.Arg {
	out := make([]ui.Arg, n)
	for i := range n {
		out[i] = html.Tr(html.Td(ui.Text(fmt.Sprint(prefix, i+1))))
	}
	return out
}

func prose(n int) string { return strings.TrimSpace(strings.Repeat(sentence+" ", n)) }

func TestColumnsMatchChrome(t *testing.T) {
	const base = `.m { column-count: 2; column-gap: 20px; width: 400px; background: #eee; margin-bottom: 10px; }
p { margin: 0 0 10px; background: #cdf; } .tall { height: 130px; background: #fcc; }
.box { width: 50px; height: 50px; background: #888; }`
	m := func(style string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class("m"), css.Style(style)}, kids...)...)
	}
	cases := map[string]*ui.Document{
		"blocks balanced over two columns": styled(base,
			m("", rows("", 3), rows("", 3), rows("", 5)),
			m("", rows("margin: 10px 0", 3), rows("margin: 10px 0", 3)),
			m("", rows("margin-bottom: 30px", 3), rows("margin: 0", 2)),
			m("", rows("margin: 0", 3), rows("margin: 0 0 40px", 2)),
		),
		"paragraphs break between lines": styled(base,
			m("", rows("", 7)),
			m("", words("", prose(3))),
			m("column-count: 3", words("text-align: justify", prose(4)), words("text-align: right", prose(2))),
			m("padding: 5px; border: 3px solid", rows("padding: 4px; border: 2px solid red", 6)),
			m("", rows("margin: 0", 3), html.Div(css.Style("padding: 10px; border: 1px solid"), rows("margin: 0", 3))),
		),
		"text of the container itself": styled(base,
			m("", ui.Text(prose(3))),
			m("column-count: 3; text-align: center", ui.Text(prose(3))),
		),
		"empty room is cut anywhere": styled(base,
			m("", html.Div(ui.Class("tall"))),
			m("", rows("", 3), html.Div(ui.Class("tall"), css.Style("height: 50px")), rows("", 2)),
			m("column-count: 3", html.Div(ui.Class("tall"), css.Style("height: 100px; padding: 6px; border: 2px solid")),
				rows("margin: 0", 2)),
		),
		"orphans and widows": styled(base+` p { margin: 0; }`,
			m("", rows("", 5)), m("", rows("", 3)), m("", rows("", 2), rows("", 3)),
			m("", rows("", 1), rows("", 4), rows("", 1)),
			m("column-count: 3", rows("", 7)), m("column-count: 3", rows("", 4)),
			m("column-count: 4", rows("", 5)), m("", rows("orphans: 1; widows: 1", 3)),
			m("height: 80px; column-fill: auto", rows("", 1), rows("orphans: 4", 6)),
			m("column-count: 3", rows("orphans: 3; widows: 3", 8)),
		),
		"monolithic boxes and break-inside": styled(base+` p { margin: 0; }`,
			m("", html.Img(css.Style("display: block; width: 50px; height: 70px")), rows("", 2)),
			m("", rows("", 2), html.Div(css.Style("overflow: hidden; height: 70px")), rows("", 1)),
			m("", rows("", 2), rows("break-inside: avoid", 4), rows("", 2)),
			m("", rows("", 2), rows("page-break-inside: avoid", 4), rows("", 2)),
			m("", rows("", 3), html.Div(css.Style("display: inline-block; width: 30px; height: 45px; background: #888")),
				rows("", 2)),
		),
		"forced and avoided breaks": styled(base+` p { margin: 0; }`,
			m("", rows("", 1), rows("break-before: column; margin-top: 10px", 3), rows("", 1)),
			m("column-count: 3", rows("break-after: column", 1), rows("", 4)),
			m("", rows("", 4), rows("break-after: avoid", 1), rows("", 5)),
		),
		"breaks Chrome honours": styled(base+` p { margin: 0; } .f { display: flex; flex-direction: column; }`,
			m("", rows("break-before: column", 2), rows("", 3)),
			m("", rows("", 3), html.Div(rows("break-before: column", 2), rows("", 1))),
			m("", rows("", 3), html.Div(rows("", 2), rows("break-after: column", 1)), rows("", 2)),
			m("", rows("", 4), html.Div(rows("break-before: avoid", 2)), rows("", 3)),
			m("", rows("", 4), html.Div(rows("", 1), rows("break-after: avoid", 1)), rows("", 3)),
			m("", rows("", 2), rows("break-inside: avoid-column", 4), rows("", 2)),
			m("", rows("", 2), rows("break-before: avoid-column", 3), rows("", 4)),
			m("", rows("", 2), rows("break-before: page", 2), rows("", 2)),
			m("", rows("", 2), rows("break-inside: avoid", 9)),
			m("", html.Div(ui.Class("f"), rows("", 2), rows("break-before: column", 2), rows("", 1))),
			m("column-count: 3", rows("", 1), html.Div(css.Style("break-inside: avoid"), rows("", 2),
				rows("break-before: column", 2))),
		),
		"a height, column-fill and columns that overflow": styled(base+` p { margin: 0; }`,
			m("height: 100px", rows("", 6)),
			m("height: 50px", rows("", 7)),
			m("height: 100px; column-fill: auto", rows("", 6)),
			m("column-fill: auto", rows("", 6)),
			m("max-height: 50px", rows("", 7)),
			m("max-height: 50px; column-fill: auto", rows("", 7)),
			m("min-height: 100px", rows("", 6)),
			m("height: 45px; overflow: auto", rows("", 7)),
			m("height: 60px; padding: 4px; border: 2px solid; box-sizing: content-box", rows("", 9)),
		),
		"column-width and the columns shorthand": styled(base+` p { margin: 0; }`,
			m("column-count: auto; column-width: 90px", rows("", 7)),
			m("columns: 3 150px", rows("", 7)),
			m("columns: 3 100px; column-gap: normal", rows("", 7)),
			m("columns: 500px", rows("", 3)),
			m("columns: 2; column-gap: 10%", rows("", 4)),
			m("columns: 2; column-gap: 2em; font-size: 12px", rows("", 4)),
		),
		"a container that shrinks to its columns": styled(base+` p { margin: 0; } .m { width: auto; }`,
			m("display: inline-block", html.P(ui.Text("hello world")), html.P(ui.Text("hello"))),
			html.Div(css.Style("overflow: hidden"),
				m("float: left; columns: 100px", html.P(ui.Text("hello world")), html.P(ui.Text("hello"))),
				m("float: left; clear: left; columns: 2 100px", html.P(ui.Text("hello world")), html.P(ui.Text("hello")))),
			html.Div(css.Style("position: relative; height: 40px"),
				m("position: absolute; column-count: 3", html.P(ui.Text("hello world")), html.P(ui.Text("hello")),
					html.P(ui.Text("you")))),
		),
		"positioned boxes": styled(base+` p { margin: 0; } .m { position: relative; }
.abs { position: absolute; width: 10px; height: 10px; background: #f00; }`,
			m("", html.Div(ui.Class("abs"), css.Style("top: 3px; right: 4px")), rows("", 3),
				html.P(
					css.Style("white-space: pre"),
					html.Span(ui.Text("one"), html.Span(ui.Class("abs"))),
					ui.Text("\ntwo\nthree"),
				)),
			m("", rows("", 3), rows("position: relative; top: 5px; left: 5px", 3)),
			m("", rows("", 3), html.Div(ui.Class("abs"), css.Style("position: absolute")), rows("", 3)),
			m("", rows("", 2), html.Div(css.Style("position: relative"), rows("", 2),
				html.Div(ui.Class("abs"), css.Style("bottom: 0; right: 0")))),
		),
		"floats in columns": styled(base+` p { margin: 0; }`,
			m("", html.Div(ui.Class("box"), css.Style("float: left")), rows("", 6)),
			m("", rows("", 3), html.Div(ui.Class("box"), css.Style("float: right")), rows("", 3)),
			m("", html.Div(ui.Class("box"), css.Style("float: left; margin-right: 6px")), words("", prose(3))),
		),
		"a table cut between rows": styled(base+` p { margin: 0; } table { border-spacing: 0; background: #cdf; }
td { padding: 0; }`,
			m("", html.Table(tableRows("r", 6)...)),
			m("", rows("", 3), html.Table(tableRows("r", 4)...), rows("", 2)),
			m("", html.Table(html.Thead(html.Tr(html.Td(ui.Text("head")))), html.Tbody(tableRows("r", 5)...))),
			m("", html.Table(css.Style("border: 2px solid; padding: 3px"), html.Tbody(tableRows("r", 4)...),
				html.Tbody(tableRows("s", 3)...))),
			m("", html.Table(css.Style("break-inside: avoid"), html.Tbody(tableRows("r", 4)...)), rows("", 2)),
		),
		"a flex container cut between its items and lines": styled(base+` p { margin: 0; }
.f { display: flex; background: #cdf; } .w { width: 45px; height: 30px; background: #888; }`,
			m("", html.Div(ui.Class("f"), css.Style("flex-direction: column"), rows("", 2), rows("", 2), rows("", 2))),
			m("", html.Div(ui.Class("f"), css.Style("flex-wrap: wrap; width: 100px"), html.Div(ui.Class("w")),
				html.Div(ui.Class("w")), html.Div(ui.Class("w")), html.Div(ui.Class("w")), html.Div(ui.Class("w")),
				html.Div(ui.Class("w")))),
			m("", html.Div(ui.Class("f"), rows("", 4), rows("", 2))),
			m("", rows("", 3), html.Div(ui.Class("f"), css.Style("padding: 4px; border: 2px solid; gap: 6px"),
				rows("", 3), html.Div(ui.Class("w"))), rows("", 1)),
			m("", html.Div(ui.Class("f"), css.Style("break-inside: avoid"), rows("", 4)), rows("", 2)),
		),
		"a positioned box cut": styled(base+` p { margin: 0; } .m { position: relative; }
.abs { position: absolute; top: 10px; left: 0; width: 60px; background: #f00; }`,
			m("", rows("position: relative; top: 4px", 6)),
			m("", html.Div(css.Style("position: relative"), rows("", 2), html.Div(ui.Class("abs"), rows("", 4)))),
			m("height: 60px; column-fill: auto", html.Div(ui.Class("abs"), rows("", 6))),
		),
		"a table's spacing and captions cut": styled(base+` p { margin: 0; } table { background: #cdf; }
td { padding: 0; } caption { background: #fc8; }`,
			m("", html.Table(css.Style("border-spacing: 0 6px"), html.Tbody(tableRows("r", 6)...))),
			m("", html.Table(css.Style("border-spacing: 4px; border: 2px solid"), html.Tbody(tableRows("r", 5)...))),
			m(
				"",
				html.Table(css.Style("border-spacing: 0"), html.Caption(ui.Text("caption")), html.Tbody(tableRows("r", 6)...)),
			),
			m("", html.Table(css.Style("border-spacing: 0; caption-side: bottom"), html.Caption(ui.Text("below")),
				html.Tbody(tableRows("r", 6)...))),
		),
		"a grid cut between its rows": styled(base+` p { margin: 0; } .g { display: grid; background: #cdf;
grid-template-columns: 1fr 1fr; } .w { height: 30px; background: #888; }`,
			m("", html.Div(ui.Class("g"), html.Div(ui.Class("w")), html.Div(ui.Class("w")), html.Div(ui.Class("w")),
				html.Div(ui.Class("w")), html.Div(ui.Class("w")), html.Div(ui.Class("w")))),
			m("", rows("", 3), html.Div(ui.Class("g"), css.Style("row-gap: 6px; padding: 4px"), html.Div(ui.Class("w")),
				html.Div(ui.Class("w")), html.Div(ui.Class("w")), html.Div(ui.Class("w"))), rows("", 2)),
		),
		"a spanner deeper down": styled(base+` p { margin: 0; } .s { column-span: all; background: #cfc; }`,
			m("", html.Div(rows("", 3), html.Div(ui.Class("s"), ui.Text("across")), rows("", 4))),
			m("", rows("", 2), html.Section(html.Div(rows("", 2), html.H3(ui.Class("s"), css.Style("margin: 0"),
				ui.Text("deep")), rows("", 2))), rows("", 2)),
			m("", html.Div(css.Style("background: #fcc"), rows("margin: 10px 0", 3), html.H3(ui.Class("s"),
				ui.Text("margins")), rows("margin: 10px 0", 3))),
		),
		"a nested multi-column container": styled(base+` p { margin: 0; }`,
			m("", rows("", 2), m("width: auto; margin: 0", rows("", 4)), rows("", 2)),
		),
		"blocks spanning the columns": styled(base+` p { margin: 10px 0; } .s { column-span: all; margin: 15px 0;
background: #cfc; } .m { padding: 5px; border: 2px solid; }`,
			m("", rows("", 3), html.H3(ui.Class("s"), ui.Text("Across")), rows("", 4), rows("", 2)),
			m("", html.Div(ui.Class("s"), ui.Text("first")), rows("", 3),
				html.Div(ui.Class("s"), css.Style("width: 50%; margin: 5px auto"), ui.Text("narrow")),
				html.Div(ui.Class("s"), ui.Text("last"))),
			m("height: 200px", rows("", 4), html.Div(ui.Class("s"), ui.Text("middle")), rows("", 5)),
			m("height: 200px; column-fill: auto", rows("", 4), html.Div(ui.Class("s"), ui.Text("middle")), rows("", 5)),
			m("column-count: 3; column-rule: 2px solid", words("", prose(2)), html.H2(ui.Class("s"), ui.Text("Heading")),
				words("", prose(2)), html.Div(ui.Class("s"), css.Style("display: flex"), html.Span(ui.Text("a flex")),
					html.Span(ui.Text("row")))),
			m("", html.Div(ui.Class("s"), css.Style("float: left; width: 40px; margin: 0"), ui.Text("float")), rows("", 4)),
		),
		"spanners and positioned boxes": styled(base+` p { margin: 0; } .m { position: relative; }
.s { column-span: all; background: #cfc; } .abs { position: absolute; width: 10px; height: 10px; background: #f00; }`,
			m("", rows("", 4), html.Div(ui.Class("s"), html.Span(ui.Text("span"), html.Span(ui.Class("abs")))), rows("", 2),
				html.Div(ui.Class("abs"), css.Style("bottom: 0; left: 0"))),
			m("display: inline-block; width: auto", rows("", 2), html.Div(ui.Class("s"), ui.Text("a wider spanner"))),
		),
		"lists and headings": styled(base+` p { margin: 0; }`,
			m("", html.Ul(html.Li(ui.Text("one")), html.Li(ui.Text("two")), html.Li(ui.Text(sentence)), html.Li(ui.Text("four")),
				html.Li(ui.Text("five")))),
			m("column-count: 3", html.H3(ui.Text("Title")), html.P(ui.Text(prose(2))), html.H3(ui.Text("Another")),
				html.P(ui.Text(prose(2)))),
		),
		"columns right to left": styled(base+` p { margin: 0; } .m { position: relative; }
.s { column-span: all; background: #cfc; } .abs { position: absolute; width: 10px; height: 10px; background: #f00; }`,
			m("direction: rtl", rows("", 3), rows("", 4)),
			m("direction: rtl; column-count: 3", ui.Text(prose(3))),
			m("direction: rtl; column-count: 3; padding: 4px 9px 4px 2px; border-left: 5px solid", words("", prose(3))),
			m("direction: rtl; columns: 3 100px; column-gap: 7px", rows("", 3), html.Div(ui.Class("s"), ui.Text("across")),
				rows("", 5)),
			m("direction: rtl; height: 60px; column-fill: auto", rows("", 7)),
			m("direction: rtl", html.Div(ui.Class("box"), css.Style("float: right")), rows("", 6)),
			m("direction: rtl", rows("", 3), html.P(css.Style("white-space: pre"), ui.Text("one\n"),
				html.Span(ui.Text("two"), html.Span(ui.Class("abs"))), ui.Text("\nthree"))),
			m("direction: rtl; display: inline-block; width: auto", rows("", 2), rows("", 2)),
			m("direction: rtl; column-count: auto", rows("", 3), html.P(css.Style("white-space: pre"), ui.Text("one\n"),
				html.Span(ui.Text("two"), html.Span(ui.Class("abs"))), ui.Text("\nthree"))),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(900, 1400))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// TestTheRequirementsSectionMatchesChrome is CSS Zen Garden 221's Requirements
// section: an absolute container a percentage wide, two columns 2em apart, paragraphs
// with side margins and an absolute heading, less its rotation: Chrome's boxes are the
// turned ones, and the pixel page multicol has it turned.
func TestTheRequirementsSectionMatchesChrome(t *testing.T) {
	const sheet = `body { font-size: 14px; line-height: 1.6; margin: 0; }
.main { position: relative; height: 900px; }
.main .requirements { position: absolute; column-count: 2; column-gap: 2em; right: 0; z-index: 2;
	margin: 6em 0 0 0; width: 60%; padding: 1em 0 0 0; box-sizing: border-box; }
@media (max-width: 70em) { .main .requirements { width: 75%; column-count: 1; column-gap: 1em; } }
.main .requirements h3 { position: absolute; margin: 0; top: 4em; left: -6em; }
.main .requirements p { margin: 0 1em 1em 1em; }`
	page := func() *ui.Document {
		ps := []ui.Arg{ui.Class("requirements"), html.H3(ui.Text("Requirements"))}
		for i := range 5 {
			ps = append(ps, words("", prose(2+i%3)))
		}
		return styled(sheet, html.Div(ui.Class("main"), html.Div(ps...)))
	}
	for _, w := range []float32{700, 1000, 1200, 1500} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			r := uichrome.Match(t, page(), geom.V2(w, 900))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

func TestColumnsMatchChromeAtSeveralWidths(t *testing.T) {
	const sheet = `
.m { columns: 3 160px; column-gap: 24px; column-rule: 2px solid #888; padding: 8px; border: 1px solid #000; }
p { margin: 0 0 8px; } h3 { margin: 0 0 6px; } .note { padding: 6px; border: 2px solid #c00; background: #fee; }
.pic { float: right; width: 60px; height: 44px; margin: 0 0 4px 6px; background: #888; }`
	page := func() *ui.Document {
		return styled(sheet, html.Div(ui.Class("m"),
			html.Div(ui.Class("pic")), words("", prose(3)),
			html.H3(ui.Text("Columns")), words("", prose(3)),
			html.Div(ui.Class("note"), words("margin: 0", prose(2))),
			html.Ul(html.Li(ui.Text("one")), html.Li(ui.Text(sentence)), html.Li(ui.Text("three"))),
			words("text-align: center", prose(2))))
	}
	for _, w := range []float32{320, 480, 640, 900} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			r := uichrome.Match(t, page(), geom.V2(w, 1200))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

func TestColumnsCutMoreMatchChrome(t *testing.T) {
	const base = `.m { column-count: 2; column-gap: 20px; width: 400px; background: #eee; margin-bottom: 10px; }
p { margin: 0; background: #cdf; } .s { column-span: all; background: #cfc; }
.f { display: flex; background: #cdf; } .g { display: grid; grid-template-columns: 1fr 1fr; background: #cdf; }
table { border-spacing: 0; background: #cdf; } td { padding: 0; vertical-align: top; }`
	m := func(style string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class("m"), css.Style(style)}, kids...)...)
	}
	cases := map[string]*ui.Document{
		"a spanner in a framed block": styled(base,
			m("", html.Div(css.Style("padding: 5px; border: 2px solid; background: #fcc"), rows("", 3),
				html.Div(ui.Class("s"), ui.Text("across")), rows("", 4))),
			m("", html.Div(css.Style("margin: 8px 0; background: #fcc"), rows("", 3),
				html.Div(ui.Class("s"), ui.Text("across")), rows("", 4))),
			m("", rows("", 2), html.Div(css.Style("padding: 4px 10px; margin: 6px 12px; border: 3px solid"),
				html.Div(css.Style("padding: 3px"), rows("", 2), html.H3(ui.Class("s"), css.Style("margin: 0"),
					ui.Text("deep")), rows("", 2))), rows("", 2)),
		),
		"a table row cut": styled(base,
			m("", html.Table(html.Tr(html.Td(rows("", 6)), html.Td(rows("", 2))))),
			m("", rows("", 2), html.Table(css.Style("border: 2px solid; border-spacing: 3px"),
				html.Tr(html.Td(rows("", 2))), html.Tr(html.Td(rows("", 5)), html.Td(rows("line-height: 25px", 3))))),
		),
		"boxes side by side whose lines don't line up": styled(base,
			m("", html.Div(ui.Class("f"), rows("line-height: 23px", 5), rows("", 6))),
			m("", html.Div(ui.Class("g"), rows("line-height: 23px", 5), rows("", 6))),
			m("", rows("", 1), html.Div(ui.Class("f"), css.Style("padding: 3px; gap: 4px"),
				rows("line-height: 13px", 7), rows("line-height: 21px", 4))),
		),
		"empty floats cut beside the lines": styled(base+`
.fl { float: left; width: 15px; height: 150px; background: #fc8; } .fr { float: right; width: 15px; height: 120px; }`,
			m("", html.Div(ui.Class("fl")), html.Div(ui.Class("fr")), html.Div(css.Style("border-bottom: 3px solid"),
				html.Br(ui.Attr("clear", "all")))),
			m("", html.Div(ui.Class("fl")), rows("", 2)),
			m("height: 50px; column-fill: auto", html.Div(ui.Class("fr")), html.Div(css.Style("clear: both; height: 5px"))),
		),
	}
	for name, page := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, page, geom.V2(900, 1400))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// TestRightToLeftColumnsScrollAsChromes has multi-column scrollers of direction rtl whose
// columns overflow past their left scrolled as far as Chrome lets them, then compared box
// by box there.
func TestRightToLeftColumnsScrollAsChromes(t *testing.T) {
	const sheet = `.m { column-count: 2; column-gap: 20px; width: 400px; height: 45px; overflow: auto; direction: rtl;
background: #eee; margin-bottom: 10px; } p { margin: 0; background: #cdf; }`
	page := func() (*ui.Document, []*ui.Node) {
		s := []*ui.Node{
			html.Div(ui.Class("m"), rows("", 9)),
			html.Div(ui.Class("m"), css.Style("padding: 3px 7px; column-count: 3; border-left: 4px solid"), rows("", 12)),
			html.Div(ui.Class("m"), css.Style("column-fill: auto"), rows("", 7)),
		}
		return styled(sheet, s...), s
	}
	d, _ := page()
	out, err := uichrome.Eval(d, geom.V2(900, 600), `return [...document.querySelectorAll(".m")]
		.map(e => { e.scrollLeft = -1e6; return e.scrollLeft; });`)
	require.NoError(t, err)
	var want []float32
	require.NoError(t, json.Unmarshal(out, &want))
	d, s := page()
	d.Layout(geom.V2(900, 600))
	for i, n := range s {
		d.SetScroll(n, geom.V2(-1e6, 0))
		assert.InDelta(t, want[i], d.Scroll(n).X, 1, "scroller %d", i)
	}
	r := uichrome.Match(t, d, geom.V2(900, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// TestColumnLanesMoreMatchChrome has columns cut boxes side by side past their lines: a
// forced break in one, one stretched on past its content, text-box-trim beside them and
// before a block's bottom edges, and positioned boxes beside the lines of their block.
func TestColumnLanesMoreMatchChrome(t *testing.T) {
	const base = `.m { column-count: 2; column-gap: 20px; width: 400px; background: #eee; margin-bottom: 10px; }
p { margin: 0; background: #cdf; } .f { display: flex; background: #cdf; }
.g { display: grid; grid-template-columns: 1fr 1fr; background: #cdf; }
table { border-spacing: 0; background: #cdf; } td { padding: 0; vertical-align: top; }
.br { break-before: column; }`
	const trim = "text-box: trim-both cap alphabetic"
	m := func(style string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class("m"), css.Style(style)}, kids...)...)
	}
	forced := func(a, b int) *ui.Node {
		return html.Div(rows("", a), html.P(ui.Class("br"), ui.Text("after")), rows("", b))
	}
	cases := map[string]*ui.Document{
		"a forced break in a flex item": styled(base,
			m("", html.Div(ui.Class("f"), forced(2, 2), rows("", 6))),
		),
		"a forced break in a grid item": styled(base,
			m("", html.Div(ui.Class("g"), forced(2, 2), rows("", 6))),
		),
		"a forced break in a cell": styled(base,
			m("", html.Table(html.Tr(html.Td(forced(2, 2)), html.Td(rows("", 6))))),
		),
		"a forced break in a flex item after content": styled(base,
			m("", rows("", 2), html.Div(ui.Class("f"), forced(1, 2), rows("", 3)), rows("", 2)),
		),
		"a forced break in framed boxes side by side": styled(base+`.f > div { padding: 4px; border: 2px solid; }`,
			m("", html.Div(ui.Class("f"), forced(2, 2), rows("", 6))),
			m("", html.Div(ui.Class("f"), rows("", 1), forced(1, 3), rows("", 5))),
			m("", html.Div(ui.Class("g"), css.Style("padding: 4px; gap: 4px"), forced(1, 3), rows("", 5))),
			m("", html.Table(css.Style("border-spacing: 4px; border: 2px solid"),
				html.Tr(html.Td(css.Style("padding: 4px; border: 2px solid"), forced(1, 3)),
					html.Td(css.Style("padding: 4px; border: 2px solid"), rows("", 5))))),
		),
		"a forced break beside a framed item that ends first": styled(`body { font-size: 12px; line-height: 16px; }
p { margin: 0; } .m { columns: 2; column-gap: 24px; padding: 6px; } .br { break-before: column; }
.f { display: flex; gap: 8px; } .f > div { flex: 1; padding: 4px; border: 2px solid; }`,
			html.Div(ui.Class("m"), html.Div(ui.Class("f"),
				html.Div(html.P(ui.Text("a")), html.P(ui.Text("b")), html.P(ui.Class("br"), ui.Text("c")), html.P(ui.Text("d"))),
				html.Div(html.P(ui.Text("1")), html.P(ui.Text("2")), html.P(ui.Text("3")), html.P(ui.Text("4")),
					html.P(ui.Text("5")), html.P(ui.Text("6"))))),
		),
		"a finished flex item stretched": styled(base,
			m("", html.Div(ui.Class("f"), rows("", 8), rows("", 2))),
			m("", html.Div(ui.Class("g"), rows("", 8), rows("", 2))),
			m("", html.Table(html.Tr(html.Td(rows("", 8)), html.Td(rows("", 2))))),
		),
		"trim before padding": styled(base,
			m(trim, rows("padding-bottom: 6px", 3), rows("", 3)),
			m(trim, rows("border-bottom: 4px solid", 3), rows("", 4)),
			m(trim, html.Div(css.Style("padding-bottom: 5px"), rows("", 3)), rows("", 4)),
			m(trim, rows("padding-bottom: 6px", 7)),
		),
		"trim in lanes": styled(base,
			m("", html.Div(ui.Class("f"), rows("", 6), rows("", 4))),
			m(trim, html.Div(ui.Class("f"), rows("", 6), rows("", 4))),
			m(trim, rows("", 1), html.Div(ui.Class("g"), rows("", 6), rows("", 5))),
			m(trim, html.Table(html.Tr(html.Td(rows("", 6)), html.Td(rows("", 3))))),
		),
		"a positioned box beside lines": styled(base,
			m("", html.Div(css.Style("position: relative; padding-right: 150px"), rows("", 7),
				html.Div(css.Style("position: absolute; top: 0; right: 0; width: 140px; background: #fcc"),
					rows("line-height: 23px", 5)))),
			m("height: 54px; column-fill: auto", html.Div(css.Style("position: relative"), rows("", 2),
				html.Div(css.Style("position: absolute; top: 9px; left: 60px; width: 100px; background: #fcc"),
					rows("", 8)))),
		),
		"a positioned box lower down beside lines": styled(base,
			m("", html.Div(css.Style("position: relative; padding-right: 150px"), rows("", 9),
				html.Div(css.Style("position: absolute; top: 30px; right: 0; width: 140px; background: #fcc"),
					rows("line-height: 13px", 6)))),
		),
	}
	for name, page := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, page, geom.V2(900, 1400))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

func TestWhatFollowsABoxCutByColumnsMatchesChrome(t *testing.T) {
	const base = `.m { column-count: 3; column-gap: 0; column-fill: auto; width: 300px; height: 100px; }
.m + .m { margin-top: 20px; }
.col { display: flex; flex-direction: column; } .wrap { display: flex; flex-flow: column wrap; }
.whole { break-inside: avoid; }`
	m := func(kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class("m")}, kids...)...)
	}
	box := func(style string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{css.Style(style)}, kids...)...)
	}
	of := func(class, style string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class(class), css.Style(style)}, kids...)...)
	}
	cases := map[string]*ui.Document{
		"the lines of a column flex box": styled(base,
			m(of("wrap", "height: 200px; width: 100px",
				box("height: 150px; width: 50px"), box("height: 50px; width: 50px"),
				box("height: 50px; width: 50px"), box("height: 150px; width: 50px"))),
			m(of("wrap", "height: 300px; width: 100px",
				box("height: 130px"), box("height: 170px"), box("height: 300px"))),
		),
		"an item after one its breaks make longer": styled(base,
			m(of("col", "", box("", of("whole", "height: 60px"), of("whole", "height: 60px")), box("height: 40px"))),
		),
		"a block after a box of its own height": styled(base,
			m(box("height: 150px", rows("margin: 0", 9)), box("height: 30px")),
			m(box("height: 40px", rows("margin: 0", 4)), rows("margin: 0", 2)),
			m(box("max-height: 30px", rows("margin: 0", 3)), rows("margin: 0", 6)),
		),
		"a positioned box in a box of its own height": styled(base,
			m(box("position: relative; height: 140px",
				rows("margin: 0", 8),
				box("position: absolute; top: 20px; height: 120px; width: 50px")), box("height: 30px")),
		),
	}
	for name, page := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, page, geom.V2(900, 1400))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// TestAFormControlIsWholeInItsColumnAsInChrome has each control of HTML as a block where a column has room
// for half of it, and two that are none, a meter and a progress, which Chrome cuts.
func TestAFormControlIsWholeInItsColumnAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
		body {
			margin: 0;
		}

		.columns {
			columns: 2;
			column-gap: 20px;
			column-fill: auto;
			width: 420px;
			height: 100px;
			margin-bottom: 200px;
		}

		.first {
			height: 60px;
		}

		.control {
			display: block;
			box-sizing: border-box;
			width: 120px;
			height: 80px;
		}

		.line {
			height: 20px;
		}
	`))
	lines := func(n int) []ui.Arg {
		var args []ui.Arg
		for range n {
			args = append(args, html.Div(ui.Class("line")))
		}

		return args
	}
	put := func(control *ui.Node) {
		control.AddClass("control")
		d.Body().Append(html.Div(ui.Class("columns"), html.Div(ui.Class("first")), control))
	}
	for _, kind := range []string{
		"text", "range", "checkbox", "radio", "color", "date", "file", "number", "password", "search", "submit", "reset",
		"button", "time", "email", "url", "tel", "month", "week", "datetime-local",
	} {
		put(html.Input(ui.Attr("type", kind)))
	}
	for _, element := range []func(...ui.Arg) *ui.Node{
		html.Button, html.Select, html.Textarea, html.Meter, html.Progress,
	} {
		put(element())
	}
	output := func(args ...ui.Arg) *ui.Node { return ui.Element("output", args...) }
	for _, element := range []func(...ui.Arg) *ui.Node{html.Button, output, html.Label, html.Fieldset, html.Div} {
		put(element(append(lines(4), css.Style("height: auto"))...))
		put(element(append(lines(7), css.Style("height: auto"))...))
	}

	uichrome.Match(t, d, geom.V2(1000, 800))
}

// TestBalancedColumnsHoldWhatIsNeverCutAsInChrome has boxes columns never cut among some they do: the columns
// are as tall as Chrome's, which grow by the least room any of them lacks.
func TestBalancedColumnsHoldWhatIsNeverCutAsInChrome(t *testing.T) {
	high := func(h int) ui.Arg { return css.Style(fmt.Sprintf("height: %dpx", h)) }
	room := func(h int) *ui.Node { return html.Div(high(h)) }
	scroller := func(h int) *ui.Node { return html.Div(ui.Class("scroller"), room(h)) }
	whole := func(h int) *ui.Node { return html.Div(ui.Class("whole"), room(h)) }
	field := func(h int) *ui.Node { return html.Textarea(ui.Class("field"), high(h)) }
	button := func(h int) *ui.Node { return html.Button(ui.Class("field"), room(h)) }
	spaced := func(h int) *ui.Node { return html.Div(ui.Class("spaced"), scroller(h)) }
	framed := func(h int) *ui.Node { return html.Div(ui.Class("framed"), scroller(h)) }
	row := func(h, beside int) *ui.Node { return html.Div(ui.Class("row"), scroller(h), room(beside)) }

	d := usual.Document(css.CSS(`
		body {
			margin: 0;
		}

		.two {
			columns: 2;
		}

		.three {
			columns: 3;
		}

		.two,
		.three {
			column-gap: 20px;
			width: 420px;
			margin-bottom: 10px;
		}

		.scroller {
			overflow: auto;
		}

		.whole {
			break-inside: avoid;
		}

		.field {
			display: block;
			box-sizing: border-box;
			width: 100px;
		}

		.spaced {
			margin: 8px 0;
		}

		.framed {
			padding: 7px 0;
			border: 3px solid;
		}

		.row {
			display: flex;
		}

		.row > div {
			width: 50px;
		}

		.item {
			box-sizing: content-box;
		}
	`))
	item := func(h, below int) *ui.Node {
		return html.Div(ui.Class("item"), css.Style(fmt.Sprintf("padding-bottom: %dpx", below)), scroller(h))
	}
	items := func(h, below, beside, belowBeside int) *ui.Node {
		return html.Div(ui.Class("row"), item(h, below), item(beside, belowBeside))
	}
	for _, columns := range []string{"two", "three"} {
		for _, boxes := range [][]*ui.Node{
			{room(60), scroller(80), room(30)},
			{room(60), whole(80), room(30)},
			{room(60), field(80), room(30)},
			{room(60), button(80), room(30)},
			{room(60), scroller(80)},
			{room(60), scroller(80), room(90)},
			{room(40), scroller(20), room(80)},
			{spaced(60), scroller(10)},
			{spaced(100), room(40), room(60)},
			{room(60), whole(50), room(78), framed(30)},
			{framed(40), room(50), framed(60), room(20)},
			{room(100), row(40, 30), row(50, 35)},
			{room(60), row(50, 35), scroller(10), room(70), scroller(50)},
			{items(87, 5, 64, 16), items(81, 19, 25, 9), room(58), items(38, 7, 74, 11)},
		} {
			container := html.Div(ui.Class(columns))
			container.Append(boxes...)
			d.Body().Append(container)
		}
	}

	uichrome.Match(t, d, geom.V2(900, 600))
}

// styledBlock is a block of style round kids.
func styledBlock(style string, kids ...*ui.Node) *ui.Node {
	n := html.Div(css.Style(style))
	n.Append(kids...)

	return n
}

// tableOf is a table of style with rows of one empty cell.
func tableOf(style string, rows int) *ui.Node {
	body := html.Tbody()
	for range rows {
		body.Append(html.Tr(html.Td()))
	}

	return html.Table(css.Style(style), body)
}

// edgedBoxes are boxes with border, padding or spacing round what they hold, by name.
func edgedBoxes() map[string]func() *ui.Node {
	return map[string]func() *ui.Node{
		"padding": func() *ui.Node {
			return styledBlock("padding: 20px 0", styledBlock("height: 40px"))
		},
		"border": func() *ui.Node {
			return styledBlock("border: 20px solid", styledBlock("height: 40px"))
		},
		"nested": func() *ui.Node {
			return styledBlock("padding: 10px 0", styledBlock("padding: 10px 0", styledBlock("height: 40px")))
		},
		"a margin in a padding": func() *ui.Node {
			return styledBlock("padding: 10px 0", styledBlock("margin: 10px 0; height: 20px; overflow: hidden"))
		},
		"nothing but padding": func() *ui.Node {
			return styledBlock("padding: 40px 0")
		},
		"its own height": func() *ui.Node {
			return styledBlock("padding: 20px 0; height: 40px", styledBlock("height: 10px; overflow: hidden"))
		},
		"a least height, whose room is cut": func() *ui.Node {
			return styledBlock("padding: 5px 0; min-height: 80px", styledBlock("margin: 6px 0; height: 10px; overflow: hidden"))
		},
		"a flex container": func() *ui.Node {
			return styledBlock("display: flex; padding: 20px 0",
				styledBlock("height: 40px; width: 30px"),
				styledBlock("height: 20px; width: 30px"),
			)
		},
		"a flex item": func() *ui.Node {
			return styledBlock("display: flex",
				styledBlock("padding: 20px 0; width: 30px", styledBlock("height: 40px")),
				styledBlock("height: 20px; width: 30px"),
			)
		},
		"a grid, whose top is cut": func() *ui.Node {
			return styledBlock("display: grid; padding: 20px 0", styledBlock("height: 40px; width: 30px"))
		},
		"a table's spacing": func() *ui.Node {
			return tableOf("border-spacing: 15px", 2)
		},
		"a table's padding": func() *ui.Node {
			return tableOf("border-spacing: 0; padding: 20px 0", 1)
		},
	}
}

// TestAColumnNeverEndsInABoxsEdgesAsInChrome has boxes with border, padding or spacing round what they hold at
// each place down a column: one whose edges have no room goes whole to the next, and only what it holds is cut.
func TestAColumnNeverEndsInABoxsEdgesAsInChrome(t *testing.T) {
	for name, box := range edgedBoxes() {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body {
					margin: 0;
				}

				.columns {
					columns: 2;
					column-gap: 20px;
					column-fill: auto;
					width: 420px;
					height: 100px;
					margin-bottom: 10px;
				}

				.balanced {
					columns: 2;
					column-gap: 20px;
					width: 420px;
					margin-bottom: 10px;
				}

				td {
					height: 20px;
					width: 30px;
					padding: 0;
				}
			`))
			for before := 15; before <= 95; before += 5 {
				columns := html.Div(ui.Class("columns"))
				columns.Append(styledBlock(fmt.Sprintf("height: %dpx", before)), box(), styledBlock("height: 7px"))
				d.Body().Append(columns)
			}
			balanced := html.Div(ui.Class("balanced"))
			balanced.Append(styledBlock("height: 60px"), box(), styledBlock("height: 30px; overflow: hidden"))
			d.Body().Append(balanced)

			uichrome.Match(t, d, geom.V2(900, 600))
		})
	}
}

// tallBoxes are boxes taller than a column of 100, or with edges that are, by name.
func tallBoxes() map[string]func() *ui.Node {
	return map[string]func() *ui.Node{
		"padding": func() *ui.Node {
			return styledBlock("padding: 20px 0", styledBlock("height: 170px"))
		},
		"padding in a block": func() *ui.Node {
			return styledBlock("", styledBlock("padding: 20px 0", styledBlock("height: 170px")))
		},
		"padding round what is never cut": func() *ui.Node {
			return styledBlock("padding: 20px 0", styledBlock("height: 170px; overflow: hidden"))
		},
		"a margin in a padding": func() *ui.Node {
			return styledBlock("padding: 10px 0", styledBlock("margin: 10px 0; height: 170px"))
		},
		"its own height": func() *ui.Node {
			return styledBlock("padding: 20px 0; height: 170px", styledBlock("height: 10px; overflow: hidden"))
		},
		"content over the bottom padding": func() *ui.Node {
			return styledBlock("padding: 10px 0 30px; height: 60px", styledBlock("height: 47px"))
		},
		"a flex item": func() *ui.Node {
			return styledBlock("display: flex",
				styledBlock("padding: 20px 0; width: 30px", styledBlock("height: 170px")),
				styledBlock("height: 20px; width: 30px"),
			)
		},
		"a grid": func() *ui.Node {
			return styledBlock("display: grid; padding: 20px 0", styledBlock("height: 170px; width: 30px"))
		},
		"a table that holds a caption at its bottom alone": func() *ui.Node {
			return styledBlock("display: table; width: 100%; height: 300px",
				styledBlock("display: table-caption; caption-side: bottom; height: 40px"))
		},
		"a top padding taller than the column": func() *ui.Node {
			return styledBlock("padding-top: 150px", styledBlock("height: 20px"))
		},
		"a bottom padding taller than the column": func() *ui.Node {
			return styledBlock("padding-bottom: 150px", styledBlock("height: 20px"))
		},
		"nothing but a padding taller than the column": func() *ui.Node {
			return styledBlock("padding-top: 150px")
		},
		"nested": func() *ui.Node {
			return styledBlock("padding: 60px 0", styledBlock("padding: 60px 0", styledBlock("height: 40px")))
		},
		"nested, the inner taller than the column": func() *ui.Node {
			return styledBlock("padding: 10px 0", styledBlock("padding: 120px 0", styledBlock("height: 40px")))
		},
	}
}

// TestABoxTallerThanAColumnKeepsItsEdgesWholeAsInChrome has boxes no column holds at each place down a column:
// what they hold is cut, their border and their padding go whole to one column, past its end when taller.
func TestABoxTallerThanAColumnKeepsItsEdgesWholeAsInChrome(t *testing.T) {
	for name, box := range tallBoxes() {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body {
					margin: 0;
				}

				.columns {
					columns: 2;
					column-gap: 20px;
					width: 420px;
					margin-bottom: 200px;
				}

				.filled {
					column-fill: auto;
					height: 100px;
				}
			`))
			for before := 15; before <= 95; before += 5 {
				columns := html.Div(ui.Class("columns", "filled"))
				columns.Append(styledBlock(fmt.Sprintf("height: %dpx", before)), box(), styledBlock("height: 7px"))
				d.Body().Append(columns)
			}
			balanced := html.Div(ui.Class("columns"))
			balanced.Append(styledBlock("height: 60px"), box(), styledBlock("height: 30px; overflow: hidden"))
			d.Body().Append(balanced)

			uichrome.Match(t, d, geom.V2(900, 600))
		})
	}
}
