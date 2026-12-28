//go:build chrome

package ui_test

import (
	"encoding/json"
	"math"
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

// TestAnIndentedLineTakesTheRoomItHas lays out a text that fits on one line with its
// text-indent, and one that does not, in each kind of box, sized by its container or by
// the text.
func TestAnIndentedLineTakesTheRoomItHas(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { width: 300px; margin-bottom: 5px; }
		.short { width: 90px; }
		.in-flex { display: flex; }
		.in-grid { display: grid; }
		.in-shrunk-grid { display: grid; justify-items: start; }
	`
	type sample struct{ page, box, indent, text string }
	var samples []sample
	for _, indent := range []string{"25px", "10%", "50%", "-10%", "calc(5% + 5px)"} {
		for _, dir := range []string{"ltr", "rtl"} {
			for _, page := range []string{"", "in-flex", "in-grid", "in-shrunk-grid", "short"} {
				for _, box := range []string{
					"", "display: inline-block", "float: left", "width: fit-content", "width: max-content",
					"width: min-content", "white-space: nowrap; display: inline-block", "position: relative; display: table",
				} {
					for _, text := range []string{"some text here", "one"} {
						samples = append(samples, sample{page, box, "text-indent: " + indent + "; direction: " + dir, text})
					}
				}
			}
		}
	}

	d := usual.Document(css.CSS(sheet))
	boxes := make([]*ui.Node, len(samples))
	for i, s := range samples {
		boxes[i] = html.Div(ui.Class("box"), css.Style(s.box+"; "+s.indent), ui.Text(s.text))
		d.Body().Append(html.Div(css.Style("display: flow-root"), html.Div(ui.Class("page", s.page), boxes[i])))
	}
	size := geom.V2(500, 300)
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".box")].map(box => {
		const r = box.getBoundingClientRect();
		return [Math.round(r.width), Math.round(r.height)];
	});`)
	require.NoError(t, err)
	var want [][2]float32
	require.NoError(t, json.Unmarshal(found, &want))
	require.Len(t, want, len(samples))

	d.Layout(size)

	for i, s := range samples {
		got := [2]float32{float32(math.Round(float64(d.BorderBox(boxes[i]).W))),
			float32(math.Round(float64(d.BorderBox(boxes[i]).H)))}
		assert.Equal(t, want[i], got, "%+v", s)
	}
}
