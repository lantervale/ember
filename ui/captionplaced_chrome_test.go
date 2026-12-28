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

// TestWhatACaptionPlacesStandsAsInChrome holds an element out of the flow in a table's
// caption, on top and at the bottom, in a table of plain cells and in one with a wide one.
func TestWhatACaptionPlacesStandsAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
		body { margin: 0; font: 16px/20px sans-serif; }
		.case { height: 90px; }
		.near { position: relative; }
		.bottom { caption-side: bottom; }
		.moved { padding: 3px 5px; }
		.line { width: 60px; height: 20px; }
		.absolute { position: absolute; width: 30px; height: 10px; }
		.fixed { position: fixed; width: 30px; height: 10px; }
		.placed { left: 7px; top: 3px; }
		td { width: 80px; height: 20px; }
	`))
	var ids []string
	add := func(id, caption, table, placed string, cell ...ui.Arg) {
		ids = append(ids, id)
		out := html.Div(ui.ID(id), ui.Class(placed))
		named := html.Caption(ui.Attr("class", caption), html.Div(ui.Class("line")), out)
		rows := html.Tbody(html.Tr(html.Td(cell...), html.Td()), html.Tr(html.Td(), html.Td()))
		d.Body().Append(html.Div(ui.Class("case"), html.Table(ui.Attr("class", table), named, rows)))
	}
	add("plain", "", "", "absolute")
	add("fixed", "", "", "fixed")
	add("padded", "moved", "", "absolute")
	add("bottom", "bottom", "", "absolute")
	add("near", "near", "", "absolute")
	add("in-table", "", "near", "absolute")
	add("spans", "", "", "absolute", ui.Attr("rowspan", "2"))
	d.ByID("in-table").AddClass("placed")

	size := geom.V2(400, 700)
	js, err := json.Marshal(ids)
	require.NoError(t, err)
	found, err := uichrome.Eval(d, size, `return `+string(js)+`.map(id => {
		const r = document.getElementById(id).getBoundingClientRect();
		return [r.x, r.y, r.width, r.height];
	});`)
	require.NoError(t, err)
	var want [][4]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)
	for i, id := range ids {
		got := d.BorderBox(d.ByID(id))
		assert.InDeltaSlice(
			t,
			want[i][:],
			[]float32{got.X, got.Y, got.W, got.H},
			0.5,
			"%s: Chrome %v, ember %v",
			id,
			want[i],
			got,
		)
	}
}
