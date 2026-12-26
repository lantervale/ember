// A selection against Chrome's: made as the page starts, here by
// Document.Select and there by the script the export carries, from the
// middle of a paragraph to the middle of another, over wrapped lines, a
// br, an empty line's end, inline elements with their own ::selection, a
// rule that sets the text's colour alone, text user-select: none leaves
// out, two columns, a table and a scrolled box. Every ::selection colour
// is the page's own, so no machine's highlight colour shows.
package main

import (
	"strings"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
html { background-color: #fff; user-select: text; }
body { margin: 0; padding: 12px; font-size: 14px; line-height: 20px; color: #2b2722; }
::selection { background-color: #ffd54a; color: #1a1a1a; }
p { margin: 0 0 10px; }
h2 { margin: 0 0 8px; font-size: 20px; line-height: 26px; }
.own::selection { background-color: #3c6fb0; color: #ffffff; }
.ink::selection { color: #b0493c; }
.none { user-select: none; color: #8a8378; }
.big { font-size: 22px; }
.cols { column-count: 2; column-gap: 24px; column-rule: 1px solid #8a8378; margin-bottom: 10px; }
.cols p { margin: 0 0 6px; }
.just { text-align: justify; }
table { border-collapse: collapse; margin-bottom: 10px; }
td { border: 1px solid #8a8378; padding: 2px 8px; }
.scroller { height: 50px; overflow: auto; border: 1px solid #8a8378; padding: 2px 6px; margin-bottom: 10px; }
`

const sentence = "The quick brown fox jumps over the lazy dog, then naps in the warm afternoon sun."

func prose(n int) string { return strings.TrimSpace(strings.Repeat(sentence+" ", n)) }

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"selection.css": {Data: []byte(sheet)}}, "selection.css"))
	first := html.P(ui.Text(prose(2)))
	last := html.P(ui.Text(prose(1)))
	d.Body().Append(
		html.H2(ui.Text("Before the selection")),
		first,
		html.H2(ui.Text("A heading inside it")),
		html.P(ui.Text("A line ends here,"), html.Br(), ui.Text("the next starts, with "),
			html.Strong(ui.Class("own"), ui.Text("its own colours")), ui.Text(" and "),
			html.Span(ui.Class("big"), ui.Text("taller text")), ui.Text(" on a line.")),
		html.P(ui.Class("ink"), ui.Text("Only the text's colour changes here, "),
			html.Span(ui.Class("none"), ui.Text("this takes no selection, ")), ui.Text("and this does again.")),
		html.Div(ui.Class("cols"), html.P(ui.Class("just"), ui.Text(prose(2))), html.P(ui.Text(prose(1)))),
		html.Table(html.Tbody(
			html.Tr(html.Td(ui.Text("one")), html.Td(ui.Text("two")), html.Td(ui.Text("three"))),
			html.Tr(html.Td(ui.Text("four")), html.Td(ui.Text("five")), html.Td(ui.Text("six"))))),
		html.Div(ui.Class("scroller"), ui.Text(prose(3))),
		last,
		html.P(ui.Text("After the selection.")),
	)
	d.Select(ui.Position{Node: first.Children()[0], Offset: 30}, ui.Position{Node: last.Children()[0], Offset: 43})
	pages.Run(d, 560, 560)
}
