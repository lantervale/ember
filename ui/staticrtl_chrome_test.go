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

// TestAPositionedInlineStandsWhereItsTextHasGotToEitherWay puts an absolute inline element
// before, between and after texts of either direction, in a line of either direction.
func TestAPositionedInlineStandsWhereItsTextHasGotToEitherWay(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.holder { width: 300px; margin-bottom: 4px; }
		.in, .out { position: absolute; width: 30px; height: 10px; }
		.in { display: inline; }
		.block { height: 20px; }
	`
	orders := []string{
		"in latin", "latin in", "latin in latin", "in signs", "signs in", "signs in signs", "latin in signs",
		"signs in latin", "in", "in latin block", "block latin in", "latin in latin block", "in latin in", "in in latin",
		"span", "latin span", "span latin", "span signs", "out latin", "latin out latin", "out signs", "number in",
		"in number", "atom in", "in atom",
	}
	styles := []string{
		"direction: rtl", "direction: ltr", "direction: rtl; text-align: center", "direction: rtl; text-align: left",
		"direction: rtl; text-indent: 20px", "direction: ltr; text-align: right", "direction: rtl; white-space: pre-wrap",
	}
	// signs of the test's font, that the marks round them have run right to left
	const mark = "\u200f"
	texts := map[string]string{"latin": "some text", "signs": mark + "+++ +++" + mark, "number": "123"}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var placed []*ui.Node
	for _, style := range styles {
		for _, order := range orders {
			holder := html.Div(ui.Class("holder"), css.Style(style))
			var last *ui.Node
			for _, kind := range strings.Fields(order) {
				switch kind {
				case "latin", "signs", "number":
					holder.Append(dom.NewText(texts[kind]))
				case "atom":
					holder.Append(html.Span(css.Style("display: inline-block; width: 50px; height: 10px")))
				case "span":
					last = html.Div(ui.Class("in"))
					holder.Append(html.Span(css.Style("padding: 0 5px"), ui.Text("sp"), last, ui.Text("an")))
				case "in", "out":
					last = html.Div(ui.Class(kind))
					holder.Append(last)
				default:
					holder.Append(html.Div(ui.Class(kind)))
				}
			}
			d.Body().Append(holder)
			names, placed = append(names, style+" | "+order), append(placed, last)
			last.AddClass("last")
		}
	}
	size := geom.V2(500, 300)
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".last")].map(e => {
		const from = e.closest(".holder").getBoundingClientRect(), at = e.getBoundingClientRect();
		return [at.x - from.x, at.y - from.y].map(Math.round);
	});`)
	require.NoError(t, err)
	var want [][]float64
	require.NoError(t, json.Unmarshal(found, &want))
	require.Len(t, want, len(placed))

	d.Layout(size)
	for i, e := range placed {
		holder := e.Parent()
		for !holder.HasClass("holder") {
			holder = holder.Parent()
		}
		from, at := d.BorderBox(holder), d.BorderBox(e)
		got := []float64{math.Round(float64(at.X - from.X)), math.Round(float64(at.Y - from.Y))}
		assert.Equal(t, want[i], got, names[i])
	}
}
