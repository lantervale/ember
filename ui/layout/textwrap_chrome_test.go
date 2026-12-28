//go:build chrome

package layout_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

const (
	shortText  = "Lantern light on the old stone walls"
	middleText = "A lantern of brass swings over the gate, its light falling on the old stone walls of the keep."
	longText   = "The quick brown fox jumps over the lazy dog, then naps in the warm afternoon sun while the " +
		"farmer counts his sheep twice, loses count, and starts all over again from the very first one."
)

func TestTextWrapBalanceBreaksAsChrome(t *testing.T) {
	cases := map[string]*ui.Document{
		"short paragraphs": page(
			html.H1(css.Style("width: 300px; text-wrap: balance"), ui.Text("A heading that wraps onto two lines")),
			html.P(css.Style("width: 200px; text-wrap: balance"), ui.Text(shortText)),
			html.P(css.Style("width: 140px; text-wrap: balance"), ui.Text(middleText)),
			html.P(css.Style("width: 260px; text-wrap: balance"), ui.Text(middleText)),
			html.P(css.Style("width: 90px; text-wrap: balance"), ui.Text("one two three")),
		),
		"few breaks bisected": page(
			html.P(css.Style("width: 120px; text-wrap: balance"), ui.Text("Lanterns everywhere glowing")),
			html.P(css.Style("width: 100px; text-wrap: balance"), ui.Text("Supercalifragilistic expialidocious")),
		),
		"a word too long for the balanced width": page(
			html.P(css.Style("width: 150px; text-wrap: balance; overflow-wrap: break-word"),
				ui.Text("Supercalifragilistic days")),
			html.P(css.Style("width: 90px; text-wrap: balance; overflow-wrap: break-word"),
				ui.Text("Supercalifragilistic "+shortText)),
		),
		"beside a float": page(
			html.Div(css.Style("width: 260px; text-wrap: balance"),
				html.Div(css.Style("float: left; width: 60px; height: 30px")), ui.Text(middleText)),
			html.Div(css.Style("width: 260px; text-wrap: balance; clear: both"),
				html.Div(css.Style("float: right; width: 60px; height: 30px")), ui.Text(middleText)),
			html.Div(css.Style("width: 260px; text-wrap: balance; clear: both"),
				html.Div(css.Style("float: left; width: 60px; height: 200px")), ui.Text(middleText)),
			html.P(css.Style("width: 260px; text-wrap: balance; clear: both"), ui.Text(middleText)),
		),
		"beside a float Chrome does not balance round": page(
			html.Div(css.Style("width: 260px; text-wrap: balance"),
				html.Div(css.Style("float: left; width: 60px; height: 30px")), ui.Text(middleText),
				html.Span(css.Style("vertical-align: super"), ui.Text(" raised"))),
			html.Div(css.Style("width: 260px; text-wrap: balance; clear: both"),
				html.Div(css.Style("float: left; width: 20px; height: 40px")),
				html.Div(css.Style("float: left; width: 60px; height: 15px")), ui.Text(middleText)),
		),
		"under a first line": styled(".led::first-line { word-spacing: 12px }",
			html.P(ui.Class("led"), css.Style("width: 260px; text-wrap: balance"), ui.Text(middleText)),
			html.P(ui.Class("led"), css.Style("width: 200px; text-wrap: balance"), ui.Text(shortText)),
		),
		"too long to balance": page(
			html.P(css.Style("width: 120px; text-wrap: balance"), ui.Text(longText)),
			html.P(css.Style("width: 220px; text-wrap: balance"), ui.Text(longText+" "+longText)),
		),
		"aligned": page(
			html.P(css.Style("width: 220px; text-wrap: balance; text-align: center"), ui.Text(middleText)),
			html.P(css.Style("width: 220px; text-wrap: balance; text-align: right"), ui.Text(middleText)),
			html.P(css.Style("width: 220px; text-wrap: balance; text-align: center"),
				ui.Text("Lanterns everywhere glowing at dusk")),
			html.P(css.Style("width: 220px; text-wrap: balance; text-align: justify"), ui.Text(middleText)),
		),
		"indented": page(
			html.P(css.Style("width: 200px; text-wrap: balance; text-indent: 30px"), ui.Text(middleText)),
		),
		"spans": page(
			html.P(css.Style("width: 200px; text-wrap: balance"), ui.Text("A lantern of "),
				html.Span(css.Style("font-weight: bold; padding: 0 6px; border: 1px solid"), ui.Text("polished brass")),
				ui.Text(" swings over the gate of the keep.")),
			html.P(css.Style("width: 180px; text-wrap: balance"), ui.Text("Big "),
				html.Span(css.Style("font-size: 24px"), ui.Text("and small words")), ui.Text(" share a line or two.")),
		),
		"forced breaks": page(
			html.P(css.Style("width: 200px; text-wrap: balance"), ui.Text(middleText), html.Br(), ui.Text(middleText)),
			html.P(css.Style("width: 200px; text-wrap: balance; white-space: pre-line"),
				ui.Text("Short first line\n"+middleText)),
		),
		"inherited": page(
			html.Div(css.Style("text-wrap: balance; width: 240px"),
				html.P(ui.Text(middleText)), html.P(css.Style("text-wrap: wrap"), ui.Text(middleText))),
		),
		"shrink to fit": page(
			html.Div(css.Style("display: inline-block; max-width: 250px; text-wrap: balance"), ui.Text(middleText)),
			html.Div(css.Style("display: flex; width: 300px"),
				html.Div(css.Style("text-wrap: balance"), ui.Text(middleText))),
		),
		"a sweep of widths": sweep("balance"),
		"letter-spacing": page(
			html.P(css.Style("width: 220px; text-wrap: balance; letter-spacing: 1px; word-spacing: 3px"), ui.Text(middleText)),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			matchText(t, d, geom.V2(800, 600))
			matchSpanFragments(t, d, geom.V2(800, 600))
		})
	}
}

