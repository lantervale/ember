# Elements

A screen is a tree of HTML elements built from Go. Each element has a constructor named after its tag (`html.Div`, `html.H1`, `html.Textarea`, `html.Canvas`) that takes `ui.Arg`s: attributes, classes, styles, callbacks, and children, since a `*ui.Node` is an `Arg` too. Every element has a page here with its default look, its attributes and how automation records it.

![The settings panel: a section, a heading, a form and a row of buttons](../settings.png "ember · settings")

```go
html.Section(ui.Class("kit-panel"),
	html.H2(ui.Text("Settings")),
	html.Label(ui.For("name"), ui.Text("Name")),
	html.Input(ui.ID("name"), ui.Type("text"), ui.Value("Ayla")),
)
```

## Every element

| Elements | Kind |
|---|---|
| [`div`](01-div.md), [`section`](02-section.md), [`header`](03-header.md), [`footer`](04-footer.md), [`nav`](05-nav.md), [`main`](06-main.md), [`aside`](07-aside.md), [`article`](08-article.md), [`blockquote`](52-blockquote.md), [`figure`](53-figure.md), [`figcaption`](54-figcaption.md), [`form`](55-form.md), [`address`](56-address.md), [`hgroup`](57-hgroup.md), [`search`](58-search.md), [`center`](59-center.md), [`fieldset`](60-fieldset.md), [`legend`](61-legend.md) | blocks |
| [`p`](09-p.md), [`h1`](10-h1.md), [`h2`](11-h2.md), [`h3`](12-h3.md), [`h4`](13-h4.md), [`span`](14-span.md), [`strong`](15-strong.md), [`em`](16-em.md), [`code`](17-code.md), [`label`](18-label.md), [`kbd`](38-kbd.md), [`samp`](39-samp.md), [`pre`](40-pre.md), [`h5`](50-h5.md), [`h6`](51-h6.md), [`a`](62-a.md), [`b`](63-b.md), [`i`](64-i.md), [`u`](65-u.md), [`s`](66-s.md), [`small`](67-small.md), [`big`](68-big.md), [`sub`](69-sub.md), [`sup`](70-sup.md), [`abbr`](71-abbr.md), [`cite`](72-cite.md), [`q`](73-q.md), [`mark`](74-mark.md), [`time`](75-time.md), [`var`](76-var.md), [`del`](77-del.md), [`ins`](78-ins.md), [`dfn`](79-dfn.md), [`bdi`](80-bdi.md), [`bdo`](81-bdo.md), [`data`](82-data.md), [`font`](83-font.md), [`br`](84-br.md) | text |
| [`ul`](43-ul.md), [`ol`](44-ol.md), [`li`](45-li.md), [`menu`](46-menu.md), [`dl`](47-dl.md), [`dt`](48-dt.md), [`dd`](49-dd.md) | lists |
| [`button`](19-button.md), [`input`](20-input.md), [`select`](21-select.md), [`option`](22-option.md), [`optgroup`](88-optgroup.md), [`textarea`](23-textarea.md), [`progress`](24-progress.md), [`meter`](25-meter.md) | controls |
| [`details`](26-details.md), [`summary`](27-summary.md), [`dialog`](28-dialog.md), [`table`](29-table.md), [`thead`](30-thead.md), [`tbody`](31-tbody.md), [`tr`](32-tr.md), [`th`](33-th.md), [`td`](34-td.md), [`caption`](41-caption.md), [`tfoot`](42-tfoot.md) | folding, dialogs and tables |
| [`img`](35-img.md), [`picture`](87-picture.md), [`source`](87-picture.md), [`hr`](36-hr.md), [`canvas`](37-canvas.md), [`svg`](85-svg.md) | pictures |
| [`iframe`](86-iframe.md) | a Document in another |

## Building one

| Arg | Gives |
|---|---|
| `ID(id)`, `Class(names…)`, `Style(css)`, `Attr(name, value)` | identity and look |
| `Text(s)` | its text |
| `Type(t)`, `Value(v)`, `Placeholder(s)`, `Checked(on)`, `Selected()`, `Disabled()`, `Open()`, `For(id)`, `TabIndex(i)` | controls |
| `Press()`, `Check()`, `Range()`, `Labels()`, `EditLine()`, `EditText()`, `Modal()`, `Choose()`, `Option()`, `Disclose()`, `Discloser()`, `ShowProgress()`, `ShowPicture()` | what a button, a checkbox, a slider, a label, a text input, a textarea, a dialog, a select, an option, a details, its summary, a progress or an img does, on any element ([behaviours](../12-behaviours.md)) |

## Changing it

A node changed by these calls is restyled at the next frame, and only what changed.

| Call | Changes |
|---|---|
| `n.Append(children…)`, `n.InsertBefore(node, before)`, `n.Remove()` | the tree |
| `n.SetText(s)`, `n.SetAttr(name, v)`, `n.RemoveAttr(name)`, `n.AddClass(c)`, `n.RemoveClass(c)`, `css.SetStyle(n, text)`, `ui.SetStyled(n, style.Width(style.Px(120)))` | a node |
| `doc.SetValue(n, v)`, `doc.Value(n)`, `doc.SetChecked(n, on)`, `doc.Checked(n)`, `doc.SetSelected(n, i)`, `doc.Selected(n)` | a control's value, without events |
| `doc.Show(n)`, `doc.ShowModal(n)`, `doc.Close(n, value)` | a dialog |
| `doc.SetOpen(n, on)` | a details, without events |
| `doc.Open(n)` | a dialog or details open |
| `doc.Focus(n)`, `doc.Focused(n)` | the focus |
| `ui.Follow(entity, offset)`, `ui.SetFollow(n, entity, offset)` | keeps an element over a 2D entity ([below](#an-element-over-a-2d-entity)) |

### An element over a 2D entity

`ui.Follow(entity, offset)` keeps an element over a 2D entity, such as a name tag over a hero:

- its box's bottom centre stands on the entity's screen point plus `offset` (CSS px);
- it is hidden while the point is off screen;
- it is in place from its second frame;
- `ui.SetFollow(n, entity, offset)` on an element already shown follows from the next frame, and a nil entity stops it where it is.

```
go run ./examples/92-ui-kit -element settings
```

## Try it

Each element alone, in its default look: `-element` takes its tag.

[main.go](../../../examples/93-html-elements/main.go)

[elements.go](../../../examples/93-html-elements/elements.go)

[look.go](../../../examples/93-html-elements/look.go)

[blocks.go](../../../examples/93-html-elements/blocks.go)

[text.go](../../../examples/93-html-elements/text.go)

[lists.go](../../../examples/93-html-elements/lists.go)

[controls.go](../../../examples/93-html-elements/controls.go)

[structure.go](../../../examples/93-html-elements/structure.go)

[93-html-elements](../../../examples/93-html-elements)
