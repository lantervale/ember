//go:build chrome

package layout_test

import (
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// aligning is a page of sheet with a picture to show.
func aligning(sheet string, nodes ...*ui.Node) *ui.Document {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}, "tile.png": {Data: tilePNG()}},
		"page.css"))
	d.Body().Append(nodes...)
	return d
}

func TestVerticalAlignMatchesChrome(t *testing.T) {
	src := ui.Attr("src", "tile.png")
	cases := map[string]*ui.Document{}
	for _, v := range []string{"baseline", "sub", "super", "text-top", "text-bottom", "middle", "top", "bottom",
		"7px", "-5px", "50%", "-25%", "calc(10% + 3px)", "-webkit-baseline-middle"} {
		at := "vertical-align: " + v
		var ps []*ui.Node
		for _, lh := range []string{"1.2", "40px", "normal", "8px"} {
			p := "width: 400px; line-height: " + lh
			ps = append(ps,
				html.P(css.Style(p), ui.Text("Hxg "), html.Span(css.Style(at+"; font-size: 24px"), ui.Text("big span")),
					ui.Text(" then "), html.Span(css.Style(at+"; font-size: 9px; line-height: 30px"), ui.Text("small")),
					ui.Text(" end")),
				html.P(css.Style(p), ui.Text("Hxg "),
					html.Label(css.Style(at+"; display: inline-block; width: 20px; height: 34px; background: #888")),
					ui.Text(" then "),
					html.Label(css.Style(at+"; display: inline-block; width: 40px; font-size: 10px; margin: 3px 0 5px"),
						ui.Text("two lines")),
					ui.Text(" end")),
				html.P(css.Style(p), ui.Text("Hxg "), html.Img(src, css.Style(at+"; width: 16px; height: 30px")),
					ui.Text(" then "), html.Img(src, css.Style(at+"; width: 6px; height: 6px; margin: 2px")), ui.Text(" end")),
			)
		}
		cases[v] = aligning("", ps...)
	}
	slab := func(h, at string) *ui.Node {
		return html.Label(css.Style("display: inline-block; width: 10px; background: #888; height: " + h +
			"; vertical-align: " + at))
	}
	cases["top and bottom"] = aligning("p { font-size: 20px; line-height: 30px; }",
		html.P(ui.Text("x"), slab("80px", "top")),
		html.P(ui.Text("x"), slab("80px", "bottom")),
		html.P(ui.Text("x"), slab("80px", "top"), slab("50px", "bottom")),
		html.P(ui.Text("x"), slab("50px", "top"), slab("80px", "bottom")),
		html.P(ui.Text("x"), slab("80px", "bottom"), slab("50px", "top")),
		html.P(ui.Text("x"), slab("80px", "top"), slab("80px", "bottom")),
		html.P(ui.Text("x"), slab("60px", "top"), slab("80px", "bottom"), slab("70px", "top"), slab("40px", "middle")),
		html.P(ui.Text("x"), slab("10px", "top"), slab("10px", "bottom")),
		html.P(slab("80px", "top")),
		html.P(slab("80px", "bottom"), html.Br(), ui.Text("y"), slab("10px", "top")),
		html.P(ui.Text("x"), slab("50px", "text-top"), slab("80px", "bottom"), slab("44px", "text-bottom")),
	)
	cases["nested"] = aligning("p { font-size: 20px; line-height: 30px; }",
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: super"), ui.Text("y"), slab("40px", "middle"))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: top"), ui.Text("y"), slab("60px", "baseline"))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: top"), ui.Text("y"), slab("60px", "top"))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: top"), ui.Text("y"), slab("60px", "bottom"))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: bottom"), ui.Text("y"), slab("60px", "top"),
			html.Span(ui.Text("z"), slab("70px", "bottom")))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: 10px"), ui.Text("y"), slab("70px", "bottom"))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: sub"), ui.Text("y"), slab("70px", "top"))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: -10px"), ui.Text("y"), slab("20px", "text-top"))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: middle"), ui.Text("y"), slab("60px", "baseline"))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: text-top"), ui.Text("y"), slab("60px", "baseline"))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: sub"), ui.Text("y"),
			html.Span(css.Style("vertical-align: sub; font-size: 12px"), ui.Text("z"),
				html.Span(css.Style("vertical-align: 50%"), ui.Text("w"))))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: text-bottom; font-size: 30px"), ui.Text("y"),
			html.Span(css.Style("vertical-align: text-top; font-size: 10px"), ui.Text("z")))),
	)
	cases["lines of their own"] = aligning("p { width: 150px; font-size: 14px; }",
		html.P(ui.Text("Words before "), html.Span(css.Style("vertical-align: middle; font-size: 22px"),
			ui.Text("a middle span that wraps to more lines "), slab("40px", "top"), ui.Text(" with a tall box on one")),
			ui.Text(" and after.")),
		html.P(ui.Text("One "), html.Span(css.Style("vertical-align: 6px; border: 1px solid; padding: 2px"),
			ui.Text("raised and boxed over a break")), ui.Text(" end")),
	)
	cases["empty boxes"] = aligning("p { font-size: 20px; line-height: 30px; }",
		html.P(ui.Text("x"), html.Span(css.Style("font-size: 60px; line-height: 90px"))),
		html.P(ui.Text("x"), html.Span(css.Style("font-size: 60px; line-height: 90px"), slab("10px", "baseline"))),
		html.P(css.Style("width: 100px"), html.Span(css.Style("line-height: 50px"),
			html.Span(css.Style("line-height: 20px"), ui.Text("an inner span that wraps inside a taller one")))),
		html.P(ui.Text("x"), html.Span(css.Style("vertical-align: top; line-height: 70px"))),
	)
	cases["baselines of inline-blocks"] = aligning(
		"p { font-size: 20px; line-height: 30px; } p label { display: inline-block; font-size: 10px; line-height: 14px; }",
		html.P(ui.Text("x"), html.Label(ui.Text("a"), html.Br(), ui.Text("b"))),
		html.P(ui.Text("x"), html.Label(css.Style("overflow: hidden"), ui.Text("a"), html.Br(), ui.Text("b"))),
		html.P(ui.Text("x"), html.Label(css.Style("width: 10px; height: 20px; margin: 3px 0 5px"))),
		html.P(ui.Text("x"), html.Label(css.Style("width: 10px; height: 60px; margin: 3px 0 5px; vertical-align: top"))),
		html.P(ui.Text("x"), html.Label(css.Style("width: 10px; height: 60px; margin: 3px 0 5px; vertical-align: bottom"))),
		html.P(ui.Text("x"), html.Label(css.Style("vertical-align: middle; padding: 4px; border: 2px solid"), ui.Text("a"),
			html.Br(), ui.Text("b"))),
		html.P(
			ui.Text("x"),
			html.Label(css.Style("display: inline-flex; vertical-align: text-top"), html.Label(ui.Text("flex"))),
		),
		html.P(ui.Text("x"), html.Input(css.Style("vertical-align: middle; width: 120px")),
			html.Button(css.Style("vertical-align: top"), ui.Text("go")),
			html.Input(ui.Attr("type", "checkbox"), css.Style("vertical-align: -3px"))),
	)
	cases["generated, markers and floats"] = aligning(`
p, li { font-size: 16px; line-height: 24px; width: 220px; }
.a::before { content: "top"; vertical-align: top; font-size: 10px; }
.a::after { content: "low"; vertical-align: -6px; font-size: 10px; }
.f { display: block; float: left; width: 40px; height: 50px; }`,
		html.P(ui.Class("a"), ui.Text(" between ")),
		html.Ul(html.Li(ui.Text("an item "), slab("40px", "top")), html.Li(slab("40px", "middle"), ui.Text(" one more"))),
		html.P(html.Label(ui.Class("f")), ui.Text("Words beside a float with "), slab("30px", "middle"),
			ui.Text(" a box in the middle and "), slab("36px", "bottom"), ui.Text(" one at the bottom of its line.")),
	)
	cases["cells"] = aligning(`
td { width: 70px; padding: 2px; }
.t { vertical-align: top; } .m { vertical-align: middle; } .b { vertical-align: bottom; }
.s { vertical-align: sub; } .l { vertical-align: 10px; }`,
		html.Table(
			html.Tr(html.Td(block("20px", "80px")), html.Td(ui.Text("plain")), html.Td(ui.Class("t"), ui.Text("top")),
				html.Td(ui.Class("m"), ui.Text("middle")), html.Td(ui.Class("b"), ui.Text("bottom")),
				html.Td(ui.Class("b"), block("20px", "20px")), html.Td(ui.Class("t"), block("20px", "20px"))),
			html.Tr(ui.Class("b"), html.Td(block("20px", "60px")), html.Td(ui.Text("row")),
				html.Td(ui.Class("t"), ui.Text("own")), html.Th(ui.Text("head"))),
			html.Tr(html.Td(block("20px", "60px")), html.Td(ui.Attr("valign", "bottom"), ui.Class("t"), ui.Text("sheet wins")),
				html.Td(ui.Class("s"), ui.Text("sub")), html.Td(ui.Class("l"), ui.Text("length"))),
		),
		html.Table(html.Tbody(ui.Class("t"), html.Tr(html.Td(block("20px", "60px")), html.Td(ui.Text("group")))),
			html.Tfoot(html.Tr(html.Td(block("20px", "60px")), html.Td(ui.Text("foot"))))),
	)
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 1400))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			matchText(t, d, geom.V2(800, 1400))
			matchSpanFragments(t, d, geom.V2(800, 1400))
		})
	}
}

