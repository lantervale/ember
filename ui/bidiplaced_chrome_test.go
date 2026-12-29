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

// TestAPositionedElementPartsTheTextsRoundIt puts one beside, at the start and at the end of
// elements of either direction, and asks where each of them stands.
func TestAPositionedElementPartsTheTextsRoundIt(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { width: 300px; height: 20px; margin-left: 100px; }
		.left { direction: ltr; unicode-bidi: bidi-override; }
		.right { direction: rtl; unicode-bidi: bidi-override; }
		.embed { direction: rtl; unicode-bidi: embed; }
		.isolate { direction: rtl; unicode-bidi: isolate; }
		.framed { padding: 0 5px; border: solid 2px; }
		.tip { position: absolute; width: 5px; height: 5px; }
	`
	// a name opens an element of that class, a slash closes it, and tip is the positioned one
	orders := []string{
		"aa tip bb", "aa tip right bb /", "right aa / tip bb", "right aa / tip right bb /", "right aa tip / bb",
		"right aa tip / right bb /", "aa right tip bb /", "right aa / right tip bb /", "aa tip left bb /",
		"left aa / tip right bb /", "left aa tip / right bb /", "embed aa tip / bb", "aa tip embed bb /",
		"isolate aa tip / bb", "aa tip isolate bb /", "right aa / isolate tip bb /", "span aa dd tip / right bb /",
		"right aa / framed right bb / tip /", "framed aa tip / right bb /",
		"right aa / framed tip bb /", "aa framed right bb tip / / cc", "right aa framed tip / bb /", "right tip / aa",
		"aa right tip /", "right aa / right tip / right bb /", "right aa / tip tip right bb /",
		"right aa right tip bb / tip / cc", "right aa left tip bb / tip / cc", "framed tip / aa", "right aa tip bb /",
	}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var pages []*ui.Node
	for _, dir := range []string{"ltr", "rtl"} {
		for _, order := range orders {
			page := html.Div(ui.Class("page"), ui.Attr("dir", dir))
			into := []*ui.Node{page}
			for word := range strings.FieldsSeq(order) {
				last := into[len(into)-1]
				switch word {
				case "/":
					into = into[:len(into)-1]
				case "tip":
					last.Append(html.Span(ui.Class("tip")))
				case "left", "right", "embed", "isolate", "framed", "span":
					held := html.Span(ui.Class(word))
					last.Append(held)
					into = append(into, held)
				default:
					last.Append(html.Span(ui.Text(word + " x")))
				}
			}
			d.Body().Append(page)
			names, pages = append(names, dir+": "+order), append(pages, page)
		}
	}
	size := geom.V2(600, 20*float32(len(pages)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect().x;
		return [...page.querySelectorAll("span:not(.tip)")].flatMap(span => {
			const at = span.getBoundingClientRect();
			return [at.x - from, at.width];
		});
	});`)
	require.NoError(t, err)
	var want [][]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, page := range pages {
		var got []float32
		dom.Walk(page, func(n *ui.Node) bool {
			if n != page && !n.IsText() && !n.HasClass("tip") {
				got = append(got, d.BorderBox(n).X-d.BorderBox(page).X, d.BorderBox(n).W)
			}

			return true
		})
		assert.InDeltaSlice(t, want[i], got, 0.6, "%s: want %.1f, got %.1f", names[i], want[i], got)
	}
}
