//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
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

// TestAPositionedElementDoesNotPartAnElementFromItsEnd puts one among pictures, texts and the
// ends of framed elements, in lines that a frame of 10 points just fills or overflows.
func TestAPositionedElementDoesNotPartAnElementFromItsEnd(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { height: 100px; }
		.framed { border: solid; border-width: 0 7px 0 3px; }
		.picture { display: inline-block; width: 25px; height: 12px; }
		.badge { position: absolute; width: 5px; height: 5px; }
	`
	orders := []string{
		"aa framed picture badge / bb", "aa framed picture / badge bb", "aa framed badge picture / bb",
		"aa framed picture badge badge / bb", "aa framed framed picture badge / badge / bb",
		"aa framed framed picture / badge / bb", "aa framed picture badge / picture", "aa framed picture badge cc / bb",
		"aa framed cc badge / bb", "framed picture badge / framed picture badge /",
		"aa framed picture badge framed / / bb", "aa picture badge bb", "aa framed picture badge",
	}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var pages []*ui.Node
	for _, width := range []int{90, 100, 110, 130} {
		for _, order := range orders {
			page := html.Div(ui.Class("page"), css.Style(fmt.Sprintf("width: %dpx", width)))
			into := []*ui.Node{page}
			for word := range strings.FieldsSeq(order) {
				last := into[len(into)-1]
				switch word {
				case "/":
					into = into[:len(into)-1]
				case "framed":
					held := html.Span(ui.Class(word))
					last.Append(held)
					into = append(into, held)
				case "picture", "badge":
					last.Append(html.Span(ui.Class(word)))
				default:
					last.Append(html.Span(ui.Text(word)), html.Span(ui.Text(" ")))
				}
			}
			d.Body().Append(page)
			names, pages = append(names, fmt.Sprint(width, ": ", order)), append(pages, page)
		}
	}
	size := geom.V2(500, 100*float32(len(pages)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect();
		return [...page.querySelectorAll(".framed, .picture, .badge")].flatMap(held => {
			const at = held.getBoundingClientRect();
			return [at.x - from.x, at.y - from.y, at.width, at.height];
		});
	});`)
	require.NoError(t, err)
	var want [][]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, page := range pages {
		var got []float32
		page.Walk(func(n *ui.Node) bool {
			if n != page && !n.IsText() && (n.HasClass("framed") || n.HasClass("picture") || n.HasClass("badge")) {
				at := n.Box()
				got = append(got, at.X-page.Box().X, at.Y-page.Box().Y, at.W, at.H)
			}

			return true
		})
		assert.InDeltaSlice(t, want[i], got, 0.6, "%s: want %.1f, got %.1f", names[i], want[i], got)
	}
}