// An inline-block of blocks stands on the baseline of its last line, however deep, as
// Chrome's: past a block with no lines, after a block that ends without one, and
// overflowing its own height; a scroll container among them gives its bottom.
func TestAnInlineBlockOfBlocksStandsOnItsLastLineAsChromes(t *testing.T) {
	block := func(style string, kids ...ui.Arg) *ui.Node {
		return html.Label(append([]ui.Arg{css.Style("display: block; " + style)}, kids...)...)
	}
	ib := css.Style("display: inline-block; width: 60px")
	d := aligning("p { font-size: 16px; } .s { font-size: 10px; }",
		html.P(ui.Text("Hxg"), html.Label(ib, block("", ui.Text("one")), block("", ui.Text("two"))), ui.Text("end")),
		html.P(ui.Text("Hxg"), html.Label(ib, block("", ui.Text("one")), block("height: 20px")), ui.Text("end")),
		html.P(ui.Text("Hxg"), html.Label(ib, block("", block("", ui.Text("a"))), block("", block("", ui.Text("b"),
			html.Span(ui.Class("s"), ui.Text("small"))))), ui.Text("end")),
		html.P(ui.Text("Hxg"), html.Label(css.Style("display: inline-block; width: 60px; height: 10px"),
			block("", ui.Text("one")), block("", ui.Text("two"))), ui.Text("end")),
		html.P(ui.Text("Hxg"), html.Label(ib, block("", ui.Text("one")), block("overflow: hidden", ui.Text("two"))),
			ui.Text("end")),
		html.P(ui.Text("Hxg"), html.Label(ib, block("overflow: hidden; height: 30px", ui.Text("one")),
			block("height: 20px")), ui.Text("end")),
	)
	r := uichrome.Match(t, d, geom.V2(400, 400))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
