package kit_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

func fileTable(rows ...*ui.Node) *ui.Node {
	columns := []*ui.Node{
		kit.TableColumn("Name"),
		kit.TableColumn("Size", kit.ColumnAlign("right")),
	}

	return kit.Table(columns, rows)
}

func TestAnAddedRowIsTheTablesLastAndTakesItsColumnsAlignment(t *testing.T) {
	walls := kit.TableRow("walls.tsj", "24 KB")
	props := kit.TableRow("props.tsj", "9 KB")
	doors := kit.TableRow("doors.tsj", "3 KB")
	table := fileTable(walls)
	s := show(t, table)

	kit.AddRow(table, props, doors)
	s.frames(1)
	s.click(doors)

	assert.Equal(t, []*ui.Node{walls, props, doors}, kit.TableRows(table))
	assert.True(t, kit.CellOf(props, 1).HasClass("kit-right"))
	assert.False(t, kit.CellOf(props, 0).HasClass("kit-right"))
	assert.Equal(t, 2, s.doc.Selected(kit.TableGrid(table)))
}

func TestATableStartsEmptyAndIsFilledLater(t *testing.T) {
	table := fileTable()
	row := kit.TableRow("walls.tsj", "24 KB")

	kit.AddRow(table, row)

	assert.Equal(t, []*ui.Node{row}, kit.TableRows(table))
}

func TestAnAddedRowUnderACellThatSpansDownKeepsItsColumns(t *testing.T) {
	first := html.Tr(
		html.Td(ui.Attr("rowspan", "2"), ui.Text("walls.tsj")),
		html.Td(ui.Text("24 KB")),
	)
	table := fileTable(first)
	second := kit.TableRow("6 KB")

	kit.AddRow(table, second)

	assert.True(t, kit.CellOf(second, 0).HasClass("kit-right"), "it stands in Size's column")
}

func TestARowKeepsNoAlignmentOfARemovedCellThatSpannedDown(t *testing.T) {
	first := html.Tr(
		html.Td(ui.Attr("rowspan", "2"), ui.Text("walls.tsj")),
		html.Td(ui.Text("24 KB")),
	)
	table := fileTable(first)
	second := kit.TableRow("6 KB")
	kit.AddRow(table, second)

	kit.RemoveRow(table, first)

	assert.False(t, kit.CellOf(second, 0).HasClass("kit-right"), "it stands in Name's column now")
}

func TestACellAlignedByItsProgramStaysSo(t *testing.T) {
	first := kit.TableRow("walls.tsj", "24 KB")
	kit.CellOf(first, 0).AddClass("kit-center")
	second := kit.TableRow("props.tsj", "9 KB")
	table := fileTable(first, second)

	kit.RemoveRow(table, second)

	assert.True(t, kit.CellOf(first, 0).HasClass("kit-center"))
}

func BenchmarkAddRow(b *testing.B) {
	table := fileTable()
	for b.Loop() {
		kit.AddRow(table, kit.TableRow("walls.tsj", "24 KB"))
	}
}

func TestARowIsAddedOverTheFooter(t *testing.T) {
	columns := []*ui.Node{kit.TableColumn("Name")}
	total := kit.TableRow("1 file")
	table := kit.Table(columns, nil, html.Tfoot(total))
	row := kit.TableRow("walls.tsj")

	kit.AddRow(table, row)
	s := show(t, table)

	assert.Equal(t, []*ui.Node{row}, kit.TableRows(table))
	assert.Less(t, s.doc.BorderBox(row).Y, s.doc.BorderBox(total).Y)
	assert.Equal(t, -1, s.doc.Selected(kit.TableGrid(table)))
}

func TestTheSelectionStaysOnItsRowWhenAnotherIsRemoved(t *testing.T) {
	walls := kit.TableRow("walls.tsj", "24 KB")
	props := kit.TableRow("props.tsj", "9 KB")
	table := fileTable(walls, props)
	s := show(t, table)
	s.click(props)

	kit.RemoveRow(table, walls)

	assert.Equal(t, []*ui.Node{props}, kit.TableRows(table))
	assert.Equal(t, 0, s.doc.Selected(kit.TableGrid(table)))
}

func TestARemovedRowIsNoLongerSelectedNorWhenItComesBack(t *testing.T) {
	walls := kit.TableRow("walls.tsj", "24 KB")
	props := kit.TableRow("props.tsj", "9 KB")
	table := fileTable(walls, props)
	s := show(t, table)
	grid := kit.TableGrid(table)
	s.click(walls)

	kit.RemoveRow(table, walls)
	assert.Equal(t, -1, s.doc.Selected(grid))

	kit.AddRow(table, walls)
	assert.Equal(t, -1, s.doc.Selected(grid))
}

func TestARowOfAnotherTableIsLeftWhereItIs(t *testing.T) {
	row := kit.TableRow("walls.tsj", "24 KB")
	its := fileTable(row)

	kit.RemoveRow(fileTable(), row)

	assert.Equal(t, []*ui.Node{row}, kit.TableRows(its))
}

func ExampleAddRow() {
	columns := []*ui.Node{
		kit.TableColumn("Task"),
		kit.TableColumn("Priority"),
	}
	tasks := kit.Table(columns, nil)

	kit.AddRow(tasks, kit.TableRow("Buy milk", "High"))
	kit.AddRow(tasks, kit.TableRow("Water the plants", "Low"))

	first := kit.TableRows(tasks)[0]
	kit.RemoveRow(tasks, first)

	fmt.Println(len(kit.TableRows(tasks)))
	// Output: 1
}
