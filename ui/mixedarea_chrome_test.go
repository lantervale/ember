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
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAnInlineOfMixedDirectionsPlacesFromItsFirstLineToItsLast asks for the box an inline
// element places by, with a tip as large as it, where its lines hold several pieces of it.
func TestAnInlineOfMixedDirectionsPlacesFromItsFirstLineToItsLast(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { width: 200px; height: 120px; margin-left: 100px; }
		.placing { position: relative; }
		.framed { padding: 0 5px; border: solid 2px; }
		.right { direction: rtl; unicode-bidi: bidi-override; }
		.block { height: 10px; }
		.tip { position: absolute; inset: 0; }
	`
	befores := []string{"", "text", "right"}
	inside := []string{
		"text", "text block text", "text right text", "right long", "long right", "text right block text",
		"text br right text", "text br text",
	}
	class := map[bool]string{false: "placing", true: "placing framed"}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var pages, tips []*ui.Node
	fill := func(into *ui.Node, order string) {
		for kind := range strings.FieldsSeq(order) {
			switch kind {
			case "text":
				into.Append(html.Span(ui.Text("aa ")))
			case "long":
				into.Append(html.Span(ui.Text("aa aaaa aaaa aaaaa aaaaa aaaa aaaa aaaa aaaa ")))
			case "br":
				into.Append(html.Br())
			case "block":
				into.Append(html.Div(ui.Class("block")))
			case "right":
				into.Append(html.Span(ui.Class("right"), ui.Text("bb cc ")))
			}
		}
	}
	for _, dir := range []string{"ltr", "rtl"} {
		for _, before := range befores {
			for _, framed := range []bool{false, true} {
				for _, order := range inside {
					page := html.Div(ui.Class("page"), ui.Attr("dir", dir))
					placing, tip := html.Span(ui.Attr("class", class[framed])), html.Div(ui.Class("tip"))
					fill(page, before)
					fill(placing, order)
					placing.Append(tip)
					page.Append(placing)
					d.Body().Append(page)
					names = append(names, strings.Join([]string{dir, before, class[framed], order}, " | "))
					pages, tips = append(pages, page), append(tips, tip)
				}
			}
		}
	}
	size := geom.V2(500, 120*float32(len(pages)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect(), at = page.querySelector(".tip").getBoundingClientRect();
		return [at.x - from.x, at.y - from.y, at.width, at.height];
	});`)
	require.NoError(t, err)
	var want [][]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, page := range pages {
		from, at := d.BorderBox(page), d.BorderBox(tips[i])
		got := []float32{at.X - from.X, at.Y - from.Y, at.W, at.H}
		assert.InDeltaSlice(t, want[i], got, 0.7, "%s: want %v, got %v", names[i], want[i], got)
	}
}