func TestTextWrapPrettyBreaksAsChrome(t *testing.T) {
	cases := map[string]*ui.Document{
		"a short last line": page(
			html.P(
				css.Style("width: 200px; text-wrap: pretty"),
				ui.Text("The keep's lantern swings over the gate all night long"),
			),
			html.P(css.Style("width: 150px; text-wrap: pretty"), ui.Text(middleText)),
			html.P(css.Style("width: 230px; text-wrap: pretty"), ui.Text(middleText)),
			html.P(css.Style("width: 170px; text-wrap: pretty"), ui.Text(sentence)),
		),
		"long paragraphs": page(
			html.P(css.Style("width: 160px; text-wrap: pretty"), ui.Text(longText)),
			html.P(css.Style("width: 210px; text-wrap: pretty"), ui.Text(longText)),
			html.P(css.Style("width: 250px; text-wrap: pretty"), ui.Text(longText+" "+longText)),
		),
		"forced breaks": page(
			html.P(css.Style("width: 150px; text-wrap: pretty"), ui.Text(middleText), html.Br(), ui.Text(middleText)),
		),
		"justified and indented": page(
			html.P(css.Style("width: 150px; text-wrap: pretty; text-align: justify"), ui.Text(middleText)),
			html.P(css.Style("width: 150px; text-wrap: pretty; text-indent: 2em"), ui.Text(middleText)),
		),
		"spans": page(
			html.P(css.Style("width: 160px; text-wrap: pretty"), ui.Text("A lantern of "),
				html.Span(css.Style("font-weight: bold; padding: 0 6px"), ui.Text("polished brass")),
				ui.Text(" swings over the gate of the keep all night.")),
		),
		"a sweep of widths": sweep("pretty"),
		"a last word too long to move": page(
			html.P(css.Style("width: 120px; text-wrap: pretty"), ui.Text("Lanterns glow over walls tonight")),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			matchText(t, d, geom.V2(800, 600))
			matchSpanFragments(t, d, geom.V2(800, 600))
		})
	}
}

