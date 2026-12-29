package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/box"
)

// TestTheEdgesOfATableFollowTheLookOfABorder changes how a border looks, and not how wide it is,
// on each part of a table whose borders collapse: the edges the table draws are those of the same
// table laid out with it from the start (WPT CSS2/tables/border-collapse-dynamic-*).
func TestTheEdgesOfATableFollowTheLookOfABorder(t *testing.T) {
	type table struct {
		doc   *ui.Document
		whole *ui.Node
		parts map[string]*ui.Node
	}
	made := func() table {
		group, column := html.Colgroup(), html.Col()
		group.Append(column)
		cell := html.Td(ui.Text("c"))
		row := html.Tr(html.Td(ui.Text("a")), cell, html.Td(ui.Text("b")))
		body := html.Tbody(row)
		whole := html.Table(
			html.Colgroup(html.Col()), group, html.Colgroup(html.Col()),
			html.Tbody(html.Tr(html.Td(), html.Td(), html.Td())),
			body,
		)
		d := usual.Document(css.CSS(`
			table { border-collapse: collapse; }
			td { border: 4px solid green; }
		`))
		d.Body().Append(whole)

		return table{d, whole, map[string]*ui.Node{
			"table": whole, "column group": group, "column": column, "row group": body, "row": row, "cell": cell,
		}}
	}
	edges := func(of table) []box.Edge {
		of.doc.Layout(geom.V2(300, 200))

		drawn, placed := dom.Data(of.whole).Placed.(*box.Box)
		require.True(t, placed)

		return drawn.Collapsed
	}

	const before = "border: 9px solid green"
	for _, name := range []string{"table", "column group", "column", "row group", "row", "cell"} {
		for _, after := range []string{"border: 9px solid yellow", "border: 9px dashed green", "border: 9px hidden green"} {
			changed, fresh := made(), made()
			css.SetStyle(changed.parts[name], before)
			was := edges(changed)

			css.SetStyle(changed.parts[name], after)
			css.SetStyle(fresh.parts[name], after)

			assert.Equal(t, edges(fresh), edges(changed), "%s: %s", name, after)
			assert.NotEqual(t, was, edges(changed), "%s: %s", name, after)
		}
	}
}
