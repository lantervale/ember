# thead

![A score table: the header row Player, Score and Time in bold](table.png "ember · table")

```go
html.Table(
	html.Thead(html.Tr(html.Th(ui.Text("Player")), html.Th(ui.Text("Score")))),
	html.Tbody(…),
)
```

Its rows are the table's head: in a grid, never selected or sorted.

| Default CSS | |
|---|---|
| `thead` | none |

```
go run ./examples/93-html-elements -element thead
```
