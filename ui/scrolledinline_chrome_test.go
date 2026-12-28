//go:build chrome

package ui_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAScrollerMovesTheAbsoluteBoxesPlacedInIt scrolls lists whose absolute box is placed by
// the list, by an inline or a block in it, or by none of them.
func TestAScrollerMovesTheAbsoluteBoxesPlacedInIt(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.list { width: 200px; height: 100px; overflow: scroll; margin-bottom: 5px; }
		.tall { height: 400px; }
		.placing { position: relative; }
		.out { position: absolute; width: 20px; height: 10px; }
	`
	out := func(style string) *ui.Node { return html.Div(ui.Class("out"), css.Style(style)) }
	holds := func(tag func(...ui.Arg) *ui.Node, class string, held ...ui.Arg) *ui.Node {
		return tag(append([]ui.Arg{ui.Class(class)}, held...)...)
	}
	text := func() ui.Arg { return ui.Text("some text") }
	block := func() ui.Arg { return html.Div(ui.Text("a block")) }
	shapes := []struct {
		name string
		made func(out *ui.Node, placing string) []ui.Arg
	}{
		{"beside a block", func(out *ui.Node, placing string) []ui.Arg {
			return []ui.Arg{holds(html.Span, placing, text(), out)}
		}},
		{"in a block", func(out *ui.Node, placing string) []ui.Arg {
			return []ui.Arg{html.Div(holds(html.Span, placing, text(), out), ui.Text(" more"))}
		}},
		{"in a block, beside another", func(out *ui.Node, placing string) []ui.Arg {
			return []ui.Arg{html.Div(holds(html.Span, placing, text(), out), block())}
		}},
		{"in an inline in it", func(out *ui.Node, placing string) []ui.Arg {
			return []ui.Arg{html.Div(holds(html.Span, placing, html.B(text(), out)))}
		}},
		{"in an inline round it", func(out *ui.Node, placing string) []ui.Arg {
			return []ui.Arg{html.Div(html.B(holds(html.Span, placing, text(), out)))}
		}},
		{"in an inline a block cuts", func(out *ui.Node, placing string) []ui.Arg {
			return []ui.Arg{html.Div(holds(html.Span, placing, text(), block(), out, text()))}
		}},
		{"in the block that cuts it", func(out *ui.Node, placing string) []ui.Arg {
			return []ui.Arg{html.Div(holds(html.Span, placing, text(), html.Div(text(), out)))}
		}},
		{"among texts and a block", func(out *ui.Node, placing string) []ui.Arg {
			return []ui.Arg{text(), out, text(), holds(html.Div, placing, block())}
		}},
		{"in a block of its own", func(out *ui.Node, placing string) []ui.Arg {
			return []ui.Arg{holds(html.Div, placing, text(), out, text(), block())}
		}},
		{"in an inline block", func(out *ui.Node, placing string) []ui.Arg {
			whole := html.Span(css.Style("display: inline-block"), holds(html.Span, placing, text(), out))

			return []ui.Arg{html.Div(text(), whole)}
		}},
	}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var lists, outs []*ui.Node
	for _, listClass := range []string{"list", "list placing"} {
		for _, placing := range []string{"placing", "plain"} {
			for _, style := range []string{"top: 3px; left: 3px", ""} {
				for _, shape := range shapes {
					placed := out(style)
					list := html.Div(ui.Attr("class", listClass))
					for _, held := range shape.made(placed, placing) {
						held.Apply(list)
					}
					list.Append(html.Div(ui.Class("tall")))
					d.Body().Append(list)
					names = append(names, shape.name+" | "+listClass+" | "+placing+" | "+style)
					lists, outs = append(lists, list), append(outs, placed)
				}
			}
		}
	}
	size := geom.V2(500, 300)
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".list")].map(list => {
		const placed = list.querySelector(".out");
		const before = placed.getBoundingClientRect();
		list.scrollTop = 30;
		const after = placed.getBoundingClientRect();
		return [before.x, before.y, after.y - before.y].map(Math.round);
	});`)
	require.NoError(t, err)
	var want [][]float64
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)
	got := make([][]float64, len(outs))
	for i, placed := range outs {
		got[i] = []float64{float64(d.BorderBox(placed).X), float64(d.BorderBox(placed).Y)}
	}
	for _, list := range lists {
		d.ScrollBy(list, geom.V2(0, 30))
	}
	d.Layout(size)
	for i, placed := range outs {
		got[i] = append(got[i], float64(d.BorderBox(placed).Y)-got[i][1])
		for k := range got[i] {
			got[i][k] = math.Round(got[i][k])
		}
		assert.Equal(t, want[i], got[i], names[i])
	}
}
