//go:build chrome

package layout_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func styled(sheet string, nodes ...*ui.Node) *ui.Document {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	d.Body().Append(nodes...)
	return d
}

// words is a paragraph with each word in a span of its own, so Chrome's boxes say where
// every word of every line went.
func words(style, text string) *ui.Node {
	args := []ui.Arg{css.Style(style)}
	for i, w := range strings.Fields(text) {
		if i > 0 {
			args = append(args, ui.Text(" "))
		}
		args = append(args, html.Span(ui.Text(w)))
	}
	return html.P(args...)
}

func TestFloatsMatchChrome(t *testing.T) {
	const boxes = `.l { float: left; } .r { float: right; }
.box { width: 60px; height: 50px; background: #888; }
.wide { width: 240px; margin: 0; }`
	cases := map[string]*ui.Document{
		"text wraps round a left float": styled(boxes,
			html.Div(
				ui.Class("wide"),
				html.Div(ui.Class("l", "box")),
				html.P(css.Style("margin: 0"), ui.Text(sentence+" "+sentence)),
			),
		),
		"text wraps round a right float with margins": styled(boxes,
			html.Div(ui.Class("wide"),
				html.Div(ui.Class("r", "box"), css.Style("margin: 4px 0 6px 10px")),
				html.P(ui.Text(sentence+" "+sentence))),
		),
		"text between a left and a right float": styled(boxes,
			html.Div(ui.Class("wide"),
				html.Div(ui.Class("l", "box")), html.Div(ui.Class("r", "box"), css.Style("height: 80px")),
				html.P(css.Style("margin: 0; text-align: center"), ui.Text(sentence+" "+sentence))),
		),
		"a float inside the paragraph it starts": styled(boxes,
			html.P(ui.Class("wide"), html.Span(ui.Class("l", "box")), ui.Text(sentence+" "+sentence)),
		),
		"a float in a line it fits beside": styled(boxes,
			html.P(ui.Class("wide"), ui.Text("Title"), html.Span(ui.Class("r"), ui.Text("today"))),
		),
		"floats of no width beside a formatting context with negative margins": styled(boxes,
			html.Div(css.Style("margin-left: 50px; width: 100px"),
				html.Div(ui.Class("l"), css.Style("width: 0; height: 50px")),
				html.Div(ui.Class("r"), css.Style("clear: left; width: 0; height: 150px")),
				html.Div(css.Style("overflow: hidden; margin: 0 -50px; height: 100px; background: #888"))),
			html.Div(ui.Class("wide"), html.Div(ui.Class("l"), css.Style("width: 0; height: 40px")),
				html.P(ui.Text(sentence))),
		),
		"a float inside a span": styled(boxes,
			html.P(ui.Class("wide"), html.Span(html.Span(ui.Class("l", "box")), ui.Text(sentence)), ui.Text(" "+sentence)),
		),
		"a block clears the floats": styled(boxes,
			html.Div(ui.Class("wide"),
				html.Div(ui.Class("l", "box")), html.Div(ui.Class("r", "box"), css.Style("height: 30px")),
				html.P(css.Style("margin: 0"), ui.Text("Beside.")),
				html.P(css.Style("clear: right; margin: 0"), ui.Text("Below the right one.")),
				html.P(css.Style("clear: both; margin: 8px 0"), ui.Text("Below both, with margins.")),
			),
		),
		"lines that do not wrap stay beside the float": styled(boxes,
			html.Div(ui.Class("wide"), css.Style("white-space: nowrap"), html.Div(ui.Class("l", "box")),
				ui.Text(sentence)),
			html.Pre(ui.Class("wide"), css.Style("clear: both"), html.Div(ui.Class("r", "box")),
				ui.Text(sentence+"\n"+sentence)),
			html.Div(ui.Class("wide"), css.Style("clear: both"), html.Div(ui.Class("l", "box")),
				html.Span(css.Style("white-space: nowrap"), ui.Text(sentence))),
		),
		"tab stops beside a float": styled(boxes+` pre { tab-size: 4; width: 300px; clear: both; }`,
			html.Pre(html.Div(ui.Class("l", "box"), css.Style("height: 10px")), ui.Text("a\tb\tc\na\tb\tc\na\tb")),
			html.Pre(css.Style("text-indent: 13px"), html.Div(ui.Class("l", "box")), ui.Text("a\tb\tc")),
			html.Pre(css.Style("direction: rtl"), html.Div(ui.Class("r", "box")), ui.Text("a\tb\tc")),
			html.Pre(html.Div(ui.Class("r", "box")), ui.Text("a\tb\tc")),
		),
		"lines that do not wrap beside a float that leaves no room": styled(boxes+` .t { white-space: nowrap; clear: both; }`,
			html.Div(ui.Class("wide", "t"), html.Div(ui.Class("l", "box"), css.Style("width: 100%")), ui.Text("A title")),
			html.Div(ui.Class("wide", "t"), html.Div(ui.Class("l", "box"), css.Style("width: 120%")), ui.Text("A title")),
			html.Div(ui.Class("wide", "t"), html.Div(ui.Class("r", "box"), css.Style("width: 100%")), ui.Text("A title")),
		),
		"text beside a float in an inline block": styled(boxes+` .ib { display: inline-block; background: #ddd; }`,
			html.Div(html.Div(ui.Class("ib"), html.Div(ui.Text("A word"), html.Div(ui.Class("l"), ui.Text("float"))))),
			html.Div(html.Div(ui.Class("ib"), html.Div(html.Div(ui.Class("l", "box")), html.Span(ui.Text("A word"))))),
			html.Div(html.Div(ui.Class("ib"), html.Div(ui.Class("l", "box")), ui.Text(sentence))),
			html.Div(html.Div(ui.Class("ib"), html.Div(html.Div(ui.Class("r", "box")), ui.Text("A word")))),
		),
		"an inline block in another, in a narrow box": styled(` .ib { display: inline-block; background: #ddd; }`,
			html.Div(css.Style("width: 50px"), html.Div(ui.Class("ib"),
				html.Div(ui.Class("ib"), html.Div(ui.Text("some to wrap over"))),
				html.Div(ui.Text("unbreakable")))),
			html.Div(css.Style("float: left; width: 30px"), html.Div(ui.Class("ib"),
				html.Div(ui.Class("ib"), html.Div(ui.Text("a few words that wrap"))),
				html.Div(html.Div(ui.Class("ib"), ui.Text("anotherlongone"))))),
		),
		"a cleared block that starts with a float": styled(boxes,
			html.Div(ui.Class("wide"), html.Div(ui.Class("l", "box"), css.Style("height: 10px")), ui.Text(sentence)),
			html.Div(ui.Class("wide"), css.Style("clear: both"), html.Div(ui.Class("l", "box")), ui.Text(sentence)),
			html.Div(ui.Class("wide"), css.Style("clear: left; margin-top: 5px"), html.Div(ui.Class("r", "box")),
				ui.Text(sentence)),
		),
		"containers hold their floats or not": styled(boxes+` .held { overflow: hidden; } .root { display: flow-root; }
.frame { border: 2px solid #000; padding: 4px; margin-bottom: 8px; }`,
			html.Div(ui.Class("wide", "frame"), html.Div(ui.Class("l", "box")), ui.Text("Not held.")),
			html.Div(ui.Class("wide", "frame", "held"), html.Div(ui.Class("l", "box")), ui.Text("Held by overflow.")),
			html.Div(ui.Class("wide", "frame", "root"), html.Div(ui.Class("r", "box")), ui.Text("Held by flow-root.")),
			html.Div(ui.Class("wide", "frame"), html.Div(ui.Class("l", "box")), ui.Text("Cleared."),
				html.Div(css.Style("clear: both"))),
		),
		"three floated columns and a footer": styled(`.col { float: left; width: 33.33%; }
.col p { margin: 6px; } .foot { clear: both; border-top: 1px solid #000; }`,
			html.Div(css.Style("width: 420px"),
				html.Div(ui.Class("col"), html.P(ui.Text(sentence))),
				html.Div(ui.Class("col"), html.P(ui.Text("Short."))),
				html.Div(ui.Class("col"), html.P(ui.Text(sentence+" "+sentence))),
				html.Div(ui.Class("foot"), ui.Text("The footer.")),
			),
		),
		"floats shrink to their text and wrap to new rows": styled(`
.tab { float: left; padding: 4px 10px; margin: 0 6px 6px 0; border: 1px solid #000; }
.bar { width: 200px; overflow: hidden; }`,
			html.Div(ui.Class("bar"),
				html.Div(ui.Class("tab"), ui.Text("Home")), html.Div(ui.Class("tab"), ui.Text("Inventory")),
				html.Div(ui.Class("tab"), ui.Text("Quests")), html.Div(ui.Class("tab"), ui.Text("Map")),
				html.Div(ui.Class("tab", "r"), ui.Text("Quit")),
			),
		),
		"a block with its own context stands beside the float": styled(boxes+` .own { overflow: hidden; background: #ccc; }`,
			html.Div(ui.Class("wide"),
				html.Div(ui.Class("l", "box"), css.Style("margin-right: 8px")),
				html.Div(ui.Class("own"), ui.Text(sentence)),
				html.Div(ui.Class("own"), css.Style("width: 200px"), ui.Text("Too wide to stand beside.")),
			),
		),
		"right to left, blocks with their own context beside floats": styled(boxes+`
.own { overflow: hidden; background: #ccc; }
.rtl { direction: rtl; } .s { float: inline-start; } .e { float: inline-end; }`,
			html.Div(ui.Class("wide", "rtl"),
				html.Div(ui.Class("r", "box"), css.Style("margin-left: 8px")),
				html.Div(ui.Class("own"), ui.Text(sentence)),
				html.Div(ui.Class("own"), css.Style("width: 120px; margin-right: 5px"), ui.Text("Narrow.")),
				html.Div(ui.Class("own"), css.Style("width: 200px"), ui.Text("Too wide to stand beside.")),
			),
			html.Div(ui.Class("wide", "rtl"),
				html.Div(ui.Class("l", "box")),
				html.Div(ui.Class("own"), css.Style("width: 100px"), ui.Text("Beside a left float.")),
				html.Div(ui.Class("own"), css.Style("display: flow-root; margin-inline-start: 6px"), ui.Text(sentence)),
			),
			html.Div(ui.Class("wide", "rtl"),
				html.Div(ui.Class("s", "box"), css.Style("height: 30px")),
				html.Div(ui.Class("e", "box"), css.Style("width: 40px")),
				html.Div(css.Style("display: flex; height: 20px; background: #ccc")),
				html.Table(html.Tr(html.Td(ui.Text("a table")))),
				html.Div(ui.Class("own"), css.Style("width: 60px; margin-inline-end: auto"), ui.Text("End.")),
			),
		),
		"right to left, -webkit-left and -webkit-right place blocks": styled(boxes+` .rtl { direction: rtl; }
.k { width: 100px; height: 10px; background: #888; }`,
			html.Div(ui.Class("wide", "rtl"), css.Style("text-align: -webkit-left"), html.Div(ui.Class("k")),
				html.Div(ui.Class("k"), css.Style("margin-left: 10px")), html.Div(ui.Class("k"), css.Style("margin-right: 10px")),
				html.P(css.Style("width: 150px"), ui.Text("Words aligned left."))),
			html.Div(ui.Class("wide"), css.Style("text-align: -webkit-right"), html.Div(ui.Class("k", "rtl")),
				html.Div(ui.Class("rtl"), css.Style("width: 150px; text-align: -webkit-left"), html.Div(ui.Class("k"),
					css.Style("width: 50px")))),
			html.Div(ui.Class("wide", "rtl"), css.Style("text-align: -webkit-center"), html.Div(ui.Class("k")),
				html.Div(ui.Class("k", "l")), html.Div(ui.Class("k"), css.Style("overflow: hidden; width: 60px"))),
		),
		"a word too long for the room beside a float goes below it": styled(boxes,
			html.Div(css.Style("width: 150px"),
				html.Div(ui.Class("l", "box"), css.Style("width: 100px; height: 30px")),
				html.P(css.Style("margin: 0"), ui.Text("Incomprehensibilities are rare.")),
			),
		),
		"floats in nested blocks reach the blocks after": styled(boxes,
			html.Div(ui.Class("wide"),
				html.Div(css.Style("padding-left: 10px"), html.Div(ui.Class("l", "box"), css.Style("height: 70px")),
					ui.Text("First block.")),
				html.Div(css.Style("margin: 0 0 0 20px"), ui.Text(sentence)),
				html.Div(ui.Text(sentence)),
			),
		),
		"every word round two floats": styled(boxes,
			html.Div(ui.Class("wide"),
				html.Div(ui.Class("l", "box"), css.Style("height: 40px")),
				html.Div(ui.Class("r", "box"), css.Style("width: 90px; height: 64px")),
				words("margin: 0", sentence+" "+sentence),
				words("margin: 0; text-align: right", sentence)),
		),
		"every word of a justified text beside a float taller than a line": styled(boxes,
			html.Div(ui.Class("wide"),
				html.Div(ui.Class("l", "box"), css.Style("margin: 0 8px 4px 0")),
				words("margin: 0; text-align: justify; font-size: 20px", sentence+" "+sentence)),
		),
		"a centred column of floats": styled(
			boxes+` .page { width: 300px; margin: 0 auto; } .side { float: right; width: 80px; }`,
			html.Div(css.Style("width: 500px"),
				html.Div(ui.Class("page"),
					html.Div(ui.Class("side"), ui.Text("A side note that wraps.")),
					html.P(css.Style("margin: 0"), ui.Text(sentence+" "+sentence)),
				),
			),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

func TestFloatsInLinesMatchChrome(t *testing.T) {
	const boxes = `.l { float: left; } .r { float: right; }
.box { width: 60px; height: 30px; background: #888; }
.wide { width: 240px; margin: 0; } .rtl { direction: rtl; }`
	box := func(class, style string) *ui.Node { return html.Span(ui.Class(class, "box"), css.Style(style)) }
	cases := map[string]*ui.Document{
		"a left float after text, on the line it falls on": styled(boxes,
			html.P(ui.Class("wide"), ui.Text("Some words "), box("l", ""), ui.Text(" then "+sentence)),
		),
		"a right float after text, on the line it falls on": styled(boxes,
			html.P(ui.Class("wide"), ui.Text("Some words "), box("r", ""), ui.Text(" then "+sentence)),
		),
		"a float too wide for the rest of its line goes below it": styled(boxes,
			html.P(ui.Class("wide"), ui.Text("The quick brown fox jumps "), box("l", "width: 120px"),
				ui.Text(" over "+sentence)),
			html.P(ui.Class("wide"), ui.Text("The quick brown fox jumps "), box("r", "width: 120px"),
				ui.Text(" over "+sentence)),
		),
		"a float on a later line": styled(boxes,
			html.P(ui.Class("wide"), ui.Text(sentence+" Here "), box("l", ""), ui.Text(" "+sentence)),
		),
		"several floats on one line": styled(boxes,
			html.P(ui.Class("wide"), ui.Text("One "), box("l", "width: 40px"), ui.Text(" two "),
				box("l", "width: 30px; height: 20px"), ui.Text(" three "), box("r", "width: 50px"),
				ui.Text(" "+sentence)),
		),
		"floats after text, one fitting and the next not": styled(boxes,
			html.P(ui.Class("wide"), ui.Text("The quick brown fox "), box("l", "width: 50px"),
				box("r", "width: 90px"), ui.Text(" "+sentence)),
		),
		"a float in a block among text and an inline element": styled(boxes,
			html.Div(ui.Class("wide"), ui.Text("Words before "), html.Div(ui.Class("l", "box")),
				ui.Text(" and after "), html.Span(ui.Text("in a span "), box("r", "height: 20px"), ui.Text(" more")),
				ui.Text(" "+sentence)),
		),
		"a float at the end of the text": styled(boxes,
			html.P(ui.Class("wide"), ui.Text("A short line "), box("r", "")),
			html.P(ui.Class("wide"), ui.Text(sentence+" "), box("l", "width: 200px")),
		),
		"a float after a line break": styled(boxes,
			html.P(ui.Class("wide"), ui.Text("First line"), html.Br(), box("l", ""), ui.Text("second line "+sentence)),
		),
		"a float after text beside an earlier float": styled(boxes,
			html.Div(ui.Class("wide"), html.Div(ui.Class("l", "box"), css.Style("height: 50px")),
				html.P(css.Style("margin: 0"), ui.Text("Beside it "), box("r", "width: 40px"), ui.Text(" "+sentence))),
		),
		"right to left, floats after text": styled(boxes,
			html.P(ui.Class("wide", "rtl"), ui.Text("Some words "), box("l", ""), ui.Text(" then "+sentence)),
			html.P(ui.Class("wide", "rtl"), ui.Text("Some words "), box("r", ""), ui.Text(" then "+sentence)),
			html.P(ui.Class("wide", "rtl"), ui.Text("The quick brown fox jumps "), box("r", "width: 120px"),
				ui.Text(" over "+sentence)),
		),
		"floats after text in columns": styled(boxes,
			html.Div(css.Style("columns: 2; column-gap: 12px; width: 300px"),
				html.P(css.Style("margin: 0"), ui.Text("Some words "), box("l", "width: 40px"),
					ui.Text(" then "+sentence+" More "), box("r", "width: 50px; height: 40px"),
					ui.Text(" "+sentence+" "+sentence))),
		),
		"floats after text on a trimmed first line": styled(boxes,
			html.P(ui.Class("wide"), css.Style("text-box: trim-both cap alphabetic; line-height: 24px"),
				ui.Text("Some words "), box("l", ""), ui.Text(" then "+sentence)),
			html.P(ui.Class("wide"), css.Style("text-box: trim-both cap alphabetic; line-height: 24px"),
				ui.Text("The quick brown fox jumps "), box("r", "width: 120px"), ui.Text(" over "+sentence)),
		),
		"every word round a float after text": styled(boxes,
			html.Div(ui.Class("wide"), words("margin: 0", "The quick brown"),
				html.P(css.Style("margin: 0"), html.Span(ui.Text("fox jumps ")), box("l", "width: 70px; height: 40px"),
					html.Span(ui.Text("over the lazy dog, then naps in the warm afternoon sun.")))),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

func TestTextIndentMatchesChrome(t *testing.T) {
	cases := map[string]*ui.Document{
		"the first line starts in": styled(`p { width: 180px; text-indent: 24px; }`,
			html.P(ui.Text(sentence)), html.P(css.Style("text-align: right"), ui.Text(sentence)),
			html.P(css.Style("text-align: center"), ui.Text("Short.")),
		),
		"a percentage of the block's width, and out when negative": styled(`p { width: 200px; margin-left: 40px; }`,
			html.P(css.Style("text-indent: 10%"), ui.Text(sentence)),
			html.P(css.Style("text-indent: -20px"), ui.Text(sentence)),
			html.P(css.Style("text-indent: -9999px; overflow: hidden; height: 20px"), ui.Text("Replaced by a picture")),
		),
		"inherited, and only a block's first line": styled(`div { width: 200px; text-indent: 2em; }`,
			html.Div(ui.Text("An anonymous first line that wraps over two lines."),
				html.P(ui.Text(sentence)), ui.Text("Text after the paragraph is not indented again."),
				html.Span(css.Style("display: inline-block; width: 120px"), ui.Text("An inline-block indents its own."))),
		),
		"shrink-to-fit boxes count it": styled(`span { display: inline-block; text-indent: 30px; border: 1px solid #000; }`,
			html.Div(
				html.Span(ui.Text("Indented")),
				ui.Text(" "),
				html.Span(css.Style("width: min-content"), ui.Text("Two words")),
			),
		),
		"every word of indented lines": styled(`p { width: 180px; }`,
			words("text-indent: 30px", sentence),
			words("text-indent: -12px; text-align: center; padding-left: 20px", sentence),
			html.Div(css.Style("float: right; width: 60px; height: 30px")),
			words("text-indent: 15%; text-align: right", sentence),
		),
		"before an inline-block at the narrowest": styled(
			`div { float: left; clear: left; border: 1px solid; } span { display: inline-block; height: 10px; }`,
			html.Div(css.Style("width: 1px"),
				html.Div(css.Style("text-indent: 30px"), html.Span(css.Style("width: 10px")), ui.Text("\u200b"),
					html.Span(css.Style("width: 20px"))),
				html.Div(css.Style("text-indent: -30px"), html.Span(css.Style("width: 50px")), ui.Text("\u200b"),
					html.Span(css.Style("width: 10px"))),
			),
		),
		"beside a float": styled(`p { width: 200px; text-indent: 20px; margin: 0; }`,
			html.Div(css.Style("float: left; width: 50px; height: 40px")), html.P(ui.Text(sentence)),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
