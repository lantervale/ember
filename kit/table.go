package kit

import (
	"strconv"

	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// TableColumn is a Table's column: a cell reading title. ColumnWidth,
// ColumnAlign and Sortable set it up.
func TableColumn(title string, args ...ui.Arg) *ui.Node {
	return newTitle(append([]ui.Arg{ui.Text(title)}, args...)...)
}

// ColumnWidth gives a column at least w points; the others share the
// rest.
func ColumnWidth(w float32) ui.Arg {
	return ui.Styled(style.Width(points(w)))
}

// ColumnAlign aligns a column's title and cells: "right" for sizes, or
// "center".
func ColumnAlign(align string) ui.Arg { return ui.Class("kit-" + align) }

// Sortable lets a press on the column's title sort the rows by its cells,
// ascending then reversed: by each cell's SortValue, else its text, as
// numbers when both read as one, else ignoring case.
func Sortable() ui.Arg { return ui.Attr("aria-sort", "none") }

// NoHeader hides a Table's titles.
func NoHeader() ui.Arg { return ui.Class("kit-no-header") }

// TableRow is a row of a Table, one cell per text.
func TableRow(cells ...string) *ui.Node {
	r := newDataRow()
	for _, c := range cells {
		r.Append(newCell(ui.Text(c)))
	}
	return r
}

// CellOf is row's cell in column i, the one spanning it when cells before
// span several; nil past the row's end. It counts the row's own colspans,
// not cells spanning down into it from the rows above.
func CellOf(row *ui.Node, i int) *ui.Node {
	col := 0
	for _, c := range row.Children() {
		if c.IsText() {
			continue
		}
		if col += colspan(c); i < col {
			return c
		}
	}
	return nil
}

// colspan and rowspan are how many columns and rows the cell c spans, as
// layout reads them; a rowspan of 0 counts as 1 here.
func colspan(c *ui.Node) int { return spanOf(c, "colspan", 1000) }
func rowspan(c *ui.Node) int { return spanOf(c, "rowspan", 65534) }

func spanOf(c *ui.Node, name string, most int) int {
	v, _ := c.Attr(name)
	n, err := strconv.Atoi(v)
	if err != nil {
		return 1
	}
	return min(max(n, 1), most)
}

// SortValue is what row sorts by in column i, rather than its text, such
// as a size in bytes for "24 KB"; for columns one cell spans, it is that
// cell's, the last set winning.
func SortValue(row *ui.Node, i int, value string) { CellOf(row, i).SetAttr("data-sort", value) }

// SetDimmed shows row greyed out, never selected.
func SetDimmed(row *ui.Node, on bool) {
	if on {
		row.SetAttr("aria-disabled", "true")
	} else {
		row.RemoveAttr("aria-disabled")
	}
}

// Table is a box of class "kit-table" that scrolls, holding
// a table of role grid with columns' titles over rows. ui gives it
// WAI-ARIA's grid behaviour: a click or the arrows select a row
// (ui.Changed for TableGrid), Enter or a double click activate it
// (ui.Submitted for TableGrid), and a Sortable title sorts the rows
// (ui.Clicked for the title); Document.Selected and SetSelected of
// TableGrid read and set the selected row. An html.Caption or html.Tfoot
// among args goes in the grid, the caption over it and the footer's rows
// under the body, aligned as its columns; every other arg goes on the
// div, such as NoHeader.
func Table(columns, rows []*ui.Node, args ...ui.Arg) *ui.Node {
	head := titlesRow(columns)
	body := ui.Element(rowsName)
	if align(columns, rows) {
		body.SetAttr(spansDown, "")
	}
	body.Append(rows...)
	grid := playing(gridName, "grid", nil)
	var foot *ui.Node
	div := []ui.Arg{ui.Class("kit-table"), grid}
	for _, a := range args {
		switch n, _ := a.(*ui.Node); {
		case n != nil && n.TagName() == "caption":
			grid.Append(n)
		case n != nil && n.TagName() == "tfoot":
			foot = n
			align(columns, n.Children())
		default:
			div = append(div, a)
		}
	}
	grid.Append(ui.Element(titlesName, head), body)
	if foot != nil {
		grid.Append(foot)
	}
	return newBox(div...)
}

// titlesRow is the row of the titles, each a column's header whatever it is made of. Without
// titles it is no row of the grid.
func titlesRow(columns []*ui.Node) *ui.Node {
	if len(columns) == 0 {
		return ui.Element(rowName)
	}

	row := newRow()
	for _, title := range columns {
		if _, told := title.Attr("role"); !told {
			title.SetAttr("role", "columnheader")
		}
		row.Append(title)
	}

	return row
}

// alignAttribute holds a cell's alignment, for its style.
const alignAttribute = "data-align"

// align gives each cell of rows its column's kit-right or kit-center, and
// reports whether one of them spans down into the rows under it.
func align(columns, rows []*ui.Node) bool {
	return eachCell(columns, rows, func(cell *ui.Node, alignment string) {
		cell.AddClass("kit-" + alignment)
		cell.SetAttr(alignAttribute, alignment)
	})
}

// unalign takes back from the cells of rows what align gave them.
func unalign(columns, rows []*ui.Node) {
	eachCell(columns, rows, func(cell *ui.Node, alignment string) {
		cell.RemoveClass("kit-" + alignment)
		cell.RemoveAttr(alignAttribute)
	})
}

// eachCell gives f each cell of rows that stands in an aligned column, and
// that column's alignment: the columns found past titles spanning several and
// cells spanning down from the rows above. It reports whether a cell of
// rows spans down.
func eachCell(columns, rows []*ui.Node, f func(cell *ui.Node, alignment string)) bool {
	var heads []*ui.Node
	for _, c := range columns {
		for range colspan(c) {
			heads = append(heads, c)
		}
	}

	spans := false
	var busy []int
	for _, r := range rows {
		col := 0
		for _, cell := range r.Children() {
			if cell.IsText() {
				continue
			}
			for col < len(busy) && busy[col] > 0 {
				col++
			}
			for len(busy) < col+colspan(cell) {
				busy = append(busy, 0)
			}
			for k := col; k < col+colspan(cell); k++ {
				busy[k] = rowspan(cell)
			}
			spans = spans || rowspan(cell) > 1
			if col < len(heads) {
				for _, alignment := range []string{"right", "center"} {
					if heads[col].HasClass("kit-" + alignment) {
						f(cell, alignment)
					}
				}
			}
			col += colspan(cell)
		}
		for k := range busy {
			busy[k] = max(busy[k]-1, 0)
		}
	}

	return spans
}

// spansDown is the attribute of a table's rows when a cell of one spans into
// those under it: a row that comes or goes can then move the cells of others
// to another column, and all of them are aligned again.
const spansDown = "data-spans-down"

// TableGrid is table's grid, whose events a Table's are.
func TableGrid(table *ui.Node) *ui.Node {
	for _, c := range table.Children() {
		if c.TagName() == gridName {
			return c
		}
	}
	return nil
}

// TableRows are table's rows, in the order they show.
func TableRows(table *ui.Node) []*ui.Node { return partOf(TableGrid(table), rowsName).Children() }

// AddRow puts rows at the end of table, their cells aligned as its
// columns. A sorted table is not sorted again: call SortedBy after.
func AddRow(table *ui.Node, rows ...*ui.Node) {
	grid := TableGrid(table)
	columns := columnsOf(grid)
	body := partOf(grid, rowsName)
	body.Append(rows...)

	if align(columns, rows) {
		body.SetAttr(spansDown, "")
	}
	if _, spanned := body.Attr(spansDown); spanned {
		unalign(columns, rows)
		align(columns, body.Children())
	}
}

// RemoveRow takes row out of table, and its selection with it: no row is
// selected then. A row that is not table's stays where it is.
func RemoveRow(table, row *ui.Node) {
	grid := TableGrid(table)
	body := partOf(grid, rowsName)
	if row.Parent() != body {
		return
	}

	row.RemoveAttr("aria-selected")
	if _, spanned := body.Attr(spansDown); !spanned {
		body.Remove(row)
		return
	}

	columns := columnsOf(grid)
	unalign(columns, body.Children())
	body.Remove(row)
	align(columns, body.Children())
}

// columnsOf are the titles of grid's columns.
func columnsOf(grid *ui.Node) []*ui.Node {
	return partOf(grid, titlesName).Children()[0].Children()
}

// partOf is the part of grid of this name, its titles or its rows,
// wherever its caption puts it.
func partOf(grid *ui.Node, name string) *ui.Node {
	for _, c := range grid.Children() {
		if c.TagName() == name {
			return c
		}
	}
	return nil
}

// SortedBy sorts table by column, descending or not, as a press on its
// title does but without an event, and shows that title's arrow, the
// others none: a table's first order, or the one a game keeps.
func SortedBy(d *ui.Document, table *ui.Node, column int, descending bool) {
	d.Sort(TableGrid(table), column, descending)
}
