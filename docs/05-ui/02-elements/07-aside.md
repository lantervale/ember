# aside

![A shop's goods, a tip in a grey dashed box beside them](aside.png "ember · aside")

```go
html.Div(
	ui.Styled(style.Display(style.DisplayFlex), style.Gap(style.Px(12))),
	html.Div(html.H3(ui.Text("Shop")), html.P(ui.Text("Potion, 10 gold"))),
	html.Aside(
		ui.Styled(style.Width(style.Px(160))),
		html.P(ui.Text("Tip: lanterns light the crypt for ten minutes.")),
	),
)
```

| Default CSS | |
|---|---|
| `aside` | `display: block` |

Laid out as a div, not floated or beside anything: it says the content is apart from what is round it (a tip, a note). The flex row puts it to the side.

Automation: not recorded, unless it has an `id` (then a label of its text), as every block; no landmark role yet; its `id` or `data-name` prefixes its descendants' IDs.

```
go run ./examples/93-html-elements -element aside
```
