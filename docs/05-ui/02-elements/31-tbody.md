# tbody

![A score table: the body rows Ayla, Bram and Corin under the header](table.png "ember · table")

```go
html.Table(
	html.Thead(…),
	html.Tbody(
		html.Tr(html.Td(ui.Text("Ayla")), html.Td(ui.Text("4210"))),
		html.Tr(html.Td(ui.Text("Bram")), html.Td(ui.Text("3875"))),
	),
)
```

Its rows are the table's body: in a grid, the rows a player selects and a header sorts.

| Default CSS | |
|---|---|
| `tbody` | none |

```
go run ./examples/93-html-elements -element tbody
```
