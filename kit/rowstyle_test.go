package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uitest"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// selectedTable is a table of rows, the first selected, laid out in the page of a program
// that gives it options, in a box given above, if any.
func selectedTable(rows []*ui.Node, above ui.Arg, options ...ui.DocumentOption) *ui.Document {
	table := kit.Table([]*ui.Node{kit.TableColumn("Name"), kit.TableColumn("Size")}, rows)
	page := html.Div(table)
	if above != nil {
		above.Apply(page)
	}

	d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, options...)...)
	d.Body().Append(page)
	d.SetSelected(kit.TableGrid(table), 0)
	d.Layout(geom.V2(400, 400))

	return d
}

func valueOf(t *testing.T, d *ui.Document, n *ui.Node, property string) string {
	t.Helper()
	value, read := css.ComputedValue(d, n, property)
	require.True(t, read, property)

	return value
}

func TestTheCellsOfASelectedRowAreItsBand(t *testing.T) {
	for name, row := range map[string]*ui.Node{
		"the kit's":         kit.TableRow("walls", "24 KB"),
		"of HTML":           html.Tr(html.Td(ui.Text("walls")), html.Td(ui.Text("24 KB"))),
		"the kit's and one": withCell(kit.TableRow("walls"), html.Td(ui.Text("24 KB"))),
	} {
		t.Run(name, func(t *testing.T) {
			below := kit.TableRow("floors", "9 KB")
			d := selectedTable([]*ui.Node{row, below}, nil)
			first, last := kit.CellOf(row, 0), kit.CellOf(row, 1)

			for _, cell := range []*ui.Node{first, last} {
				assert.Equal(t, "#e0a040", valueOf(t, d, cell, "background-color"))
				assert.Equal(t, "#2a1a08", valueOf(t, d, cell, "color"))
			}
			assert.Equal(t, "4px", valueOf(t, d, first, "border-top-left-radius"))
			assert.Equal(t, "0px", valueOf(t, d, first, "border-top-right-radius"))
			assert.Equal(t, "4px", valueOf(t, d, last, "border-bottom-right-radius"))
			assert.Equal(t, "#00000000", valueOf(t, d, kit.CellOf(below, 0), "background-color"))
		})
	}
}

func withCell(row, cell *ui.Node) *ui.Node {
	row.Append(cell)

	return row
}

func TestAProgramAlwaysChangesASelectedCell(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	paint := style.BackgroundColor(blue)
	rule := func(s selector.Subject) ui.DocumentOption {
		return ui.Styles(style.Sheet("mine", style.Rule(s, paint)))
	}

	for name, c := range map[string]struct {
		cell, above ui.Arg
		options     []ui.DocumentOption
	}{
		"by a class":            {cell: ui.Class("mine"), options: []ui.DocumentOption{rule(selector.Class("mine"))}},
		"by the plainest rule":  {options: []ui.DocumentOption{rule(selector.Any())}},
		"by a style of its own": {cell: ui.Styled(paint)},
		"by a variable above":   {above: ui.Styled(style.Set(kit.RowSelectedColor, blue))},
	} {
		t.Run(name, func(t *testing.T) {
			row := kit.TableRow("walls", "24 KB")
			cell := kit.CellOf(row, 0)
			if c.cell != nil {
				c.cell.Apply(cell)
			}

			d := selectedTable([]*ui.Node{row}, c.above, c.options...)

			assert.Equal(t, "#0000ff", valueOf(t, d, cell, "background-color"))
		})
	}
}

func TestATableInsideASelectedRowKeepsItsOwnColours(t *testing.T) {
	inside := kit.TableRow("a tile")
	holder := kit.TableRow("walls")
	kit.CellOf(holder, 0).Append(kit.Table([]*ui.Node{kit.TableColumn("Tile")}, []*ui.Node{inside}))
	d := selectedTable([]*ui.Node{holder}, nil)

	cell := kit.CellOf(inside, 0)

	assert.Equal(t, "#00000000", valueOf(t, d, cell, "background-color"))
	assert.Equal(t, "0px", valueOf(t, d, cell, "border-top-left-radius"))
}

func TestTheRowsOfAFooterHaveNoStripes(t *testing.T) {
	last := kit.TableRow("Total", "35 KB")
	footer := html.Tfoot(kit.TableRow("Files", "3"), last)
	table := kit.Table(
		[]*ui.Node{kit.TableColumn("Name"), kit.TableColumn("Size")},
		[]*ui.Node{kit.TableRow("walls", "24 KB")},
		footer,
	)
	d := usual.Document(kit.Theme())
	d.Body().Append(table)

	d.Layout(geom.V2(300, 300))
	assert.Equal(t, "#00000000", valueOf(t, d, last, "background-color"))

	uitest.Pin(d, last, dom.Hover)
	d.Layout(geom.V2(300, 300))
	assert.Equal(t, "#00000000", valueOf(t, d, last, "background-color"), "under the pointer")
}
