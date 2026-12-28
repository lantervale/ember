//go:build chrome

package layout_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

// squeezed is build's paragraph at each width from 20px to 150px, so every break it can
// take is taken in one of them.
func squeezed(build func(width string) *ui.Node) []*ui.Node {
	var out []*ui.Node
	for w := 20; w <= 150; w += 3 {
		out = append(out, build(fmt.Sprintf("margin: 2px 0; width: %dpx", w)))
	}
	return out
}

// TestSpacesAZeroWidthSpaceKeepsApartMatchChrome holds the boxes alone to Chrome's: the
// text of ember's lines leaves zero-width spaces out.
func TestSpacesAZeroWidthSpaceKeepsApartMatchChrome(t *testing.T) {
	const zwsp = "\u200b"
	boxed := css.Style("background: #ddd")
	d := page(
		html.P(ui.Text("a"), html.Span(boxed, ui.Text(zwsp+" "+zwsp+" "+zwsp+" "+zwsp)), ui.Text("b")),
		html.P(ui.Text("a"), html.Span(boxed, ui.Text(" "+zwsp+" "+zwsp+" ")), ui.Text("b")),
		html.P(ui.Text("a "+zwsp+" b"), html.Span(boxed, ui.Text("\u00a0\u00a0\u00a0")), ui.Text("c")),
	)
	r := uichrome.Match(t, d, geom.V2(800, 600))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// TestSpacesOfTextThatDoesNotWrapMatchChrome holds each width a tab or a space under
// white-space: pre may wrap at to Chrome's, spaces round it or not.
func TestSpacesOfTextThatDoesNotWrapMatchChrome(t *testing.T) {
	const kept = "white-space: pre; tab-size: 40px; background: #ddd"
	for name, texts := range map[string][3]string{
		"spaces round it":     {"ab ", "\t", " cd"},
		"no space round it":   {"ab", "\t", "cd"},
		"words in its text":   {"ab ", "c\td", " ef"},
		"two in a row":        {"ab ", "\t\t", " cd"},
		"kept spaces with it": {"ab ", "  \t", " cd"},
		"kept spaces, a word": {"ab ", "  c", " de"},
		"kept spaces alone":   {"ab", "   ", "cd"},
	} {
		t.Run(name, func(t *testing.T) {
			d := page(squeezed(func(width string) *ui.Node {
				return html.P(
					css.Style(width),
					ui.Text(texts[0]),
					html.Span(css.Style(kept), ui.Text(texts[1])),
					ui.Text(texts[2]),
				)
			})...)
			r := uichrome.Match(t, d, geom.V2(800, 1800))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

// TestASpaceAfterKeptOnesMatchesChrome holds the text after a space that follows spaces
// kept by each white-space, at each width the line may break at.
func TestASpaceAfterKeptOnesMatchesChrome(t *testing.T) {
	for _, kept := range []string{"pre", "pre-wrap", "break-spaces", "nowrap"} {
		t.Run(kept, func(t *testing.T) {
			d := page(squeezed(func(width string) *ui.Node {
				return html.P(
					css.Style(width),
					ui.Text("ab"),
					html.Span(css.Style("background: #ddd; white-space: "+kept), ui.Text("c  ")),
					html.Span(css.Style("background: #eee"), ui.Text(" de")),
				)
			})...)
			r := uichrome.Match(t, d, geom.V2(800, 1800))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}

func TestSpacesAtLineEdgesMatchChrome(t *testing.T) {
	const padded = "padding: 0 5px; border: 1px solid #888; margin: 0 3px"
	// Chrome gives a span that paints nothing of its own a rectangle per child on a line,
	// not one per line; a background makes it a box.
	const boxed = "background: #ddd"
	cases := map[string]*ui.Document{
		"a leading space at the line's start": page(
			html.P(html.Span(ui.Text("  lead")), ui.Text(" after")),
			html.P(html.Span(css.Style(padded), ui.Text("  lead")), ui.Text(" after")),
		),
		"a trailing space at the line's end": page(
			html.P(ui.Text("before "), html.Span(ui.Text("trail   "))),
			html.P(ui.Text("before "), html.Span(css.Style(padded), ui.Text("trail   "))),
			html.P(ui.Text("before "), html.Span(ui.Text("trail")), ui.Text(" ")),
			html.P(ui.Text("before "), html.Span(ui.Text("trail ")), ui.Text(" "), html.Span(ui.Text(" "))),
		),
		"both": page(
			html.P(html.Span(ui.Text(" both "))),
			html.P(html.Span(css.Style(padded), ui.Text(" both "))),
			html.Div(html.Span(ui.Text(" one ")), html.Span(ui.Text(" two "))),
		),
		"in the middle of a line": page(
			html.P(ui.Text("a"), html.Span(ui.Text(" mid ")), ui.Text("b")),
			html.P(ui.Text("a "), html.Span(ui.Text(" mid ")), ui.Text(" b")),
			html.P(ui.Text("a"), html.Span(css.Style(padded), ui.Text(" mid ")), ui.Text("b")),
			html.P(ui.Text("a"), html.Span(ui.Text("mid ")), html.Span(ui.Text(" next ")), ui.Text("b")),
		),
		"nested spans": page(
			html.P(html.Span(ui.Text(" "), html.Span(ui.Text(" in ")), ui.Text(" "))),
			html.P(html.Span(html.Span(html.Span(ui.Text(" deep "))))),
			html.P(html.Span(css.Style(padded), ui.Text(" out "), html.Span(css.Style(padded), ui.Text(" in ")))),
			html.P(ui.Text("a "), html.Span(css.Style(boxed), ui.Text("out "), html.Span(ui.Text("in "))), ui.Text("b"),
				html.Span(css.Style(boxed), ui.Text(" c "), html.Span(ui.Text(" d ")))),
		),
		"a trailing space at a soft wrap": page(squeezed(func(width string) *ui.Node {
			return html.P(css.Style(width), ui.Text("aaa "), html.Span(ui.Text(" bbb ccc ")), ui.Text("ddd eee"))
		})...),
		"a leading space at a soft wrap": page(squeezed(func(width string) *ui.Node {
			return html.P(css.Style(width), ui.Text("aaa"), html.Span(ui.Text(" bbb ccc")), ui.Text(" ddd"),
				html.Span(css.Style("padding: 0 4px"), ui.Text(" eee ")), ui.Text("fff"))
		})...),
		"only white space": page(
			html.P(ui.Text("a"), html.Span(ui.Text(" ")), ui.Text("b")),
			html.P(html.Span(ui.Text(" ")), ui.Text("b")),
			html.P(ui.Text("a"), html.Span(ui.Text("  "))),
			html.P(ui.Text("a"), html.Span(css.Style(padded), ui.Text("  "))),
			html.P(ui.Text("a "), html.Span(ui.Text(" ")), ui.Text(" b")),
			html.P(ui.Text("a"), html.Span(html.Span(ui.Text(" "))), html.Span(ui.Text(" "))),
		),
		"pre": page(
			html.Div(css.Style("white-space: pre"), html.Span(ui.Text("  pre  "))),
			html.Div(css.Style("white-space: pre"), ui.Text("a"), html.Span(ui.Text("  pre  ")), ui.Text("b")),
			html.Div(html.Span(css.Style("white-space: pre"), ui.Text("  pre  "))),
		),
		"pre-wrap": page(
			html.Div(css.Style("white-space: pre-wrap"), html.Span(css.Style(boxed), ui.Text("  kept  "))),
			html.Div(css.Style("white-space: pre-wrap"), ui.Text("a"), html.Span(ui.Text("  kept  ")), ui.Text("b")),
			html.Div(html.Span(css.Style("white-space: pre-wrap; "+boxed), ui.Text("  kept  "))),
		),
		"pre-line and nowrap": page(
			html.Div(css.Style("white-space: pre-line"), html.Span(css.Style(boxed), ui.Text("  one  \n  two  "))),
			html.Div(css.Style("white-space: nowrap"), html.Span(ui.Text("  one  ")), html.Span(ui.Text("  two  "))),
		),
		"an inline-block shrinks to fit": page(
			html.Div(html.Div(css.Style("display: inline-block; border: 1px solid"), html.Span(ui.Text(" shrink ")))),
			html.Div(html.Div(css.Style("display: inline-block; border: 1px solid"),
				ui.Text("a "), html.Span(ui.Text(" shrink to fit ")), ui.Text(" "))),
			html.Div(css.Style("display: flex"), html.Div(html.Span(ui.Text(" item "))), html.Div(html.Span(ui.Text(" item ")))),
			html.Div(css.Style("width: min-content; border: 1px solid"), html.Span(ui.Text(" two words "))),
			html.Div(css.Style("float: left; border: 1px solid"), html.Span(css.Style(padded), ui.Text(" floated "))),
			html.Div(css.Style("clear: left; width: min-content"),
				ui.Text("aaa"), html.Span(css.Style("padding-left: 20px"), ui.Text(" b"))),
			html.Div(css.Style("width: min-content"),
				ui.Text("a "), html.Span(css.Style("padding-right: 30px"), ui.Text("b ")), ui.Text("c")),
			html.Div(css.Style("width: min-content"),
				ui.Text("a "), html.Span(css.Style("padding: 0 30px"), ui.Text(" b ")), ui.Text(" c")),
		),
		"text-align": page(
			html.P(css.Style("text-align: right"), html.Span(ui.Text(" right "))),
			html.P(css.Style("text-align: center"), html.Span(ui.Text(" center "))),
			html.P(
				css.Style("text-align: right; width: 90px"),
				ui.Text("aaa "),
				html.Span(ui.Text(" bbb ccc ")),
				ui.Text("ddd eee"),
			),
			html.P(css.Style("text-align: center; width: 90px"), ui.Text("aaa "), html.Span(ui.Text(" bbb ccc ")),
				ui.Text("ddd eee")),
			html.P(css.Style("text-align: justify; width: 90px"), ui.Text("aaa "), html.Span(ui.Text(" bbb ccc ")),
				ui.Text("ddd eee "), html.Span(ui.Text(" fff ggg hhh ")), ui.Text("iii")),
			html.P(css.Style("text-align: justify; width: 120px"), html.Span(ui.Text(" "+sentence+" "))),
		),
		"a link alone in a list item": page(
			html.Div(css.Style("width: 200px"),
				html.Div(html.Span(ui.Text("\n\t\t\t\t\tView All Designs\t\t\t\t"))),
				html.Div(html.Span(ui.Text("\n\t\t\t\t\tCSS Resources\t\t\t\t")), ui.Text("\n\t\t\t")),
				html.Div(ui.Text("\n\t\t\t"), html.Span(ui.Text("\n\t\t\t\t\tFAQ\t\t\t\t")), ui.Text("\n\t\t\t"))),
		),
		"beside a float": styled(".l { float: left; width: 60px; height: 50px; }",
			html.Div(css.Style("width: 200px"), html.Div(ui.Class("l")),
				html.P(css.Style("margin: 0"), html.Span(ui.Text(" aaa bbb ")), html.Span(ui.Text(" ccc ddd eee fff ")),
					ui.Text("ggg hhh "), html.Span(ui.Text(" iii jjj kkk lll mmm nnn ")))),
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
