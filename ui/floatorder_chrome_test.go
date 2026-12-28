//go:build chrome

package ui_test

import (
	"encoding/json"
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

// TestAFloatPaintsInTheOrderOfTheDocument puts floats and boxes that share a layer on the
// same place, among texts and blocks, and asks which one is on top.
func TestAFloatPaintsInTheOrderOfTheDocument(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.holder { position: relative; width: 300px; height: 60px; display: flow-root; isolation: isolate; }
		.holder > div, .holder > span, .in { width: 100px; height: 40px; }
		.block { width: 5px !important; height: 5px !important; }
		.out { position: absolute; top: 0; left: 0; }
		.float { float: left; }
		.card { float: left; position: relative; }
		.faint { float: left; opacity: 0.9; }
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
		const all = [...holder.querySelectorAll("div")];
		return [2, 60, 90].map(x => all.indexOf(document.elementFromPoint(from.x + x, from.y + 30)));
	});`)
	require.NoError(t, err)
	var want [][]int
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, holder := range holders {
		var all []*ui.Node
		holder.Walk(func(n *ui.Node) bool {
			if n != holder && !n.IsText() && n.Tag() == dom.Div {
				all = append(all, n)
			}

			return true
		})
		var got []int
		for _, x := range []float32{2, 60, 90} {
			from, on := holder.Box(), -1
			at := d.ElementAt(geom.V2(from.X+x, from.Y+30))
			for k, n := range all {
				if n == at {
					on = k
				}
			}
			got = append(got, on)
		}
		assert.Equal(t, want[i], got, orders[i])
	}
}
