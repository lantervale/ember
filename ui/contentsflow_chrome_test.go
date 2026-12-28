//go:build chrome

package ui_test

import (
	"encoding/json"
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

// TestWhatContentsSaysOfItsPlaceCountsForNothingInChrome holds the first letter and the
// first line of a block, and the insets a script reads, through a display: contents
// element that says it is out of the flow, or holds what is.
func TestWhatContentsSaysOfItsPlaceCountsForNothingInChrome(t *testing.T) {
	const sheet = `
		body { margin: 0; font: 16px/20px Go; }
		.none { display: contents; }
		.letter::first-letter { font-size: 40px; }
		.line::first-line { font-size: 40px; }
		.holder { position: relative; width: 100px; height: 30px; }
		.box { position: absolute; left: 10px; top: 3px; width: 20px; height: 5px; }
	`
	size := geom.V2(400, 300)
	for _, said := range []string{
		"color: red",
		"position: absolute",
		"position: fixed",
		"position: relative",
		"float: left",
		"transform: rotate(3deg)",
	} {
		t.Run(said, func(t *testing.T) {
			none := func(held ...ui.Arg) *ui.Node {
				return html.Div(append([]ui.Arg{ui.Class("none"), css.Style(said)}, held...)...)
			}
			absolute := html.Div(ui.Class("box"))
			d := usual.Document(css.CSS(sheet))
			d.Body().Append(
				html.Div(ui.Class("letter"), none(html.Span(ui.Text("Hello")))),
				html.Div(ui.Class("line"), none(html.Span(ui.Text("Hello")))),
				html.Div(ui.Class("holder"), none(absolute)),
			)

			uichrome.Match(t, d, size)

			out, err := uichrome.Eval(d, size, `const read = getComputedStyle(document.querySelector(".box"));
				return [read.right, read.bottom];`)
			require.NoError(t, err)
			var want [2]string
			require.NoError(t, json.Unmarshal(out, &want))
			right, _ := css.ComputedValue(d, absolute, "right")
			bottom, _ := css.ComputedValue(d, absolute, "bottom")

			assert.Equal(t, want, [2]string{right, bottom})
		})
	}
}
