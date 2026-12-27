//go:build chrome

package layout_test

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

const clampSheet = `.c { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; width: 200px;
margin-bottom: 20px; background: #eef } .h { overflow: hidden } .one { -webkit-line-clamp: 1 }
.three { -webkit-line-clamp: 3 } .framed { padding: 5px; border: 2px solid #a00 } .pad { padding: 3px }`

const long = "one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen"

func TestWebkitLineClampMatchesChrome(t *testing.T) {
	clamp := func(classes string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class(append([]string{"c"}, strings.Fields(classes)...)...)}, kids...)...)
	}
	cases := map[string]*ui.Document{
		"text clamped to two lines": styled(clampSheet, clamp(""), clamp("", ui.Text(long)),
			clamp("h", ui.Text(long))),
		"text that ends before the clamp": styled(clampSheet, clamp("", ui.Text("one two")),
			clamp("three", ui.Text("one two three four five six seven eight nine ten"))),
		"paragraphs and their margins": styled(clampSheet+` p { margin: 4px 0 } .b { margin: 6px 0 9px }`,
			clamp("framed", html.P(ui.Text("first line")), html.P(ui.Class("b"), ui.Text("second line")),
				html.P(ui.Text("third"))),
			clamp("three", html.P(ui.Text("one two three four five")),
				html.P(ui.Text("six seven eight nine ten eleven twelve thirteen fourteen")), html.P(ui.Text("after")))),
		"a framed block holding the clamp": styled(clampSheet,
			clamp("", html.Div(ui.Class("framed"), ui.Text(long)), html.Div(ui.Text("after")))),
		"a padded inline over the clamp": styled(clampSheet,
			clamp("", html.Span(ui.Class("pad"), ui.Text(long)), ui.Text(" tail"))),
		"a line break and centred text": styled(clampSheet+` .m { text-align: center }`,
			clamp("h", ui.Text("one two"), html.Br(), ui.Text(long)),
			clamp("m", ui.Text("one two"), html.Br(), ui.Text("three four five six seven eight")),
			clamp("m", ui.Text(long))),
		"blocks after the clamp's line": styled(clampSheet+` .e { height: 30px }`,
			clamp("", html.Div(ui.Text("first line")), html.Div(ui.Text("second line")), html.Div(ui.Class("e"))),
			clamp("", html.Div(ui.Text("first line")), html.Div(ui.Text("second line")))),
		"a block of its own formatting context counts no line": styled(clampSheet+` .r { display: flow-root }`,
			clamp("", html.Div(ui.Class("r", "framed"), ui.Text("first"), html.Br(), ui.Text("second"), html.Br(),
				ui.Text("third")), html.Div(ui.Text("after")))),
		"a tall inline block on a line": styled(clampSheet+` .ib { display: inline-block }`,
			clamp("", ui.Text("first "), html.Span(ui.Class("ib"), ui.Text("inline"), html.Br(), ui.Text("block")),
				ui.Text(" line second line third"))),
		"sizes of its own": styled(clampSheet+` .s { padding: 5px; height: 10px } .m { max-height: 20px }`,
			clamp("s", ui.Text(long)), clamp("m", ui.Text(long)),
			clamp("one", ui.Text("first line second line third line "), html.B(ui.Text("bold")))),
		"an inline box clamped": styled(clampSheet+` .ib { display: -webkit-inline-box; width: 100px }`,
			html.Div(
				ui.Class("ib", "one"),
				css.Style("-webkit-box-orient: vertical"),
				ui.Text(long),
			),
			html.Span(ui.Text(" after"))),
		"balanced and pretty lines": styled(clampSheet+` .b { text-wrap: balance } .p { text-wrap: pretty }`,
			clamp("b three", ui.Text("one two three four five six")),
			clamp("b", ui.Text(long)),
			clamp("b three", ui.Text("a b c d e f g h i "+long)),
			clamp("b", ui.Text("one two extraordinarily incomprehensible")),
			clamp("p", ui.Text("one two three four extraordinarily")),
			clamp("three", html.P(ui.Text("above")), html.P(ui.Class("b"), ui.Text(long)))),
		"no clamp without a vertical box": styled(`div { width: 100px; -webkit-line-clamp: 1 }
.v { -webkit-box-orient: vertical } .w { display: -webkit-box }`,
			html.Div(ui.Class("v"), ui.Text("one two three four five six")),
			html.Div(ui.Class("w"), ui.Text("one two three four five six"))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// TestLineClampMatchesChrome compares line-clamp with Chrome's, which ships it
// behind its CSSLineClamp flag.
func TestLineClampMatchesChrome(t *testing.T) {
	const sheet = `.c { line-clamp: 2; width: 200px; margin-bottom: 20px } .framed { padding: 5px; border: 2px solid }
p { margin: 4px 0 } .three { line-clamp: 3 } .s { height: 10px; padding: 5px }`
	cases := map[string]*ui.Document{
		"text clamped to two lines": styled(sheet, html.Div(ui.Class("c"), ui.Text(long)),
			html.Div(ui.Class("c"), ui.Text("one two"))),
		"blocks clamped": styled(sheet,
			html.Div(ui.Class("c", "three"), html.P(ui.Text("one two three four five")),
				html.Div(ui.Class("framed"), ui.Text(long)), html.P(ui.Text("after"))),
			html.Div(ui.Class("c"), html.P(ui.Text("first")), html.P(ui.Text("second")))),
		"sizes of its own": styled(sheet, html.Div(ui.Class("c", "s"), ui.Text(long)),
			html.Div(ui.Class("c"), css.Style("display: inline-block"), ui.Text(long))),
		"no ellipsis": styled(sheet+` .n { line-clamp: 2 no-ellipsis } .k { line-clamp: no-ellipsis 2 }`,
			html.Div(ui.Class("c", "n"), html.Span(ui.Text(long))), html.Div(ui.Class("c", "k"), ui.Text(long))),
		"no ellipsis ending inside a block": styled(sheet+` .n { line-clamp: 2 no-ellipsis } .b { margin: 6px 0 9px }`,
			html.Div(ui.Class("c", "n"), html.P(ui.Text("one")), html.P(ui.Text("two")), html.P(ui.Text("three"))),
			html.Div(ui.Class("c", "n"), html.P(ui.Text("one")), html.Div(ui.Class("framed", "b"), ui.Text("two")),
				html.P(ui.Text("three"))),
			html.Div(ui.Class("c", "n"), html.Div(ui.Class("framed", "b"), ui.Text(long)), html.P(ui.Text("after"))),
			html.Div(ui.Class("c", "n"), html.P(ui.Text("one")), html.P(ui.Text("two")))),
		"auto, at the last line the height holds": styled(sheet+` .a { line-clamp: auto } .m { max-height: 45px }
.h { height: 45px } .n { line-clamp: no-ellipsis }`,
			html.Div(ui.Class("c", "a", "m"), ui.Text(long+" "+long)),
			html.Div(ui.Class("c", "a", "h"), ui.Text(long+" "+long)),
			html.Div(ui.Class("c", "a"), ui.Text(long)),
			html.Div(ui.Class("c", "a", "m"), ui.Text("one two")),
			html.Div(ui.Class("c", "n", "m"), ui.Text(long+" "+long)),
			html.Div(ui.Class("c", "a", "framed"), css.Style("max-height: 80px"), html.P(ui.Text("one")),
				html.Div(ui.Class("framed"), ui.Text(long)), html.P(ui.Text("after")))),
		"-webkit-legacy clamps a vertical -webkit-box alone": styled(sheet+` .l { line-clamp: 2 -webkit-legacy }
.v { display: -webkit-box; -webkit-box-orient: vertical }`,
			html.Div(ui.Class("c", "l"), ui.Text(long)),
			html.Div(ui.Class("c", "l", "v"), ui.Text(long), html.Div(ui.Text("after")))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.MatchWith(t, d, geom.V2(800, 600), "CSSLineClamp")
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
