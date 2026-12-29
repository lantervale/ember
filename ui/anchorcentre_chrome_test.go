//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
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

// TestATipCentredOnItsAnchorStaysInItsContainer moves an anchor past both sides of the box
// that places a tip of anchor-center: the tip follows it as far as the box and its insets go.
func TestATipCentredOnItsAnchorStaysInItsContainer(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { height: 90px; margin-left: 100px; anchor-scope: --a; }
		.box { position: relative; width: 80px; height: 30px; }
		.anchor { position: absolute; width: 10px; height: 10px; anchor-name: --a; }
		.tip { position: absolute; width: 20px; height: 10px; position-anchor: --a; }
		.across { top: anchor(bottom); justify-self: anchor-center; }
		.down { left: 0; align-self: anchor-center; }
	`
	across := []string{
		"", "left: 12px; right: 4px", "left: 12px", "right: 12px", "left: -9px; right: -9px", "left: 30px; right: 35px",
		"left: 50px; right: 50px", "margin: auto", "margin-left: 6px", "margin-right: 6px", "margin-left: auto",
		"width: auto", "width: auto; left: 12px; right: 4px", "width: 120px", "width: 120px; left: 12px",
		"width: 120px; direction: rtl",
		"top: auto; position-area: bottom right", "top: auto; position-area: bottom span-left",
	}
	down := []string{"", "height: 44px", "top: 4px; bottom: 6px"}
	overflows := []string{"", "safe ", "unsafe "}
	type asked struct {
		name, box, anchor, class, tip string
	}
	var all []asked
	for _, at := range []int{-60, -5, 5, 40, 70, 75, 120} {
		aside, below := fmt.Sprintf("left: %dpx", at), fmt.Sprintf("top: %dpx", at/2)
		for _, overflow := range overflows {
			for _, style := range across {
				tip := style + "; justify-self: " + overflow + "anchor-center"
				all = append(all,
					asked{name: "ltr", anchor: aside, class: "tip across", tip: tip},
					asked{name: "rtl", box: "direction: rtl", anchor: aside, class: "tip across", tip: tip})
			}
			for _, style := range down {
				tip := style + "; align-self: " + overflow + "anchor-center"
				all = append(all, asked{name: "down", anchor: below, class: "tip down", tip: tip})
			}
		}
	}

	d := usual.Document(css.CSS(sheet))
	var boxes, tips []*ui.Node
	for _, a := range all {
		tip := html.Div(ui.Attr("class", a.class), css.Style(a.tip), ui.Text("wo wo wo"))
		anchor := html.Div(ui.Class("anchor"), css.Style(a.anchor))
		box := html.Div(ui.Class("box"), css.Style(a.box), anchor, tip)
		d.Body().Append(html.Div(ui.Class("page"), box))
		boxes, tips = append(boxes, box), append(tips, tip)
	}
	size := geom.V2(500, 90*float32(len(all)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".box")].map(box => {
		const from = box.getBoundingClientRect(), at = box.querySelector(".tip").getBoundingClientRect();
		return [at.x - from.x, at.y - from.y, at.width, at.height];
	});`)
	require.NoError(t, err)
	var want [][]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, a := range all {
		from, at := d.BorderBox(boxes[i]), d.BorderBox(tips[i])
		got := []float32{at.X - from.X, at.Y - from.Y, at.W, at.H}
		assert.InDeltaSlice(t, want[i], got, 0.6, "%s, anchor %s, tip %s", a.name, a.anchor, a.tip)
	}
}
