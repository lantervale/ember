//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func TestBreaksClearingFloatsMatchChrome(t *testing.T) {
	const sheet = `.l { float: left } .r { float: right }
.box { width: 60px; height: 50px; background: #888 }
.tall { height: 90px }
.wide { width: 260px }
br.both { clear: both } br.left { clear: left } br.right { clear: right }
br.start { clear: inline-start } br.end { clear: inline-end }`
	box := func(class ...string) *ui.Node { return html.Div(ui.Class(append(class, "box")...)) }
	inBox := func(class ...string) *ui.Node { return html.Span(ui.Class(append(class, "box")...)) }
	word := func(s string) *ui.Node { return html.Span(ui.Text(s)) }
	cases := map[string]*ui.Document{
		"at the end of a line": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			word("One"), html.Br(ui.Class("both")), word("Two"))),
		"the presentational attribute": styled(sheet, html.Div(ui.Class("wide"), box("l"), box("r", "tall"),
			word("One"), html.Br(ui.Attr("clear", "left")), word("Two"), html.Br(ui.Attr("clear", "all")), word("Three"),
			box("r"), html.Br(ui.Attr("clear", "right")), word("Four"))),
		"one side": styled(sheet, html.Div(ui.Class("wide"), box("l"), box("r", "tall"),
			word("One"), html.Br(ui.Class("left")), word("Two"), html.Br(ui.Class("right")), word("Three"))),
		"logical sides right to left": styled(sheet, html.Div(ui.Class("wide"), css.Style("direction: rtl"),
			box("l"), box("r", "tall"), word("One"), html.Br(ui.Class("start")), word("Two"),
			html.Br(ui.Class("end")), word("Three"))),
		"inside a span": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			html.Span(word("One"), html.Br(ui.Class("both"))), word("Two"))),
		"inside nested spans with padding": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			html.Span(css.Style("padding: 0 6px; border: 1px solid"),
				html.Span(css.Style("padding-right: 4px"), word("One"), html.Br(ui.Class("both")))), word("Two"))),
		"at the end of the block": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			word("One"), html.Br(ui.Class("both"))), html.P(css.Style("margin: 0"), word("After"))),
		"at the end of the block inside a span": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			html.Span(word("One"), html.Br(ui.Class("both")))), html.P(css.Style("margin: 0"), word("After"))),
		"at the end of a bordered block": styled(sheet, html.Div(ui.Class("wide"),
			css.Style("border: 2px solid; padding: 3px; margin-bottom: 7px"), box("l"),
			word("One"), html.Br(ui.Class("both"))), html.P(css.Style("margin: 4px 0"), word("After"))),
		"two at the end": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			word("One"), html.Br(ui.Class("both")), html.Br(ui.Class("both"))), html.P(css.Style("margin: 0"), word("After"))),
		"a float of its own line": styled(sheet, html.Div(ui.Class("wide"), word("One"), box("r"),
			html.Br(ui.Class("both")), word("Two"))),
		"a float after it on its line": styled(sheet, html.Div(ui.Class("wide"), word("One"),
			html.Br(ui.Class("both")), box("r"), word("Two"))),
		"floats already above": styled(sheet, html.Div(ui.Class("wide"), css.Style("line-height: 60px"), box("l"),
			word("One"), html.Br(ui.Class("both")), word("Two"))),
		"no clear inside a span": styled(sheet, html.Div(ui.Class("wide"),
			html.Span(css.Style("padding-right: 5px; border: 1px solid"), word("One"), html.Br()), word("Two"))),
		"no clear inside nested spans": styled(sheet, html.Div(ui.Class("wide"), html.Span(css.Style("padding: 0 3px"),
			html.Span(
				css.Style("padding: 0 4px"),
				word("One"),
				html.Br(),
			)), html.Span(css.Style("padding: 0 2px"), word("Two")))),
		"no floats": styled(sheet, html.Div(ui.Class("wide"), word("One"), html.Br(ui.Class("both")), word("Two"))),
		"a float from a block before": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			html.P(css.Style("margin: 0"), word("One"), html.Br(ui.Class("both")), word("Two")),
			html.P(css.Style("margin: 0"), word("Three")))),
		"a float from a block before, at the end": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			html.P(css.Style("margin: 0 0 6px"), word("One"), html.Br(ui.Class("both"))),
			html.P(css.Style("margin: 4px 0"), word("Two")))),
		"a tall line": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			html.Span(css.Style("font-size: 40px"), word("One")), html.Br(ui.Class("both")), word("Two"))),
		"vertical": styled(sheet, html.Div(css.Style("writing-mode: vertical-rl; height: 260px"), box("l"),
			word("One"), html.Br(ui.Class("both")), word("Two"))),
		"vertical at the end of the block": styled(sheet, html.Div(css.Style("writing-mode: vertical-rl; height: 260px"),
			html.Div(box("r"), word("One"), html.Br(ui.Class("both"))), word("After"))),
		"an empty span after it": styled(sheet, html.Div(ui.Class("wide"), box("l"),
			word("One"), html.Br(ui.Class("both")), html.Span(css.Style("border: 1px solid"))),
			html.P(css.Style("margin: 0"), word("After"))),
		"a flow root at its end": styled(sheet, html.Div(ui.Class("wide"), css.Style("display: flow-root"), box("l", "tall"),
			word("One"), html.Br(ui.Class("both"))), html.P(css.Style("margin: 0"), word("After"))),
		"alone between paragraphs whose margins leave the body": styled(sheet,
			html.P(word("One"), inBox("l")), html.Br(ui.Attr("clear", "all")), html.P(word("Two"))),
		"a block clearing the floats of a paragraph whose margins leave the body": styled(sheet,
			html.P(word("One"), inBox("l")), html.Div(css.Style("clear: both"), word("Two")), html.P(word("Three"))),
		"lines beside the floats of a paragraph whose margins leave a block": styled(sheet,
			html.Div(css.Style("margin-top: 4px"), html.P(word("One"), inBox("l", "tall")), html.Div(ui.Class("wide"),
				word("Two"), html.Br(), word("Three"), html.Br(), word("Four"), html.Br(), word("Five"), html.Br(),
				html.Br(ui.Class("left")), word("Six")))),
		"vertical at the end": styled(sheet, html.Div(css.Style("writing-mode: vertical-lr; height: 260px"),
			html.Div(box("l"), html.Span(word("One"), html.Br(ui.Class("both")))), word("After"))),
	}
	matchPages(t, geom.V2(800, 600), cases)
}
