# dialog

![A quit dialog: Quit to the title screen? over Stay and Quit buttons, in a black frame](dialog.png "ember · dialog")

```go
quit := html.Dialog(ui.ID("quit"),
	html.P(ui.Text("Quit to the title screen?")),
	html.Button(ui.Text("Stay"), ui.Attr("formmethod", "dialog"), ui.Value("stay")),
	html.Button(ui.Text("Quit"), ui.Attr("formmethod", "dialog"), ui.Value("quit")),
)
doc.Show(quit)      // the page stays live round it
doc.ShowModal(quit) // above a backdrop; the page takes neither pointer nor focus
doc.ShowModal(quit, ui.CallerCloses()) // modal, but only its caller closes it
doc.Close(quit, "stay")
doc.Open(quit)
```

| Attribute | |
|---|---|
| `open` | set while it shows, by `Show` and `ShowModal`, removed by `Close`; set by the program, it opens the dialog, not modal, and removed, closes it without `Closed` |
| a button's `formmethod="dialog"` and `value` | the button closes it, its value the return value |
| `autofocus` on a child | where the focus goes when it opens; a modal's first control otherwise |

| Default CSS | |
|---|---|
| `dialog` | `display: block; position: absolute; left: 0; right: 0; margin: auto; width: fit-content; height: fit-content; padding: 1em; border: solid; background-color: #fff; color: #000`: in the flow where it stands, centred across |
| `dialog:modal` | `position: fixed; overflow: auto; top: 0; bottom: 0`, at most the window less `6px + 2em`: centred in the window |
| `dialog::backdrop` | `background-color: rgba(0, 0, 0, 0.1)`; set it to recolour or drop the dimming |
| `dialog:not([open])` | `display: none` |

| Event | When |
|---|---|
| `ui.Closed{Node, Value}` | closed by `Close` or a `formmethod="dialog"` button, or by Escape or the pad's East while modal (`Value` empty) |

With `ui.CallerCloses()`, as a page's script holds its dialog, Escape and the pad's East close nothing: they reach the page as with no dialog open, `ui.BackPressed` on the focused element or the key to a focused field's `OnKey`. The dialog stays modal until `Close` or its `open` removed. Its Document owns the window's pointer and focus but leaves the keyboard uncaptured, so the program still reads the window's keys (`Input().Pressed`, `Text`) to hand them to the page's scripts.

A modal ignores keys and pad buttons still held from before it opened, until they're released: the Enter that opened it doesn't press its first button.

While it is open, a focused element of another Document in the window keeps its focus but matches neither `:focus` nor `:focus-visible`, until the dialog closes or the dialog's Document is hidden ([Focus and keys](../05-focus-and-keys.md)).

Automation: while open, its `id` (`quit`), else `data-name`, `aria-label`, then the slug of its text; labelled by its `aria-label` or first heading, its value whether it is modal.

```
go run ./examples/93-html-elements -element dialog
```
