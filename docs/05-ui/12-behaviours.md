# Behaviours

What a control does can be given to any element. An element of a name of your own, with no look, presses as a `button` does once it is given `ui.Press()`; how it looks is your sheet's ([decision 0300](../99-decisions/0300-an-element-is-given-its-behaviour-a-tag-only-asks-for-one.md)).

![A card with a lantern's name, its price and how many are owned](press.png "ember · press")

```go
ui.Element("shop-card", ui.Press(), ui.OnClick(buy),
	ui.Span(ui.Text("Lantern")),
	ui.Span(ui.Text("12 embers")),
)
```

- An element has one behaviour at most. The last one given holds, over its tag's own.
- A tag asks for its behaviour the same way: `ui.Button` is an element that presses, with the look of a button.
- A behaviour gives no look. The element stays inline, as any element ui has no tag for, until its style says otherwise.
- `n.Behaviour()` reads it back; its `String()` is its name, `"press"`.

| Behaviour | Argument | Tags that have it |
|---|---|---|
| [press](#press) | `ui.Press()` | `button`; `input` of type `button`, `submit` or `reset` |
| [check](#check) | `ui.Check()` | `input` of type `checkbox`, with `switch` or without |

The other controls (text fields, selects, dialogs, sliders…) still belong to their tags. They become behaviours one by one ([ember#871](https://github.com/lantervale/ember/issues/871)).

## Press

A click, Enter or Space while it has the focus, the pad's South and automation's `press` each send `ui.Clicked`. It takes its place in the Tab order, and a `label` round it, or one whose `for` names it, presses it.

| Attribute | |
|---|---|
| `ui.Disabled()` | takes no press and no focus, as in a disabled `fieldset`; `:disabled` |
| `ui.Type("submit")` | submits its form, and Enter in a field of the form presses it |
| `ui.Type("reset")` | empties the text field its `aria-controls` names, or the one beside it |
| `ui.Attr("popovertarget", id)` | shows or hides that popover |
| `ui.Attr("formmethod", "dialog")` | closes the dialog it is in, with its `ui.Value(v)` |

Two things are a `button`'s alone:

- With no type, a `button` in a form submits it. An element given `ui.Press()` does so only with `ui.Type("submit")`.
- A `button`'s label stands in the middle of its height. Another element says so with `align-content: center`, or lays its parts out as it likes.

`:enabled` and `:optional` still match by tag, so they leave out an element given `ui.Press()`. Write `:not(:disabled)`.

`ui.TabIndex(0)` also has any element take the focus and a click. It has none of the rest: no `disabled`, no form, dialog or popover, and no label.

## Check

![A torch toggle, lit: its flame and its border are orange](check.png "ember · check")

```go
torch := ui.Element("torch-toggle", ui.Check(), ui.Checked(true), ui.OnChange(say),
	ui.Span(ui.Class("flame")),
	ui.Span(ui.Text("Torch")),
)
```

A click, Space while it has the focus, the pad's South and automation's `press` each check or uncheck it, and send `ui.Edited` then `ui.Changed`. Automation's `set` takes true or false. It takes its place in the Tab order, and a `label` round it, or one whose `for` names it, checks it.

| Attribute | |
|---|---|
| `ui.Checked(on)` | starts checked |
| `ui.Disabled()` | keeps its state and takes no focus, as in a disabled `fieldset`; `:disabled` |
| `required` | holds its form's submission until it is checked; `:valid`, `:invalid` |

`doc.Checked(n)` reads it and `doc.SetChecked(n, on)` sets it, without events. `doc.SetIndeterminate(n, true)` shows it as neither until its next click. Style it by `:checked` and `:indeterminate`:

```css
.torch:checked .flame {
	background-color: #f0a04b;
}
```

- A switch is a check that looks like one. The tick and the thumb are the `input`'s own look: another element draws its own.
- Automation names it by its label, as a checkbox, else by its own text.
- A `button` given `ui.Check()` submits no form.
- `:required` still matches by tag, so it leaves out an element given `ui.Check()`. Write `[required]`.

## Try it

[main.go](../../examples/94-behaviours/main.go)

[press.go](../../examples/94-behaviours/press.go)

[check.go](../../examples/94-behaviours/check.go)

[behaviours.css](../../examples/94-behaviours/behaviours.css)

[94-behaviours](../../examples/94-behaviours)
