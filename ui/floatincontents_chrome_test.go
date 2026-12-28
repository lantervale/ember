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

// TestAFloatInAnElementOfNoBoxStandsAsInChrome holds a float in an inline element, through
// one of display: contents, whose own position and float say nothing as it has no box.
func TestAFloatInAnElementOfNoBoxStandsAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
		body { margin: 0; font: 16px/20px sans-serif; }
		.contents { display: contents; }
		.absolute { position: absolute; }
		.fixed { position: fixed; }
		.left { float: left; }
		.float { float: left; width: 30px; height: 10px; }
		.case { height: 40px; }
	`))
	ids := []string{"plain", "absolute", "fixed", "left"}
	for _, id := range ids {
		float := html.Div(ui.ID(id), ui.Class("float"))
		without := html.Div(ui.Class("contents", id), float)
		d.Body().Append(html.Div(ui.Class("case"), html.Span(without, ui.Text("words"))))
	}

	size := geom.V2(400, 300)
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
