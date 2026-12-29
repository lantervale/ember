//go:build chrome

package ui_test

import (
	"encoding/json"
	"slices"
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

// TestBoxesOfALayerPaintInTheOrderOfTheDocument puts floats, inline elements, inline-blocks
// and elements out of the flow that share a layer on the same place, among texts and blocks,
// and asks which one is on top.
func TestBoxesOfALayerPaintInTheOrderOfTheDocument(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.holder { position: relative; width: 300px; height: 60px; display: flow-root; isolation: isolate; }
		.holder > div, .holder > span, .in { width: 100px; height: 40px; }
		.block { width: 5px !important; height: 5px !important; }
		.out { position: absolute; top: 0; left: 0; }
		.float { float: left; }
		.card { float: left; position: relative; }
		.faint { float: left; opacity: 0.9; }
		.label { position: relative; }
		.pale { opacity: 0.9; display: inline-block; width: 100px; height: 40px; margin-right: -100px; }
		.button { display: inline-block; width: 100px; height: 40px; margin-right: -100px; }
		.under { position: absolute; top: 0; left: 0; z-index: -1; }
		.over { position: absolute; top: 0; left: 0; z-index: 2; }
		.high { float: left; position: relative; z-index: 2; }
		.low { float: left; position: relative; z-index: -1; }
		.begun::before { content: ""; position: absolute; top: 0; left: 0; width: 100px; height: 40px; }
		.ended::after { content: ""; position: absolute; top: 0; left: 0; width: 100px; height: 40px; }
		.moved { position: relative; display: inline-block; margin-left: -100px; }
	`
	orders := []string{
		"out card", "card out", "text out card", "text card out", "out text card", "out card text", "card text out",
		"text out card block", "out card text block", "block out card", "block text out card", "block text card out",
		"text out faint", "out text faint", "faint text out", "text faint out block",
		"text moved card", "text card moved", "text out card out", "out text card block out",
		"text out float", "text float out", "text span card", "text card span", "span card text", "card span text",
		"out label", "label out", "text out label", "out text label", "out label block", "out text label out",
		"out moved", "moved out", "text moved out", "text out moved", "out pale", "pale out", "text pale out",
		"button out", "text button out", "out button", "out text button", "button out button", "button label",
		"label button", "text button card", "card button text", "nest", "out nest", "nest out", "nest label",
		"text over high", "text high over", "text under low", "text low under", "over text high out card",
		"begun card", "begun text card", "ended card text", "ended text card", "begun ended text out card",
		"out card out card", "text out card out card", "text out card text out card block",
	}

	d := usual.Document(css.CSS(sheet))
	var holders []*ui.Node
	for _, order := range orders {
		holder := html.Div(ui.Class("holder"))
		for _, kind := range strings.Fields(order) {
			switch kind {
			case "begun", "ended":
				holder.AddClass(kind)
			case "text":
				holder.Append(dom.NewText("some text "))
			case "label":
				holder.Append(html.Span(ui.Class("label"), ui.Text("label label")))
			case "button":
				holder.Append(html.Div(ui.Class("button"), html.Div(ui.Class("out", "in"))))
			case "nest":
				button := func() ui.Arg { return html.Div(ui.Class("button"), html.Div(ui.Class("out", "in"))) }
				holder.Append(html.Span(ui.Text("a "), button(), html.Div(ui.Class("out", "in")), ui.Text(" b "), button()))
			case "span":
				holder.Append(html.Span(ui.Text("a "), html.Div(ui.Class("out", "in"))))
			default:
				holder.Append(html.Div(ui.Class(kind)))
			}
		}
		d.Body().Append(holder)
		holders = append(holders, holder)
	}
	size := geom.V2(500, 60*float32(len(orders)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".holder")].map(holder => {
		const from = holder.getBoundingClientRect();
		const all = [...holder.querySelectorAll("div, .label")];
		return [2, 60, 90].flatMap(x => [8, 30].map(y => all.indexOf(document.elementFromPoint(from.x + x, from.y + y))));
	});`)
	require.NoError(t, err)
	var want [][]int
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, holder := range holders {
		var all []*ui.Node
		dom.Walk(holder, func(n *ui.Node) bool {
			if n != holder && !n.IsText() && (dom.TagOf(n) == dom.Div || n.HasClass("label")) {
				all = append(all, n)
			}

			return true
		})
		var got []int
		for _, x := range []float32{2, 60, 90} {
			for _, y := range []float32{8, 30} {
				from := d.BorderBox(holder)
				at := d.ElementAt(geom.V2(from.X+x, from.Y+y))
				got = append(got, slices.Index(all, at))
			}
		}
		assert.Equal(t, want[i], got, orders[i])
	}
}