// sweep is a page of paragraphs of every length of text, each at widths
// from narrow to wide, under text-wrap-style wrap.
func sweep(wrap string) *ui.Document {
	texts := []string{shortText, sentence, middleText, longText, "Gate keep wall tower moat bridge yard hall",
		"An old, old lantern-maker's shop sells lanterns: tin, brass, iron and glass ones."}
	var ps []*ui.Node
	for i, text := range texts {
		for w := 70 + 13*i; w < 420; w += 47 {
			ps = append(ps, html.P(css.Style(fmt.Sprintf("width: %dpx; text-wrap: %s; margin: 0", w, wrap)), ui.Text(text)))
		}
	}
	return page(ps...)
}

const soft = "Lan\u00adtern\u00admakers il\u00adlu\u00admi\u00adnate ex\u00adtra\u00adordi\u00adnar\u00adily " +
	"lu\u00admi\u00adnous " +
	"ca\u00adthe\u00addrals."

func TestSoftHyphensBreakAsChrome(t *testing.T) {
	cases := map[string]*ui.Document{
		"manual": page(
			html.P(css.Style("width: 90px"), ui.Text(soft)),
			html.P(css.Style("width: 130px"), ui.Text(soft)),
			html.P(css.Style("width: 400px"), ui.Text(soft)),
		),
		"none":                    page(html.P(css.Style("width: 90px; hyphens: none"), ui.Text(soft))),
		"auto without a language": page(html.P(css.Style("width: 110px; hyphens: auto"), ui.Text(soft))),
		"hyphenate-character": page(
			html.P(css.Style("width: 100px; hyphenate-character: '='"), ui.Text(soft)),
			html.P(css.Style("width: 100px; hyphenate-character: '\\2013\\2013'"), ui.Text(soft)),
			html.P(css.Style("width: 100px; hyphenate-character: ''"), ui.Text(soft)),
		),
		"spans": page(
			html.P(css.Style("width: 80px"), ui.Text("Lan\u00ad"), html.Span(css.Style("font-weight: bold"),
				ui.Text("tern\u00admakers")), ui.Text(" il\u00adlu\u00admi\u00adnate")),
		),
		"aligned and balanced": page(
			html.P(css.Style("width: 120px; text-align: right"), ui.Text(soft)),
			html.P(css.Style("width: 120px; text-align: justify"), ui.Text(soft)),
			html.P(css.Style("width: 160px; text-wrap: balance"), ui.Text(soft)),
			html.P(css.Style("width: 120px; text-wrap: pretty"), ui.Text(soft)),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			matchText(t, d, geom.V2(800, 600))
			if name != "spans" {
				// Chrome gives a span's hyphen a rect of its own, an artefact of the
				// fragment it makes for it, not a box.
				matchSpanFragments(t, d, geom.V2(800, 600))
			}
		})
	}
}

