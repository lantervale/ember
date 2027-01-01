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
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAnEmptyInlineOfPositionRelativePlacesWhatItHolds puts an absolute box in an inline
// element that holds nothing else, alone or beside blocks, and scrolls what holds them.
func TestAnEmptyInlineOfPositionRelativePlacesWhatItHolds(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.holder { width: 200px; height: 100px; overflow: scroll; margin-bottom: 5px; }
		.block { height: 30px; margin: 10px 0; }
		.tall { height: 400px; }
		.span { position: relative; }
		.out { position: absolute; width: 20px; height: 10px; }
	`
	out := func(style string) *ui.Node { return html.Div(ui.Class("out"), css.Style(style)) }
	block := func() *ui.Node { return html.Div(ui.Class("block")) }
	type sample struct {
		name string
		held func(span *ui.Node) []*ui.Node
	}
	placings := []sample{
		{"alone", func(span *ui.Node) []*ui.Node { return []*ui.Node{span} }},
		{"before a block", func(span *ui.Node) []*ui.Node { return []*ui.Node{span, block()} }},
		{"after a block", func(span *ui.Node) []*ui.Node { return []*ui.Node{block(), span} }},
		{"between blocks", func(span *ui.Node) []*ui.Node { return []*ui.Node{block(), span, block()} }},
		{"in a block of its own", func(span *ui.Node) []*ui.Node { return []*ui.Node{block(), html.Div(span), block()} }},
		{"after a text in the inline", func(span *ui.Node) []*ui.Node {
			span.InsertBefore(dom.NewText("some text"), span.Children()[0])
			return []*ui.Node{block(), html.Div(span), block()}
		}},
		{"in another inline", func(span *ui.Node) []*ui.Node { return []*ui.Node{html.B(span), block()} }},
	}
	styles := []string{
		"top: 0; left: 0", "bottom: 0; right: 0", "top: 100%; left: 100%", "left: 5px", "", "inset: 0; width: auto",
	}
	spans := []string{"", "left: 7px; top: 3px", "padding: 0 4px", "position: static", "top: 8%; left: 8%"}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var holders, outs []*ui.Node
	for _, align := range []string{"", "text-align: center", "direction: rtl"} {
		for _, span := range spans {
			for _, style := range styles {
				for _, p := range placings {
					placed := out(style)
					made := html.Span(ui.Class("span"), css.Style(span), placed)
					holder := html.Div(ui.Class("holder"), css.Style(align))
					holder.Append(p.held(made)...)
					holder.Append(html.Div(ui.Class("tall")))
					d.Body().Append(holder)
					names = append(names, p.name+" | "+align+" | "+span+" | "+style)
					holders, outs = append(holders, holder), append(outs, placed)
				}
			}
		}
	}
	size := geom.V2(500, 300)
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".holder")].map(holder => {
		const placed = holder.querySelector(".out");
		const from = holder.getBoundingClientRect(), at = placed.getBoundingClientRect();
		holder.scrollTop = 30;
		const moved = placed.getBoundingClientRect();
		return [at.x - from.x, at.y - from.y, moved.y - from.y].map(Math.round);
	});`)
	require.NoError(t, err)
	var want [][]float64
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)
	got := make([][]float64, len(outs))
	for i, placed := range outs {
		from, at := d.BorderBox(holders[i]), d.BorderBox(placed)
		got[i] = []float64{float64(at.X - from.X), float64(at.Y - from.Y)}
		d.ScrollBy(holders[i], geom.V2(0, 30))
	}
	d.Layout(size)
	for i, placed := range outs {
		moved := d.BorderBox(placed).Y - d.BorderBox(holders[i]).Y
		got[i] = append(got[i], float64(moved))
		for k := range got[i] {
			got[i][k] = math.Round(got[i][k])
		}
		assert.Equal(t, want[i], got[i], names[i])
	}
}
