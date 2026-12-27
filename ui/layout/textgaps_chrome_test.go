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

func TestTextSpacingAndShiftsMatchChrome(t *testing.T) {
	slab := func(h string) ui.Arg { return html.Label(css.Style("height: " + h)) }
	shifted := func(outer, inner string, held ...ui.Arg) *ui.Node {
		return html.P(ui.Text("x"), html.Span(css.Style("vertical-align: "+outer), ui.Text("y"),
			html.Span(append([]ui.Arg{css.Style(inner), ui.Text("z")}, held...)...)))
	}
	const slabs = "p { font-size: 20px; line-height: 30px; margin: 0 } " +
		"p label { display: inline-block; width: 10px; background: #888; }"
	cases := map[string]*ui.Document{
		"spaces Go lacks": page(
			html.P(html.Span(ui.Text("a\u2003b\u2009c\u2002d\u2004e\u2005f\u2006g"))),
			html.P(html.Span(ui.Text("h\u2000i\u2001j\u2007k\u2008l\u200am\u202fn\u205fo"))),
			html.P(css.Style("font-size: 24px"), html.Span(ui.Text("1\u20032\u20093"))),
			html.P(html.Span(ui.Text("w\u3000x"))),
			html.P(css.Style("font-weight: bold"), html.Span(ui.Text("q\u2003r\u2009s"))),
			html.P(css.Style("font-family: Go Mono; font-style: italic"), html.Span(ui.Text("t\u2003u\u2009v"))),
		),
		"word-spacing on a block's first space": page(
			html.Div(css.Style("word-spacing: 10px"), html.Span(css.Style("white-space: pre"), ui.Text(" a b"))),
			html.Div(css.Style("word-spacing: 10px"), html.Span(css.Style("white-space: pre"), ui.Text("  a"))),
			html.Div(css.Style("word-spacing: 10px"), ui.Text("x"), html.Span(css.Style("white-space: pre"), ui.Text(" a"))),
			html.Div(css.Style("word-spacing: 10px; white-space: pre"), ui.Text(" a b ")),
			html.Div(css.Style("word-spacing: 10px"), ui.Text(" "), html.Span(css.Style("white-space: pre"), ui.Text(" a"))),
			html.Div(css.Style("word-spacing: 10px; white-space: pre-wrap"), ui.Text(" a b")),
			html.Div(css.Style("word-spacing: 10px; white-space: pre"), html.Span(ui.Text(" a b"))),
			html.Div(css.Style("word-spacing: 10px"),
				html.Span(css.Style("white-space: pre-wrap; background: #ddd"), ui.Text(" a b"))),
			html.Div(css.Style("word-spacing: 10px; white-space: pre"),
				html.Span(css.Style("white-space: normal"), ui.Text("x")), ui.Text(" a")),
			html.Div(css.Style("word-spacing: 10px; white-space: pre"), ui.Text("a\n b")),
		),
		"a top or bottom box holding a shifted one": aligning(slabs,
			shifted("top", "vertical-align: 12px", slab("50px")),
			shifted("top", "vertical-align: 12px", slab("10px")),
			shifted("top", "vertical-align: 12px"),
			shifted("top", "vertical-align: 30px"),
			shifted("top", "", slab("50px")),
			shifted("top", "vertical-align: -12px", slab("50px")),
			shifted("bottom", "vertical-align: -12px", slab("50px")),
			shifted("bottom", "vertical-align: 12px", slab("50px")),
			shifted("top", "vertical-align: 12px", html.Span(ui.Text("w"), slab("10px"))),
			shifted("top", "vertical-align: 12px", html.Span(css.Style("vertical-align: 5px"), ui.Text("w"), slab("10px"))),
			shifted("top", "vertical-align: 12px; padding: 2px; border: 1px solid"),
			shifted("top", "vertical-align: 12px; background: #ddd"),
			shifted("top", "vertical-align: 12px; font-size: 30px", slab("10px")),
			shifted("top", "vertical-align: sub", slab("10px")),
			shifted("bottom", "vertical-align: super; margin: 0 3px"),
			html.P(ui.Text("x"), html.Span(css.Style("vertical-align: top"), ui.Text("y"),
				html.Span(ui.Text("v"), html.Span(css.Style("vertical-align: 12px"), ui.Text("z"), slab("10px"))))),
			html.P(ui.Text("x"), html.Span(css.Style("vertical-align: top"), ui.Text("y"),
				html.Label(css.Style("height: 60px; vertical-align: 15px")))),
			html.P(ui.Text("x"), html.Span(css.Style("vertical-align: bottom"), ui.Text("y"),
				html.Span(css.Style("vertical-align: sub; font-size: 40px"), ui.Text("z")))),
		),
		"centred lines ending in spans": page(
			html.P(css.Style("width: 300px; text-align: center"), ui.Text("Centred text "), html.Span(ui.Text("ends here"))),
			html.P(css.Style("width: 300px; text-align: center"), ui.Text("Centred "),
				html.Span(css.Style("font-weight: bold"), ui.Text("bold end "))),
			html.P(css.Style("width: 140px; text-align: center"), ui.Text("one two three "),
				html.Span(css.Style("background: #ddd"), ui.Text("four five six seven ")), ui.Text("eight")),
			html.P(css.Style("width: 140px; text-align: center"), html.Span(ui.Text("one two three four five six seven "))),
			html.P(css.Style("width: 140px; text-align: center; letter-spacing: 2px"), ui.Text("one two "),
				html.Span(ui.Text("three four five"))),
			html.P(css.Style("width: 140px; text-align: center"), ui.Text("one two "),
				html.Span(css.Style("padding: 0 4px; border: 1px solid"), ui.Text("three four five six"))),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 1000))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			matchText(t, d, geom.V2(800, 1000))
			if name != "a top or bottom box holding a shifted one" {
				// Chrome gives a span holding one that makes a box of its own a
				// rectangle per child, not a box.
				matchSpanFragments(t, d, geom.V2(800, 1000))
			}
		})
	}
}
