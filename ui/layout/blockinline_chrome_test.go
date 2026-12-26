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

func TestBlocksInsideInlinesMatchChrome(t *testing.T) {
	const page = `.wide { width: 300px; } .b { margin: 10px 0; background: #ccd; }`
	cases := map[string]*ui.Document{
		"a block cuts the inline holding it": styled(page,
			html.Div(ui.Class("wide"),
				html.Span(ui.Text("Before the block. "), html.Div(ui.Class("b"), ui.Text("The block.")), ui.Text(" After it,")),
				ui.Text(" and the rest of the line.")),
		),
		"a framed inline keeps its start before the block and its end after": styled(
			page+` .f { border: 2px solid #a00; padding: 0 5px; margin: 0 3px; }`,
			html.Div(ui.Class("wide"),
				ui.Text("Head "), html.Span(ui.Class("f"), ui.Text("before"), html.Div(ui.Class("b"), ui.Text("The block.")),
					ui.Text("after")), ui.Text(" tail.")),
		),
		"a block in nested inlines": styled(page,
			html.Div(ui.Class("wide"),
				html.Span(ui.Text("One "), html.Em(ui.Text("two"), html.Div(ui.Class("b"), ui.Text(sentence)), ui.Text("three")),
					ui.Text(" four"))),
		),
		"two blocks and the line between them": styled(page,
			html.Div(ui.Class("wide"),
				html.Span(html.Div(ui.Class("b"), ui.Text("First.")), ui.Text("Between."),
					html.Div(ui.Class("b"), ui.Text("Second.")))),
		),
		"a list in an inline nav": styled(`nav { display: inline; }
ul { margin: 0; padding: 0; list-style: none; overflow: hidden; }
li { margin: 0 30% 0 15%; padding: 1em 0; border-top: 1px solid #999; } li a { display: block; margin-bottom: 4px; }`,
			html.Div(ui.Class("wide"), html.Nav(ui.Text("\n"), html.Ul(
				html.Li(html.A(ui.Attr("href", "#"), ui.Text("Mid Century Modern")), ui.Text(" by "),
					html.A(ui.Attr("href", "#"), ui.Text("Andrew"))),
				html.Li(
					html.A(ui.Attr("href", "#"), ui.Text("Garments")),
					ui.Text(" by "),
					html.A(ui.Attr("href", "#"), ui.Text("Dan")),
				),
			), ui.Text("\n"))),
		),
		"position: relative moves atomic inlines and those its inlines hold": styled(
			`.a { display: inline-block; width: 20px; height: 20px; background: #134; } img { width: 20px; height: 20px; }
.r { position: relative; left: 2px; top: 5px; } .p { position: relative; left: 10%; top: -3px; }`,
			html.Div(ui.Class("wide"), html.Span(ui.Class("a")), html.Span(ui.Class("a", "r")), html.Img(ui.Class("r")),
				ui.Text(" text "),
				html.Span(
					ui.Class("p"),
					ui.Text("in "),
					html.Span(ui.Class("a")),
					html.Span(ui.Class("a", "r")),
				)),
		),
		"a footer clears the floats of the inline holding them": styled(
			`main { display: inline; } main div { float: left; clear: left; width: 66%; padding: 8px 5% 8px 10%; }
footer { clear: both; padding: 20px 10%; text-align: center; background: #134; }`,
			html.Div(css.Style("width: 600px"),
				html.Main(ui.Text("\n"),
					html.Div(ui.Text(sentence)), ui.Text("\n"), html.Div(ui.Text(sentence+" "+sentence)), ui.Text("\n"),
					html.Footer(
						html.A(ui.Attr("href", "#"), ui.Text("One")),
						ui.Text(" "),
						html.A(ui.Attr("href", "#"), ui.Text("Two")),
					),
					ui.Text("\n")),
				html.Aside(ui.Text("The aside."))),
		),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
