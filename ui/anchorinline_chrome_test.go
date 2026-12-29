//go:build chrome

package ui_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestATipInAPositionedInlineStandsAtItsAnchor places tips by anchor() insets in an inline
// element that places them, with their anchor beside them, before them, or out of the list
// that scrolls both or the tip alone.
func TestATipInAPositionedInlineStandsAtItsAnchor(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { height: 160px; margin-left: 9px; padding-top: 1px; anchor-scope: --a; }
		.list { width: 200px; height: 100px; overflow: scroll; }
		.positioned, .placing { position: relative; }
		.tall { height: 300px; }
		.anchor { anchor-name: --a; }
		.tip { position: absolute; width: 20px; height: 10px; }
	`
	anchor := func() ui.Arg { return html.Span(ui.Class("anchor"), ui.Text("bb")) }
	tall := func() ui.Arg { return html.Div(ui.Class("tall")) }
	shapes := []struct {
		name string
		made func(placing string, tip *ui.Node) *ui.Node
	}{
		{"beside it", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("aa "), anchor(), ui.Text(" "), tip)
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), span, ui.Text(" y")), tall())
		}},
		{"in a block in the inline", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("aa "), html.Div(ui.Text("x "), anchor(), tip), ui.Text(" bb"))
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), span), tall())
		}},
		{"in a block, the tip outside it", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), html.Div(ui.Text("x "), anchor()), ui.Text("aa "), tip)
			return html.Div(ui.Class("list"), html.Div(span), tall())
		}},
		{"before the inline", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), anchor(), ui.Text(" "), span), tall())
		}},
		{"after the inline", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), span, ui.Text(" "), anchor()), tall())
		}},
		{"in an inline block beside the inline", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			held := html.Div(css.Style("display: inline-block"), html.Div(ui.Text("i "), anchor()))
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), held, ui.Text(" "), span), tall())
		}},
		{"an inline round the inline", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			round := html.Span(ui.Class("anchor"), ui.Text("bb "), span)
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), round), tall())
		}},
		{"in an inline beside the one round it", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			list := html.Div(ui.Text("x "), html.Span(anchor()), ui.Text(" "), html.Span(ui.Text("d "), span))
			return html.Div(ui.Class("list"), list, tall())
		}},
		{"in the lines round the inline's block", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			return html.Div(ui.Class("list"), ui.Text("x "), anchor(), html.Div(span), tall())
		}},
		{"in a block beside the inline", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			return html.Div(ui.Class("list"), html.Div(anchor()), ui.Text("x "), span, tall())
		}},
		{"in the lines before a block", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			return html.Div(ui.Class("list"), ui.Text("x "), anchor(), html.Div(ui.Text("b")), span, tall())
		}},
		{"in a float beside the inline", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			float := html.Div(css.Style("float: left"), anchor())
			return html.Div(ui.Class("list"), html.Div(float, ui.Text("x "), span), tall())
		}},
		{"after the block that holds the tip", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), html.Div(ui.Text("b "), tip), anchor())
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), span), tall())
		}},
		{"before an inline a block cuts", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip, html.Div(ui.Text("b")))
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), anchor(), ui.Text(" "), span), tall())
		}},
		{"after an inline a block cuts", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip, html.Div(ui.Text("b")), ui.Text("d "))
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), span, anchor()), tall())
		}},
		{"in an absolute box beside the inline", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			held := html.Div(css.Style("position: absolute"), anchor())
			return html.Div(ui.Class("list", "positioned"), html.Div(held, ui.Text("x "), span), tall())
		}},
		{"in a float before a block", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("cc "), tip)
			float := html.Div(css.Style("float: left"), anchor())
			return html.Div(ui.Class("list"), float, html.Div(ui.Text("b")), span, tall())
		}},
		{"a block in the inline", func(placing string, tip *ui.Node) *ui.Node {
			block := html.Div(ui.Class("anchor"), css.Style("width: 60px"), ui.Text("bbb"))
			span := html.Span(ui.Class(placing), ui.Text("aa "), block, tip)
			return html.Div(ui.Class("list"), html.Div(span), tall())
		}},
		{"in an inline round the inline", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text(" cc "), tip)
			round := html.Span(ui.Class("positioned"), ui.Text("aa "), anchor(), span)
			return html.Div(ui.Class("list"), html.Div(round), tall())
		}},
		{"in the paragraph before", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("aa "), tip)
			return html.Div(ui.Class("list"), html.Div(ui.Text("x "), anchor()), html.Div(ui.Text("x "), span), tall())
		}},
		{"in a list with a position", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("aa "), tip)
			held := []ui.Arg{ui.Class("list", "positioned"), html.Div(ui.Text("x "), anchor()), html.Div(span), tall()}
			return html.Div(held...)
		}},
		{"before the list", func(placing string, tip *ui.Node) *ui.Node {
			span := html.Span(ui.Class(placing), ui.Text("aa "), tip)
			list := html.Div(ui.Class("list"), html.Div(ui.Text("x "), span), tall())
			return html.Div(html.Div(ui.Text("x "), anchor()), list)
		}},
	}
	tips := []string{
		"top: anchor(--a bottom); left: anchor(--a left)",
		"bottom: anchor(--a top); right: anchor(--a right)",
		"top: anchor(--a bottom, 7px); left: anchor(--a left, 8px)",
		"position-anchor: --a; top: anchor(bottom); left: anchor(right)",
		"position-anchor: --a; position-area: bottom right",
		"position-anchor: --a; position-area: top left",
		"position-anchor: --a; justify-self: anchor-center; top: anchor(bottom); left: 0; right: 0",
		"width: anchor-size(--a width); top: anchor(--a bottom)",
	}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var pages, placed []*ui.Node
	for _, placing := range []string{"placing", "plain"} {
		for _, style := range tips {
			if placing == "plain" && strings.HasPrefix(style, "position-anchor") {
				// it follows its anchor in Chrome's next frame, which this page does not wait for
				continue
			}
			for _, shape := range shapes {
				tip := html.Div(ui.Class("tip"), css.Style(style))
				page := html.Div(ui.Class("page"), shape.made(placing, tip))
				d.Body().Append(page)
				names = append(names, shape.name+" | "+placing+" | "+style)
				pages, placed = append(pages, page), append(placed, tip)
			}
		}
	}
	size := geom.V2(500, 300)
	found, err := uichrome.Eval(d, size, `
		const pages = [...document.querySelectorAll(".page")];
		const places = () => pages.map(page => {
			const from = page.getBoundingClientRect(), at = page.querySelector(".tip").getBoundingClientRect();
			return [at.x - from.x, at.y - from.y, at.width].map(Math.round);
		});
		const before = places();
		document.querySelectorAll(".list").forEach(list => { list.scrollTop = 30; });
		const after = places();
		return before.map((at, i) => [...at, ...after[i]]);`)
	require.NoError(t, err)
	var want [][]float64
	require.NoError(t, json.Unmarshal(found, &want))

	got := make([][]float64, len(pages))
	place := func() {
		d.Layout(size)
		for i, tip := range placed {
			from, at := d.BorderBox(pages[i]), d.BorderBox(tip)
			got[i] = append(got[i], math.Round(float64(at.X-from.X)), math.Round(float64(at.Y-from.Y)),
				math.Round(float64(at.W)))
		}
	}
	place()
	for _, page := range pages {
		dom.Walk(page, func(n *ui.Node) bool {
			if !n.IsText() && n.HasClass("list") {
				d.ScrollBy(n, geom.V2(0, 30))
			}

			return true
		})
	}
	place()
	for i, name := range names {
		assert.Equal(t, want[i], got[i], name)
	}
}
