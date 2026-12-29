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

// TestItemsPaintInTheirOrder lays the items of flex and grid containers over one another, or
// what they hold, and asks which one is on top.
func TestItemsPaintInTheirOrder(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { position: relative; height: 40px; isolation: isolate; }
		.holder { width: 100px; height: 40px; }
		.item { width: 100px; height: 40px; margin-right: -100px; flex: none; grid-area: 1 / 1; }
		.item::before { content: "x"; }
		.relative { position: relative; }
		.faint { opacity: 0.9; }
		.high { z-index: 1; }
		.low { z-index: -1; }
		.top { z-index: 9; }
		.out { position: absolute; top: 0; left: 0; width: 100px; height: 40px; }
		.first { order: -1; }
		.last { order: 2; }
	`
	items := []string{
		"item last,item", "item,item first", "item last,item first,item", "item relative last,item relative",
		"item last,item relative", "item faint last,item faint", "item relative high last,item relative high",
		"item relative last,out", "out,item relative first", "out last,item relative",
		"out last,out", "item relative,out first", "holding last,holding", "holding,out,holding first",
		"holding last,item relative,holding", "item high last,item relative", "item high,item relative",
		"item low,item", "item high,item relative high", "holding high,item relative high", "topped,item relative high",
		"topped high,item relative high", "item faint high,item relative", "item faint low,item", "item high,out",
		"topped low,item", "item relative last,item relative,item relative last",
	}
	displays := []string{"flex", "inline-flex", "grid", "inline-grid", "block"}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var pages []*ui.Node
	for _, display := range displays {
		for _, said := range items {
			holder := html.Div(ui.Class("holder"), css.Style("display: "+display))
			for class := range strings.SplitSeq(said, ",") {
				item := html.Div()
				if rest, ok := strings.CutPrefix(class, "topped"); ok {
					class = "item" + rest
					item.Append(html.Div(ui.Class("out", "top")))
				}
				if kind, rest, ok := strings.Cut(class, "holding"); ok {
					class = kind + "item" + rest
					item.Append(html.Div(ui.Class("out")))
				}
				item.SetAttr("class", class)
				holder.Append(item)
			}
			page := html.Div(ui.Class("page"), holder)
			d.Body().Append(page)
			names, pages = append(names, display+": "+said), append(pages, page)
		}
	}
	size := geom.V2(400, 40*float32(len(pages)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect(), all = [...page.querySelectorAll("div")];
		return all.indexOf(document.elementFromPoint(from.x + 60, from.y + 30));
	});`)
	require.NoError(t, err)
	var want []int
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, page := range pages {
		var all []*ui.Node
		dom.Walk(page, func(n *ui.Node) bool {
			if n != page && !n.IsText() {
				all = append(all, n)
			}

			return true
		})
		at := d.BorderBox(page)
		on := d.ElementAt(geom.V2(at.X+60, at.Y+30))
		assert.Equal(t, want[i], slices.Index(all, on), names[i])
	}
}
