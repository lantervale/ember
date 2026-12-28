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

// TestAPositionedInlineAmongBlocksStandsWhereTheTextWouldStart places an absolute element
// with no left or right among blocks: an inline one goes where the block's text-align
// would start a line, a block one to the block's start.
func TestAPositionedInlineAmongBlocksStandsWhereTheTextWouldStart(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { display: flow-root; height: 60px; overflow: visible; }
		.holder { width: 300px; margin-left: 10px; padding: 0 20px 5px 30px; }
		.block { height: 20px; }
		.out { position: absolute; width: 30px; height: 10px; }
		.float { float: left; width: 50px; height: 200px; }
		.end { float: right; width: 40px; height: 200px; }
	`
	type page struct {
		holder, out string
		children    string
	}
	var pages []page
	aligns := []string{"start", "end", "left", "right", "center", "justify", "-webkit-center", "-webkit-right"}
	for _, align := range aligns {
		for _, dir := range []string{"ltr", "rtl"} {
			for _, display := range []string{"inline", "inline-block", "block"} {
				for _, children := range []string{"block out", "block out block", "out", "out block", "float block out"} {
					pages = append(pages, page{"text-align: " + align + "; direction: " + dir, "display: " + display, children})
				}
			}
		}
	}
	for _, children := range []string{"block out", "out", "end block out", "float out block"} {
		pages = append(pages,
			page{"text-indent: 25px", "display: inline", children},
			page{"text-indent: 25px hanging", "display: inline", children},
			page{"text-indent: 25px each-line", "display: inline", children},
			page{"text-indent: 25px; text-align: center", "display: inline", children},
			page{"text-indent: 25px; direction: rtl", "display: inline", children},
			page{"text-indent: 25px; direction: rtl; text-align: left", "display: inline", children},
			page{"text-indent: 10%; text-align: right", "display: inline", children},
			page{"text-align: center; justify-items: end", "display: inline", children},
			page{"text-align: center", "display: inline; justify-self: end", children},
			page{"text-align: center", "display: inline; margin-left: 7px", children},
			page{"text-align: center", "display: inline; position: fixed", children},
			page{"text-align: right; text-align-last: left", "display: inline", children},
			page{"display: flow-root; text-align: right", "display: inline-flex", children},
		)
	}

	for _, children := range []string{"block out", "text block out", "float block out block"} {
		for _, holder := range []string{
			"text-indent: 25px; text-align: right",
			"text-indent: -15px; text-align: center; direction: rtl",
			"text-indent: -15px; text-align: center",
			"display: grid; text-align: center",
			"display: flex; text-align: center",
			"columns: 2; column-gap: 10px; text-align: center",
			"writing-mode: vertical-rl; height: 50px; text-align: center",
			"width: 20px; text-align: right",
			"width: 100.015625px; text-align: center",
			"overflow: auto; height: 30px; text-align: center",
			"height: 100px; align-content: end; text-align: center",
		} {
			pages = append(pages, page{holder, "display: inline", children})
		}
	}
	d := usual.Document(css.CSS(sheet))
	placed := make([]*ui.Node, len(pages))
	for i, p := range pages {
		out := html.Div(ui.Class("out"), css.Style(p.out))
		holder := html.Div(ui.Class("holder"), css.Style(p.holder))
		for _, class := range strings.Fields(p.children) {
			switch class {
			case "out":
				holder.Append(out)
			case "text":
				holder.Append(dom.NewText("some text"))
			default:
				holder.Append(html.Div(ui.Class(class)))
			}
		}
		d.Body().Append(html.Div(ui.Class("page"), holder))
		placed[i] = out
	}
	size := geom.V2(500, 300)
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect(), at = page.querySelector(".out").getBoundingClientRect();
		return [at.x - from.x, at.y - from.y];
	});`)
	require.NoError(t, err)
	var want [][2]float32
	require.NoError(t, json.Unmarshal(found, &want))
	require.Len(t, want, len(pages))

	d.Layout(size)

	for i, p := range pages {
		from, at := d.BorderBox(placed[i].Parent().Parent()), d.BorderBox(placed[i])
		got := [2]float32{at.X - from.X, at.Y - from.Y}
		assert.Equal(t, want[i], got, "%s | %s | %s", p.holder, p.out, p.children)
	}
}
