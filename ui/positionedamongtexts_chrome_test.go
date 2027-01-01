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

// TestAPositionedElementAmongTextsBreaksNoLine puts an absolute element between, before
// and after the texts of a container that also holds blocks.
func TestAPositionedElementAmongTextsBreaksNoLine(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.holder { width: 300px; display: flow-root; }
		.item { display: list-item; margin-left: 40px; width: 260px; }
		.inside { list-style-position: inside; }
		.positioned { position: relative; }
		.block { height: 20px; }
		.left { float: left; width: 50px; height: 25px; }
		.out, .in { position: absolute; width: 30px; height: 10px; }
		.in { display: inline; }
		.fixed { position: fixed; width: 30px; height: 10px; }
	`
	orders := []string{
		"text out text block", "text in text block", "text fixed text block", "block text in text", "block text out text",
		"text in block", "text out block", "block text in", "block text out", "block in text", "block out text",
		"text in out text block text", "text block in out block text", "word in word block", "in text block",
		"out block", "in block text", "text left in text block", "block in left text",

		"text br out block", "text br in block", "br out block", "br in block", "br br out", "text br out", "text br in",
		"text br out text block", "text br in text block", "block text br out", "br out br block", "out br block",
		"block out left block",
		"in left text block", "out left text block", "in out left in text block",
		"text block in left text", "block out in left text", "block in left block", "text in block in text",
		"text out text out text block", "span text block", "text span block",
	}
	holders := []string{"", "positioned", "item", "item inside"}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var made []*ui.Node
	for _, class := range holders {
		for _, order := range orders {
			holder := html.Div(ui.Attr("class", "holder "+class))
			for _, kind := range strings.Fields(order) {
				switch kind {
				case "text":
					holder.Append(dom.NewText("some text"))
				case "word":
					holder.Append(dom.NewText("wo"))
				case "br":
					holder.Append(html.Br())
				case "span":
					holder.Append(html.Span(ui.Text("sp"), html.Div(ui.Class("in")), ui.Text("an")))
				default:
					holder.Append(html.Div(ui.Class(kind)))
				}
			}
			d.Body().Append(holder)
			names, made = append(names, class+" | "+order), append(made, holder)
		}
	}
	size := geom.V2(500, 300)
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".holder")].map(holder => {
		const from = holder.getBoundingClientRect();
		const held = [...holder.querySelectorAll("div")].map(e => e.getBoundingClientRect());
		return [from.height, ...held.flatMap(r => [r.x - from.x, r.y - from.y])].map(Math.round);
	});`)
	require.NoError(t, err)
	var want [][]float64
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, holder := range made {
		from := d.BorderBox(holder)
		got := []float64{math.Round(float64(from.H))}
		dom.Walk(holder, func(n *ui.Node) bool {
			if n != holder && !n.IsText() && dom.TagOf(n) == dom.Div {
				at := d.BorderBox(n)
				got = append(got, math.Round(float64(at.X-from.X)), math.Round(float64(at.Y-from.Y)))
			}

			return true
		})
		assert.Equal(t, want[i], got, names[i])
	}
}
