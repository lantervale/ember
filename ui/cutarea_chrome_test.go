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

// TestAnInlineABlockCutsPlacesAsWideAsItReaches asks for the box an inline element places by,
// with a tip as large as it, where a block in it ends it, starts it or stands between texts.
func TestAnInlineABlockCutsPlacesAsWideAsItReaches(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { width: 200px; height: 90px; margin-left: 100px; }
		.block { width: 60px; height: 10px; }
		.wide { width: 260px; height: 10px; }
		.moved { width: 60px; height: 10px; margin-left: 30px; }
		.placing { position: relative; }
		.tip { position: absolute; inset: 0; }
	`
	orders := []string{
		"text block tip", "text block text tip", "text tip block", "block tip", "block text tip", "tip block",
		"text block block tip", "text wide tip", "text moved tip", "text holding", "text holding text", "holding",
		"block text block tip",
	}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var pages []*ui.Node
	for _, line := range []struct{ dir, before string }{
		{"ltr", ""}, {"ltr", "xx "}, {"rtl", ""}, {"rtl", "xx "},
	} {
		for _, order := range orders {
			placing := html.Span(ui.Class("placing"))
			for _, kind := range strings.Fields(order) {
				switch kind {
				case "text":
					placing.Append(html.Span(ui.Text("aa ")))
				case "holding":
					placing.Append(html.Div(ui.Class("block"), html.Div(ui.Class("tip"))))
				default:
					placing.Append(html.Div(ui.Class(kind)))
				}
			}
			page := html.Div(ui.Class("page"), css.Style("direction: "+line.dir), ui.Text(line.before), placing)
			d.Body().Append(page)
			names, pages = append(names, line.before+line.dir+": "+order), append(pages, page)
		}
	}
	size := geom.V2(500, 90*float32(len(pages)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect(), at = page.querySelector(".tip").getBoundingClientRect();
		return [at.x - from.x, at.y - from.y, at.width, at.height];
	});`)
	require.NoError(t, err)
	var want [][]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, page := range pages {
		var tip *ui.Node
		dom.Walk(page, func(n *ui.Node) bool {
			if !n.IsText() && n.HasClass("tip") {
				tip = n
			}

			return true
		})
		from, at := d.BorderBox(page), d.BorderBox(tip)
		got := []float32{at.X - from.X, at.Y - from.Y, at.W, at.H}
		assert.InDeltaSlice(t, want[i], got, 0.6, "%s: want %v, got %v", names[i], want[i], got)
	}
}
