package paint //nolint:testpackage // white-box: builds box trees by hand

import (
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cut is a table of one row of two cells 40 by 20, 2 apart, columns cut
// in two: each cell's parts, 8 and 12 high, a column apart (100 points),
// as ui/layout leaves a box cut over columns: the table, the row and the
// cells with their Fragments in their own space, Pos and Size the
// union's.
func cut(column, row color.Color) *box.Box {
	cell := func(x float32) *box.Box {
		c := el(x, 0, 140, 20, tablePart(computed.TableCell, color.Color{}))
		c.Broken = true
		c.Fragments = []geom.Rect{{X: 0, Y: 0, W: 40, H: 8}, {X: 100, Y: 8, W: 40, H: 12}}
		return c
	}
	r0 := el(2, 2, 182, 20, tablePart(computed.TableRow, row), cell(0), cell(42))
	r0.Broken = true
	r0.Fragments = []geom.Rect{{X: 0, Y: 0, W: 82, H: 8}, {X: 100, Y: 8, W: 82, H: 12}}
	first := el(2, 2, 40, 20, tablePart(computed.TableColumn, column))
	t := el(10, 10, 186, 24, func(st *computed.Computed) { st.Table = true }, first, r0)
	t.Broken = true
	t.Fragments = []geom.Rect{{X: 0, Y: 0, W: 86, H: 10}, {X: 100, Y: 10, W: 86, H: 14}}
	return t
}

// A row's or a column's background behind a cell columns cut is painted
// behind each of the cell's parts, where the cut put them, once each,
// never over the cell's union, which would cover the border-spacing and
// the other column; a table column's track follows the row's parts
// (WPT css-break/table/table-{row,col,section}-paint-*).
func TestATablePartsBackgroundFollowsACellCutOverColumns(t *testing.T) {
	r := newRecorder()
	Paint(r, tree(cut(red, white)))

	assert.Equal(t, []geom.Rect{
		{X: 12, Y: 12, W: 40, H: 8}, {X: 54, Y: 12, W: 40, H: 8},
		{X: 112, Y: 20, W: 40, H: 12}, {X: 154, Y: 20, W: 40, H: 12},
	}, rectsOf(r, white), "the row behind each part of each cell, column by column")
	assert.Equal(t, []geom.Rect{{X: 12, Y: 12, W: 40, H: 8}, {X: 112, Y: 20, W: 40, H: 12}}, rectsOf(r, red),
		"the column behind each part of its cell, its track moved with the table's part")
}

// A column's picture is placed in the column's piece in each column of
// the cut: the column's box cut to the flow that column holds, moved
// where the table's part stands, as Chrome places it.
func TestATableColumnsPictureMovesWithTheCutCells(t *testing.T) {
	table := cut(color.Color{}, color.Color{})
	column := table.Children[0]
	stacked(column.Style, computed.BackgroundLayer{
		Image: computed.Image{Gradient: &computed.Gradient{Angle: 90, Stops: stops(red, blue)}}, Position: computed.TopLeft,
	})
	r := newRecorder()
	Paint(r, tree(table))

	g := r.of("gradient")
	require.Len(t, g, 2, "once a part of its cell")
	assert.Equal(t, geom.Rect{X: 12, Y: 12, W: 40, H: 8}, g[0].Clip)
	assert.Equal(t, geom.Rect{X: 12, Y: 12, W: 40, H: 8}, g[0].Rect, "over the column's piece in the first column")
	assert.Equal(t, geom.Rect{X: 112, Y: 20, W: 40, H: 12}, g[1].Clip)
	assert.Equal(t, geom.Rect{X: 112, Y: 20, W: 40, H: 12}, g[1].Rect, "over its piece in the second")
}
