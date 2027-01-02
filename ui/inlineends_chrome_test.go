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

// TestTheBoxOfAnInlineOfNoTextOrAtALinesEndIsChromes asks for the box of a relative inline element, and for
// the one it places by, where it holds an empty element with borders, ends in a break or after a space.
func TestTheBoxOfAnInlineOfNoTextOrAtALinesEndIsChromes(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { height: 120px; margin-left: 100px; font: 16px/18px Go; }
		.placing { position: relative; }
		.padded { padding: 0 5px 0 9px; }
		.framed { border: solid; border-width: 0 7px 0 3px; }
		.block { display: inline-block; width: 15px; height: 10px; }
		.tip { position: absolute; inset: 0; }
	`
	insides := []string{"framed", "text framed", "framed text", "framed framed", "br", "text br", "br text", "text br br",
		"framed br", "5 5", "5 5 5", "text"}
	arounds := []string{"| |", "block framed | |", "text | | text", "| | text", "text | |"}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var pages, placings, tips []*ui.Node
	fill := func(into *ui.Node, order string) {
		for kind := range strings.FieldsSeq(order) {
			switch kind {
			case "text":
				into.Append(html.Span(ui.Text("aaaa ")))
			case "5":
				into.Append(html.Span(ui.Text("aaaaa ")))
			case "br":
				into.Append(html.Br())
			default:
				into.Append(html.Span(ui.Class(kind)))
			}
		}
	}
	for _, dir := range []string{"ltr", "rtl"} {
		for _, width := range []string{"60px", "90px", "200px"} {
			for _, own := range []string{"placing", "placing padded"} {
				for _, around := range arounds {
					for _, inside := range insides {
						before, after, _ := strings.Cut(around, "| |")
						page := html.Div(ui.Class("page"), ui.Attr("dir", dir), css.Style("width: "+width))
						placing, tip := html.Span(ui.Attr("class", own)), html.Div(ui.Class("tip"))
						fill(page, before)
						fill(placing, inside)
						placing.Append(tip)
						page.Append(placing)
						fill(page, after)
						d.Body().Append(page)
						names = append(names, strings.Join([]string{dir, width, own, before + "{" + inside + "}" + after}, " | "))
						pages, placings, tips = append(pages, page), append(placings, placing), append(tips, tip)
					}
				}
			}
		}
	}
	size := geom.V2(500, 120*float32(len(pages)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect();
		return [".placing", ".tip"].flatMap(name => {
			const at = page.querySelector(name).getBoundingClientRect();
			return [at.x - from.x, at.y - from.y, at.width, at.height];
		});
	});`)
	require.NoError(t, err)
	var want [][]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	wrong := map[string]int{}
	t.Cleanup(func() { t.Log(len(pages), "pages, wrong by kind:", wrong) })
	for i, page := range pages {
		from := d.BorderBox(page)
		var got []float32
		for _, n := range []*ui.Node{placings[i], tips[i]} {
			at := d.BorderBox(n)
			got = append(got, at.X-from.X, at.Y-from.Y, at.W, at.H)
		}
		kind := insides[i%len(insides)]
		if wrong[kind] >= 500 {
			off := false
			for k := range got {
				off = off || got[k]-want[i][k] > 0.7 || want[i][k]-got[k] > 0.7
			}
			if off {
				wrong[kind]++
			}
			continue
		}
		if !assert.InDeltaSlice(t, want[i], got, 0.7) {
			wrong[kind]++
			t.Logf("WRONG %s: want %.0f, got %.0f", names[i], want[i], got)
		}
	}
}