func TestTextBoxTrimsAsChrome(t *testing.T) {
	box := "background: #eee; margin: 4px 0; "
	cases := map[string]*ui.Document{
		"edges": page(
			html.P(css.Style(box+"text-box: trim-both cap alphabetic"), ui.Text("Cap to baseline")),
			html.P(css.Style(box+"text-box: trim-both ex alphabetic"), ui.Text("Ex to baseline")),
			html.P(css.Style(box+"text-box: trim-both text"), ui.Text("Text to text")),
			html.P(css.Style(box+"text-box-trim: trim-both"), ui.Text("Auto")),
			html.P(css.Style(box+"text-box: trim-both cap text"), ui.Text("Cap to text")),
		),
		"one end": page(
			html.P(css.Style(box+"text-box: trim-start cap alphabetic"), ui.Text("Start only")),
			html.P(css.Style(box+"text-box: trim-end cap alphabetic"), ui.Text("End only")),
		),
		"line heights and lines": page(
			html.P(css.Style(box+"line-height: 2; width: 120px; text-box: trim-both cap alphabetic"), ui.Text(sentence)),
			html.P(css.Style(box+"line-height: 10px; text-box: trim-both cap alphabetic"), ui.Text("Tight")),
			html.H1(css.Style(box+"text-box: trim-both cap alphabetic"), ui.Text("A heading")),
			html.P(css.Style(box+"font-size: 30px; line-height: 1.5; text-box: trim-both ex alphabetic"),
				ui.Text("Big "), html.Span(css.Style("font-size: 12px"), ui.Text("small"))),
		),
		"padding and borders": page(
			html.Div(css.Style(box+"padding: 10px; border: 2px solid; text-box: trim-both cap alphabetic"),
				ui.Text("Padded")),
			html.Button(css.Style("text-box: trim-both cap alphabetic; padding: 8px 12px"), ui.Text("Button")),
		),
		"blocks inside": page(
			html.Div(css.Style(box+"text-box: trim-both cap alphabetic"),
				html.P(css.Style("margin: 0"), ui.Text("First child")), html.P(css.Style("margin: 0"), ui.Text("Last child"))),
			html.Div(css.Style(box+"text-box: trim-both cap alphabetic"),
				html.Div(css.Style("padding-top: 1px"), ui.Text("Padded child")), html.Div(ui.Text("Last"))),
		),
		"inline boxes": page(
			html.P(ui.Text("A "), html.Span(css.Style("background: #ccc; text-box: trim-both cap alphabetic"),
				ui.Text("trimmed span")), ui.Text(" in a line")),
		),
		"inherited edge, trim not": page(
			html.Div(css.Style("text-box-edge: cap alphabetic"),
				html.P(css.Style(box+"text-box-trim: trim-both"), ui.Text("Edge from the parent"))),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			matchText(t, d, geom.V2(800, 600))
		})
	}
}

