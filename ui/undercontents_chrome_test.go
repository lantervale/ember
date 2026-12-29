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

const contentsSheet = `
	body { margin: 0; font: 16px/20px sans-serif; }
	.flex { display: flex; }
	.inline-flex { display: inline-flex; }
	.grid { display: grid; }
	.block { display: block; }
	.clamp { display: -webkit-box; }
	.contents { display: contents; }
	.float { float: left; }
	.wide { width: 30px; height: 10px; }
`

type standing struct {
	Display string     `json:"display"`
	Place   [4]float32 `json:"place"`
}

// TestWhatStandsUnderContentsIsTheItemItIsInChrome holds inline elements in containers,
// one and two display: contents boxes down: their display in each, their place where they
// are items.
func TestWhatStandsUnderContentsIsTheItemItIsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(contentsSheet))
	contents := func(children ...*ui.Node) *ui.Node {
		n := html.Div(ui.Class("contents"))
		n.Append(children...)

		return n
	}
	var ids []string
	for _, container := range []string{"flex", "inline-flex", "grid", "block", "clamp"} {
		named := func(n *ui.Node, what string) *ui.Node {
			id := fmt.Sprintf("%s-%s", container, what)
			n.SetAttr("id", id)
			ids = append(ids, id)

			return n
		}
		link := named(html.A(ui.Text("a"), html.Div(ui.Class("wide"))), "link")
		span := named(html.Span(ui.Text("bc")), "span")
		float := named(html.Div(ui.Class("float", "wide")), "float")
		deep := named(html.Span(ui.Text("d")), "deep")
		holder := html.Div(ui.Class(container))
		holder.Append(contents(link, span), contents(contents(deep), float))
		d.Body().Append(html.Div(holder))
	}

	size := geom.V2(400, 300)
	js, err := json.Marshal(ids)
	require.NoError(t, err)
	found, err := uichrome.Eval(d, size, `return `+string(js)+`.map(id => {
		const e = document.getElementById(id);
		const r = e.getBoundingClientRect();
		const s = getComputedStyle(e);
		return { display: s.display, place: [r.x, r.y, r.width, r.height] };
	});`)
	require.NoError(t, err)
	var want []standing
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)
	for i, id := range ids {
		n := d.ByID(id)
		display, _ := css.ComputedValue(d, n, "display")
		assert.Equal(t, want[i].Display, display, id)
		if strings.HasPrefix(id, "block") || strings.HasPrefix(id, "clamp") {
			continue
		}

		got := d.BorderBox(n)
		assert.InDeltaSlice(
			t,
			want[i].Place[:],
			[]float32{got.X, got.Y, got.W, got.H},
			0.5,
			"%s: Chrome %v, ember %v",
			id,
			want[i].Place,
			got,
		)
	}
}
