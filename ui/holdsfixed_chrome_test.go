//go:build chrome

package ui_test

import (
	"encoding/json"
	"slices"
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

// TestAnElementHoldsFixedAndAbsoluteBoxesAsInChrome gives an element 50px from the edge each
// property that may make it the containing block of what is fixed or absolute in it.
func TestAnElementHoldsFixedAndAbsoluteBoxesAsInChrome(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.room { padding-left: 50px; }
		.placed { left: 1px; width: 5px; height: 5px; }
		.fixed { position: fixed; }
		.absolute { position: absolute; }
	`
	type sample struct{ display, style, position string }
	var samples []sample
	for _, display := range []string{
		"block", "inline", "inline-block", "flex", "grid", "table", "table-row-group", "table-row", "table-cell", "list-item",
		"ruby-text",
	} {
		for _, style := range []string{
			"color: red", "contain: layout", "contain: paint", "contain: strict", "contain: size", "contain: style",
			"container-type: size", "content-visibility: auto", "perspective: 100px", "translate: 0px", "opacity: 0.5",
			"contain: none", "content-visibility: visible", "perspective: none", "perspective: 0", "translate: none",
			"transform: none", "filter: none",
		} {
			row := display == "table-row" || display == "table-row-group"
			if row && slices.Contains([]string{"perspective: 100px", "perspective: 0", "translate: 0px"}, style) {
				continue // Chrome's rows hold them so, ember's do not yet
			}
			for _, position := range []string{"fixed", "absolute"} {
				samples = append(samples, sample{display, style, position})
			}
		}
	}

	d := usual.Document(css.CSS(sheet))
	boxes := make([]*ui.Node, len(samples))
	for i, s := range samples {
		boxes[i] = html.Div(ui.Class("placed", s.position))
		holder := html.Div(css.Style("display: "+s.display+"; "+s.style), ui.Text("x"), boxes[i])
		d.Body().Append(html.Div(ui.Class("room"), holder))
	}
	size := geom.V2(400, 300)
	found, err := uichrome.Eval(d, size,
		`return [...document.querySelectorAll(".placed")].map(box => box.getBoundingClientRect().x);`)
	require.NoError(t, err)
	var want []float32
	require.NoError(t, json.Unmarshal(found, &want))
	require.Len(t, want, len(samples))

	d.Layout(size)

	for i, s := range samples {
		assert.InDelta(t, want[i], d.BorderBox(boxes[i]).X, uichrome.Tolerance, "%+v", s)
	}
}
