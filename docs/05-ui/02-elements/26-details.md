# details

![A quest log: The old well open, its text below, and Lost keys closed](details.png "ember · details")

```go
well := html.Details(ui.Open(),
	html.Summary(ui.Text("The old well")),
	html.P(ui.Text("Bring three buckets of water to the mill.")),
)
doc.SetOpen(well, false) // without events
doc.Open(well)           // false
```

| Attribute | |
|---|---|
| `ui.Open()` | starts it open; `open` follows its state, so `details[open]` and `details:open` match; set or removed by the program, it opens or closes it and sends `ui.Toggled` |
| `ui.Attr("name", "quests")` | of the `details` of one name one at most is open: the one that opens closes the other. One that starts open, comes into the page open or takes the name while another is open closes itself |

| Default CSS | |
|---|---|
| `details` | `display: block` |
| `details:not([open]) > :not(summary)` | `display: none`: closed, only its summary shows |

| Event | When |
|---|---|
| `ui.Toggled{Node}` | opened or closed by a press on its first summary, or closed by another of its `name` that opens; another one only clicks |

Automation: not recorded itself; its summary is.

```
go run ./examples/93-html-elements -element details
```
