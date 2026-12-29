//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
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

const cutSheet = `
	body { margin: 0; font: 16px/20px sans-serif; }
	.case { position: relative; height: 90px; }
	.block { width: 40px; height: 20px; }
	.out { position: absolute; width: 30px; height: 10px; }
	.fixed { position: fixed; width: 30px; height: 10px; }
	.inline { display: inline-block; }
	.placed { left: 7px; top: 3px; }
	.near { position: relative; left: 10px; top: 4px; }
	.table { display: table; }
	.row { display: table-row; }
	.cell { display: table-cell; }
`

// TestWhatIsPlacedByAnInlineABlockCutsStandsAsInChrome holds positioned elements before,
// between and after the blocks of an inline element, where no text stands beside them.
func TestWhatIsPlacedByAnInlineABlockCutsStandsAsInChrome(t *testing.T) {
	block := func() ui.Arg { return html.Div(ui.Class("block")) }
	out := func(classes ...string) *ui.Node { return html.Div(ui.Class(classes...)) }
	cases := map[string]func(n *ui.Node) *ui.Node{
		"after":         func(n *ui.Node) *ui.Node { return html.Span(ui.Text("a"), block(), n) },
		"before":        func(n *ui.Node) *ui.Node { return html.Span(n, block(), ui.Text("a")) },
		"between":       func(n *ui.Node) *ui.Node { return html.Span(block(), n, block()) },
		"in a span":     func(n *ui.Node) *ui.Node { return html.Span(block(), html.Span(n)) },
		"past a space":  func(n *ui.Node) *ui.Node { return html.Span(block(), ui.Text(" "), n, ui.Text(" ")) },
		"in its parent": func(n *ui.Node) *ui.Node { return html.Span(ui.Class("near"), block(), n) },
	}
	kinds := map[string][]string{
		"absolute":           {"out"},
		"fixed":              {"fixed"},
		"an inline block":    {"out", "inline"},
		"at a place it says": {"out", "placed"},
	}

	d := usual.Document(css.CSS(cutSheet))
	var ids []string
	for name, page := range cases {
		for kind, classes := range kinds {
			n := out(classes...)
			id := fmt.Sprint("n", len(ids))
			n.SetAttr("id", id)
			n.SetAttr("title", name+", "+kind)
			ids = append(ids, id)
			d.Body().Append(html.Div(ui.Class("case"), page(n)))
		}
	}

	standAsInChrome(t, d, ids)
}

// TestWhatACutInlineInATablePlacesStandsAsInChrome holds what an inline element that blocks
// cut places in a table's cell, of an element or anonymous, in a relative inline element
// that moves the whole table.
func TestWhatACutInlineInATablePlacesStandsAsInChrome(t *testing.T) {
	block := func() ui.Arg { return html.Div(ui.Class("block")) }
	held := func(n *ui.Node) *ui.Node { return html.Span(ui.Text("a"), block(), n) }
	near := func(n *ui.Node) *ui.Node { return html.Span(ui.Class("near"), n) }
	of := func(class string, n *ui.Node) *ui.Node { return html.Div(ui.Class(class), n) }
	cases := map[string]func(n *ui.Node) *ui.Node{
		"loose in a row":         func(n *ui.Node) *ui.Node { return near(of("row", held(n))) },
		"loose in a table":       func(n *ui.Node) *ui.Node { return near(of("table", held(n))) },
		"in a cell":              func(n *ui.Node) *ui.Node { return near(of("cell", held(n))) },
		"moved in a row too":     func(n *ui.Node) *ui.Node { return near(of("row", near(held(n)))) },
		"moved in a row alone":   func(n *ui.Node) *ui.Node { return html.Span(of("row", near(held(n)))) },
		"a row in no inline":     func(n *ui.Node) *ui.Node { return of("row", held(n)) },
		"moved from further out": func(n *ui.Node) *ui.Node { return near(html.Div(of("row", held(n)))) },
	}
	kinds := map[string][]string{
		"absolute":           {"out"},
		"fixed":              {"fixed"},
		"at a place it says": {"out", "placed"},
		"a block":            {"block"},
	}

	d := usual.Document(css.CSS(cutSheet))
	var ids []string
	for name, page := range cases {
		for kind, classes := range kinds {
			n := html.Div(ui.Class(classes...))
			id := fmt.Sprint("n", len(ids))
			n.SetAttr("id", id)
			n.SetAttr("title", name+", "+kind)
			ids = append(ids, id)
			d.Body().Append(html.Div(ui.Class("case"), page(n)))
		}
	}
	standAsInChrome(t, d, ids)
}

// standAsInChrome holds the box of each element of d that ids names to Chrome's.
func standAsInChrome(t *testing.T, d *ui.Document, ids []string) {
	t.Helper()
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
		n := d.ByID(id)
		title, _ := n.Attr("title")
		got := d.BorderBox(n)
		assert.InDeltaSlice(
			t,
			want[i][:],
			[]float32{got.X, got.Y, got.W, got.H},
			0.5,
			"%s: Chrome %v, ember %v",
			title,
			want[i],
			got,
		)
		assert.NotNil(t, dom.Data(n).Placed, title)
	}
}
