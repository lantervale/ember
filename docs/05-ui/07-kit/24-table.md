# Table

![A table of files sorted by name, walls.tsj selected and a folder dimmed, and a smaller one sorted by size, descending](table.png "ember · table")

<!-- chrome -->
Matches Chrome within 0.40% of its pixels (threshold 0.52%).
<!-- /chrome -->

```go
files := kit.Table([]*ui.Node{
	kit.TableColumn("Name", kit.Sortable()),
	kit.TableColumn("Size", kit.ColumnWidth(70), kit.ColumnAlign("right"), kit.Sortable()),
	kit.TableColumn("Kind", kit.ColumnWidth(90)),
}, rows)
row := kit.TableRow("walls.tsj", "24 KB", "Tileset")
```

| Option | Default | |
|---|---|---|
| `kit.Sortable()` | not sortable | a press on the title sorts by its column, then reversed, with an arrow |
| `kit.ColumnWidth(70)` | an equal share | the column at least 70 points |
| `kit.ColumnAlign("right")` | left | the title and its cells aligned: `"right"` or `"center"` |
| `kit.NoHeader()` on the table | titles shown | no titles |

```go
d.Selected(files)                       // the selected row, -1 for none
d.SetSelected(files, 3)                 // no event
kit.SortedBy(d, files, 1, true)         // by Size, descending, no event
kit.SortValue(row, 1, "24")             // sorts by 24, not "24 KB"
kit.SetDimmed(row, true)                // greyed, never selected
kit.CellOf(row, 0)
kit.TableRows(files)                    // in the order they show
```

A table changes while it shows:

```go
kit.AddRow(files, kit.TableRow("doors.tsj", "3 KB", "Tileset"))
kit.RemoveRow(files, row)
```

`AddRow` puts its rows at the end and aligns their cells as the columns. A sorted table is not sorted again: call `kit.SortedBy` after. The selection stays on its row; removing that row leaves none selected.

| Event | When |
|---|---|
| `ui.Changed{Node}` | a row selected by a click or a key, `Node` the `TableGrid` |
| `ui.Submitted{Node}` | the selected row activated: Enter, Space, the pad's South, a double click |
| `ui.Clicked{Node}` | a `Sortable` title pressed, `Node` the title |

A table is one Tab stop. With the keyboard or a pad:

| Key | |
|---|---|
| Up, Down, Home, End | select a row |
| Page Up, Page Down | select the row a page away: as many rows as show |
| letters | select the next row whose first cell starts with them; those typed within a second spell one name, spaces included |
| Up from the first row | goes to the title the rows are sorted by, else the first `Sortable` one; without one, it stays |
| Left, Right, Home, End on a title | move along the `Sortable` titles that show, Left and Right as they stand in a table from right to left |
| Enter, Space, the pad's South on a title | sort by it, then the other way |
| Down on a title | goes back to the rows, the selection as it was |
| Tab, Shift-Tab on a title | leave for what follows the table, or go back to its rows |

Where a `ui.OnKey` listens on the table or on what holds it, the letters are the program's, and select nothing. A program that reads the keyboard itself (`win.Input()`) still gets every letter, and the list moves too while it has the focus.

### Scrolled

![A 60-row table scrolled part way, its titles stuck above row 25, selected](table-scrolled.png "ember · table-scrolled")

<!-- chrome 24b-table-scrolled -->
Matches Chrome within 0.57% of its pixels (threshold 0.75%).
<!-- /chrome -->

### Spans, caption and footer

![A table of tilesets under its caption, Tileset over two columns, walls.tsj spanning two rows, and a Total footer](table-spans.png "ember · table spans")

<!-- chrome 24c-table-spans -->
<!-- /chrome -->

```go
t := kit.Table([]*ui.Node{kit.TableColumn("Tileset", ui.Attr("colspan", "2")), kit.TableColumn("Size")}, []*ui.Node{
	html.Tr(html.Td(ui.Text("walls.tsj"), ui.Attr("rowspan", "2")), html.Td(ui.Text("collision")), html.Td(ui.Text("24 KB"))),
	html.Tr(html.Td(ui.Text("light")), html.Td(ui.Text("6 KB"))),
},
	html.Caption(ui.Text("Tilesets")),
	html.Tfoot(html.Tr(html.Td(ui.Text("Total"), ui.Attr("colspan", "2")), html.Td(ui.Text("30 KB")))),
)
kit.CellOf(row, 2) // the cell in column 2, or the one spanning it
```

A title or a cell spans with `colspan` and `rowspan`; a sort title past a spanning one sorts its own column, and a column's alignment follows them. A `html.Caption` or `html.Tfoot` among `kit.Table`'s arguments goes into the table: the caption over it, `kit.Below()` on the caption for under it, the footer under the rows, its cells aligned as their columns, spans included, and never selectable.

## Its look

What a program writes wins over the look of a row and of its cells: any rule of its sheets, any class, or `ui.Styled` on the row or the cell.

To change the rows of a page or of a table, set the variables they are drawn from, there or on anything above:

| Go | In a sheet | What it draws |
|---|---|---|
| `kit.RowStripeColor` | `--row-stripe-color` | every second row |
| `kit.RowHoverColor` | `--row-hover-color` | the row under the pointer |
| `kit.RowSelectedColor` | `--row-selected-color` | the selected row |
| `kit.RowSelectedTextColor` | `--row-selected-text-color` | its text |
| `kit.RowDimmedTextColor` | `--row-dimmed-text-color` | the text of a row `kit.SetDimmed` greys out |

```go
blue := style.Set(kit.RowSelectedColor, style.Hex("#2a4a7a"))
files := kit.Table(columns, rows, ui.Styled(blue))
```

What a program writes wins over its look: any rule of its sheets, any class, or `ui.Styled`. That holds for its rows, its cells and its titles too. It is drawn from `kit.WellColor`, its rows from `kit.RowStripeColor`, `kit.RowHoverColor` and `kit.RowSelectedColor`.

| CSS | |
|---|---|
| `.kit-table` | the scrolling box, `:focus-visible` on its `kit-table-grid` |
| `.kit-table kit-table-title`, `.kit-table kit-table-cell` | titles and cells; the titles stick to the top while scrolling |
| `.kit-right`, `.kit-center` | a column's alignment, on its title and cells |
| `.kit-table kit-table-rows > kit-table-row` | rows: striped, `:hover`, `[aria-selected="true"]`, `[aria-disabled="true"]` |
| `.kit-table [aria-sort]` | a sortable title, its arrow on `ascending` and `descending`, `:focus-visible` when the arrows reach it |
| `.kit-table.kit-no-header` | titles hidden |
| `.kit-table caption`, `.kit-table caption.kit-below` | the caption, 12 points, ruled off from the titles, or from the rows under them |
| `.kit-table tfoot td` | footer cells, ruled off and muted |

Automation: titles by their `id`, else their slug (`size`), `press`; rows by their `id`, else the slug of their first cell (`walls-tsj`), value whether selected; `press` selects and activates, `select` only selects.

```
go run ./examples/92-ui-kit -element table
```