func TestTextBoxTrimsBeyondBlocksAsChrome(t *testing.T) {
	box := "background: #eee; margin: 4px 0; "
	trim := "text-box: trim-both cap alphabetic; "
	cols := "column-count: 2; width: 300px; "
	long := sentence + " " + sentence
	item := func(s string) *ui.Node { return html.Div(css.Style("background: #ccc"), ui.Text(s)) }
	float := func(style, s string) *ui.Node {
		return html.Div(css.Style("float: left; background: #ccc; "+style), ui.Text(s))
	}
	para := func(style, s string) *ui.Node { return html.P(css.Style("margin: 0; "+style), ui.Text(s)) }
	cases := map[string]*ui.Document{
		"flex": page(
			html.Div(css.Style(box+trim+"display: flex; gap: 8px"), item("One"), item("Two lines of text in an item")),
			html.Div(css.Style(box+trim+"display: flex; flex-direction: column"), item("First"), item("Last")),
			html.Div(css.Style(box+trim+"display: flex; align-items: baseline"),
				html.Div(css.Style("font-size: 30px"), ui.Text("Big")), item("small")),
			html.Div(css.Style(box+trim+"display: flex"), ui.Text("Anonymous item")),
		),
		"grid": page(
			html.Div(css.Style(box+trim+"display: grid; grid-template-columns: 1fr 1fr"),
				item("A"), item("B"), item("C"), item("D")),
		),
		"block round flex and grid": page(
			html.Div(css.Style(box+trim), html.Div(css.Style("display: flex"), item("Flex child"))),
			html.Div(css.Style(box+trim), html.Div(css.Style("display: grid"), item("Grid child"))),
		),
		"text between blocks": page(
			html.Div(css.Style(box+trim), para("", "First"), ui.Text("Between"), para("", "Last")),
		),
		"table": page(
			html.Table(html.Tr(html.Td(css.Style("background: #ccc; "+trim), ui.Text("Cell")),
				html.Td(css.Style("background: #ccc"), ui.Text("Other")))),
			html.Table(css.Style(box+trim), html.Tr(html.Td(ui.Text("Table trimmed")))),
			html.Div(css.Style(box+trim), html.Table(html.Tr(html.Td(ui.Text("Table in a block"))))),
		),
		"columns": page(
			html.Div(css.Style(box+trim+cols), ui.Text(sentence)),
			html.Div(css.Style(box+"text-box: trim-start cap alphabetic; "+cols), ui.Text(sentence)),
			html.Div(css.Style(box+"text-box: trim-end cap alphabetic; "+cols), ui.Text(sentence)),
			html.Div(css.Style(box+trim+"column-count: 3; width: 400px"), ui.Text(long)),
			html.Div(css.Style(box+"text-box: trim-both ex alphabetic; line-height: 2; "+cols), ui.Text(long)),
		),
		"columns of blocks": page(
			html.Div(css.Style(box+trim+cols), para("", sentence), para("", "Last")),
			html.Div(css.Style(box+"text-box: trim-start cap alphabetic; "+cols), para("", sentence), para("", "Last")),
			html.Div(css.Style(box+trim+"column-count: 3; width: 400px"), para("", sentence), para("", sentence)),
			html.Div(css.Style(box+trim+cols), para("margin-bottom: 10px", sentence), para("", sentence)),
			html.Div(css.Style(box+trim+cols), para("", sentence), para("padding-top: 6px", sentence)),
		),
		"columns of a set height": page(
			html.Div(css.Style(box+trim+cols+"height: 100px"), ui.Text(long)),
		),
		"first float": page(
			html.Div(css.Style(box+trim), float("", "Float"), ui.Text("After the float")),
			html.Div(css.Style(box+trim), html.Div(css.Style("float: right; background: #ccc"), ui.Text("Float")),
				ui.Text("After the float")),
			html.Div(css.Style(box+trim), float("width: 50px", "Float of lines"), ui.Text("After")),
			html.Div(css.Style(box+trim), float("margin-top: 5px", "Float"), ui.Text("After")),
			html.Div(css.Style(box+trim), float("", "One"), float("", "Two"), ui.Text("After")),
		),
		"floats among the lines": page(
			html.Div(css.Style(box+trim+"width: 200px"), ui.Text("Before "), float("", "Float"), ui.Text(sentence)),
			html.Div(css.Style(box+trim), html.Div(html.Span(css.Style("float: left; background: #ccc"), ui.Text("Float")),
				ui.Text("In a block"))),
			html.Div(css.Style(box+trim), html.Span(ui.Text("A "),
				html.Span(css.Style("float: left; background: #ccc"), ui.Text("Float")), ui.Text("in a span"))),
			html.Div(css.Style(box+trim), float("", "Float"), para("", "A paragraph")),
		),
		"first inline block": page(
			html.Div(css.Style(box+trim),
				html.Span(css.Style("display: inline-block; background: #ccc; width: 60px"), ui.Text("Inline block lines")),
				ui.Text(" after")),
			html.Div(css.Style(box+trim),
				html.Span(css.Style("display: inline-block; background: #ccc; font-size: 30px"), ui.Text("Big")),
				ui.Text(" after")),
			html.Div(css.Style(box+trim), html.Span(css.Style("display: inline-flex; background: #ccc"), ui.Text("Flex"))),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			matchText(t, d, geom.V2(800, 600))
		})
	}
}

// spanned is text with each word in a span of its own, so the boxes show
// which line each word stands on.
func spanned(style, text string) *ui.Node {
	args := []ui.Arg{css.Style(style)}
	for i, w := range strings.Fields(text) {
		if i > 0 {
			args = append(args, ui.Text(" "))
		}
		args = append(args, html.Span(ui.Text(w)))
	}
	return html.P(args...)
}

func TestVerticalLinesWrapAsChrome(t *testing.T) {
	cases := map[string]*ui.Document{
		"balance": page(
			spanned("writing-mode: vertical-rl; height: 200px; text-wrap: balance", shortText),
			spanned("writing-mode: vertical-lr; height: 260px; text-wrap: balance", middleText),
		),
		"pretty": page(
			spanned("writing-mode: vertical-rl; height: 200px; text-wrap: pretty",
				"The keep's lantern swings over the gate all night long"),
		),
		"soft hyphens": page(
			html.P(css.Style("writing-mode: vertical-rl; height: 90px"), ui.Text(soft)),
			html.P(css.Style("writing-mode: vertical-rl; height: 100px; hyphenate-character: '='"), ui.Text(soft)),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
