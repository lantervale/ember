# Behaviours

What a control does can be given to any element. An element of a name of your own, with no look, presses as a `button` does once it is given `ui.Press()`; how it looks is your sheet's ([decision 0300](../99-decisions/0300-an-element-is-given-its-behaviour-a-tag-only-asks-for-one.md)).

![A card with a lantern's name, its price and how many are owned](press.png "ember · press")

```go
ui.Element("shop-card", ui.Press(), ui.OnClick(buy),
	html.Span(ui.Text("Lantern")),
	html.Span(ui.Text("12 embers")),
)
```

- An element has one behaviour at most. The last one given holds, over its tag's own.
- A tag asks for its behaviour the same way: `html.Button` is an element that presses, with the look of a button.
- A behaviour gives no look. The element stays inline, as any element ui has no tag for, until its style says otherwise.
- `ui.BehaviourOf(n)` reads it back; its `String()` is its name, `"press"`.

| Behaviour | Argument | Tags that have it |
|---|---|---|
| [press](#press) | `ui.Press()` | `button`; `input` of type `button`, `submit` or `reset` |
| [check](#check) | `ui.Check()` | `input` of type `checkbox`, with `switch` or without |
| [range](#range) | `ui.Range()` | `input` of type `range` |
| [label](#label) | `ui.Labels()` | `label` |
| [edit line](#edit-line) | `ui.EditLine()` | `input` of type `text`, `search`, `password`, `email`, `url`, `tel` or `number`, or of a type HTML does not know |
| [edit text](#edit-text) | `ui.EditText()` | `textarea` |
| [modal](#modal) | `ui.Modal()` | `dialog` |
| [choice](#choice) | `ui.Choose()`, and `ui.Option()` on each thing it offers | `select`, `option` |
| [disclosure](#disclosure) | `ui.Disclose()`, and `ui.Discloser()` on the part that opens it | `details`, `summary` |
| [progress](#progress) | `ui.ShowProgress()` | `progress` |
| [picture](#picture) | `ui.ShowPicture()` | `img` |

The other types of `input` (`radio`, `file`, `color`…) keep their controls to themselves: only the tag has them.

## Press

A click, Enter or Space while it has the focus, the pad's South and automation's `press` each send `ui.Clicked`. It takes its place in the Tab order, and a `label` round it, or one whose `for` names it, presses it.

| Attribute | |
|---|---|
| `ui.Disabled()` | takes no press and no focus, as in a disabled `fieldset`; `:disabled` |
| `ui.Type("submit")` | submits its form, and Enter in a field of the form presses it |
| `ui.Type("reset")` | empties the text field its `aria-controls` names, or the one beside it. An `input` of type `reset` presses and empties nothing |
| `ui.Attr("popovertarget", id)` | shows or hides that popover, unless it submits its form |
| `ui.Attr("formmethod", "dialog")` | closes the dialog it is in, with its `ui.Value(v)` |

Two things are a `button`'s alone:

- With no type, a `button` in a form submits it. One with a `command` or a `commandfor` does not: ui leaves both to the program. An element given `ui.Press()` does so only with `ui.Type("submit")`.
- A `button`'s label stands in the middle of its height. Another element says so with `align-content: center`, or lays its parts out as it likes.

`:enabled` and `:optional` match it, as they do a `button`; `:required` never does.

`ui.TabIndex(0)` has any element take the focus, and nothing else, as in a browser: its text is selected and a link round it is followed. With an `OnClick` of its own too, it presses: a click, Enter, Space, the pad's South or automation's press is a `Clicked`. It has none of the rest: no form, dialog or popover, no label, and no `disabled`: with that attribute it loses the focus and keeps the click ([a gap](10-missing.md#forms)).

## Check

![A torch toggle, lit: its flame and its border are orange](check.png "ember · check")

```go
torch := ui.Element("torch-toggle", ui.Check(), ui.Checked(true), ui.OnChange(say),
	html.Span(ui.Class("flame")),
	html.Span(ui.Text("Torch")),
)
```

A click, Space while it has the focus, the pad's South and automation's `press` each check or uncheck it, and send `ui.Edited` then `ui.Changed`. Automation's `set` takes true or false. It takes its place in the Tab order, and a `label` round it, or one whose `for` names it, checks it. Enter submits the form it is in, as in a text field.

| Attribute | |
|---|---|
| `ui.Checked(on)` | starts checked |
| `ui.Disabled()` | keeps its state and takes no focus, as in a disabled `fieldset`; `:disabled` |
| `required` | holds its form's submission until it is checked; `:valid`, `:invalid` |

`doc.Checked(n)` reads it and `doc.SetChecked(n, on)` sets it, without events. `doc.SetIndeterminate(n, true)` shows it as neither until its next click: `:checked` leaves it out then, and `doc.Checked(n)` still says whether it is ticked. Style it by `:checked` and `:indeterminate`:

```css
.torch:checked .flame {
	background-color: #f0a04b;
}
```

- A switch is a check that looks like one. The tick and the thumb are the `input`'s own look. Another element draws its own, or asks for ui's with `appearance: auto` (`style.Appearance(style.AppearanceAuto)`): the tick, or the thumb with the `switch` attribute, over the background you give it.
- Automation names it by its label, as a checkbox, else by its own text.
- A `button` given `ui.Check()` submits no form.
- `:required` matches it with the `required` attribute, `:optional` without, and `:enabled` until it is disabled.

## Range

![A volume bar filled in orange to seven tenths](range.png "ember · range")

```go
fill := html.Span(ui.Class("fill"), css.Style("width: 70%"))
bar := ui.Element("volume-bar", ui.Range(), ui.Value("70"), fill)

show := func() { css.SetStyle(fill, fmt.Sprintf("width: %s%%", doc.Value(bar))) }
ui.OnInput(show).Apply(bar)
```

It holds a number. A press or a drag puts the number where the pointer is along the element's content box, whatever it holds; Left and Right step it, Home and End go to its ends, Page Up and Page Down go by a tenth; automation's `set` takes a number. Each step sends `ui.Edited`; letting go, or a key, sends `ui.Changed`. It takes its place in the Tab order, and its `label` gives it the focus.

| Attribute | |
|---|---|
| `ui.Value(v)` | its starting number, its middle without one |
| `min`, `max`, `step` | its bounds and its step: 0, 100 and 1. `kit.Range(lo, hi)` and `kit.Step(s)` write them |
| `ui.Disabled()` | keeps its number and takes no focus, as in a disabled `fieldset`; `:disabled` |

`doc.Value(n)` reads the number and `doc.SetValue(n, v)` sets it, without events.

- What shows the number is yours, unless you ask for ui's own slider with `appearance: auto` (`style.Appearance(style.AppearanceAuto)`): it draws the track in `background-color`, the fill and the thumb in `accent-color`, and the element takes a slider's size, 129 by 16 points, where your sheet gives none.
- Without it, set your own fill in `OnInput`, and after a `SetValue`. The parts (`::-webkit-slider-thumb`…) are the `input`'s.
- It runs as its text does: from the right in a `direction: rtl` element, down one whose `writing-mode` is vertical.
- Automation names it by its label or its `aria-label`, not by the text in it.

## Label

![A settings line: Fullscreen, and an empty box at its end](labels.png "ember · label")

```go
ui.Element("setting-row", ui.Labels(),
	html.Span(ui.Text("Fullscreen")),
	ui.Element("check-box", ui.Check()),
)
```

A click anywhere on it gives the focus to the control it labels and clicks it. That control is the one `ui.For(id)` names, else the first inside it, whatever its tag: a control of HTML, or an element given press, check, range or text to edit. The label's own text names the control to automation.

- It takes no focus itself, and sends no `ui.Clicked` of its own.
- A click on the control inside works it once.
- A label cannot name another label: such a `for` names nothing, as in HTML.
- The argument is `ui.Labels()`, for what the element does. `html.Label(args…)` builds HTML's `label`.

## Edit line

![A name tag with an orange edge: Ember of dawn, and the caret after it](edit-line.png "ember · edit-line")

```go
tag := ui.Element("name-tag", ui.EditLine(),
	ui.Value("Ember of dawn"),
	ui.Placeholder("Name your lantern"),
	ui.OnChange(rename),
)
```

It holds one line of text the user edits, with a text `input`'s caret, selection, clipboard, undo and keys. Each edit sends `ui.Edited`; leaving it after one sends `ui.Changed`; Enter sends `ui.Submitted` and submits its form. Automation's `type`, `set` and `submit` work on it. It takes its place in the Tab order, and its `label` gives it the focus.

| Attribute | |
|---|---|
| `ui.Value(v)` | its starting text |
| `ui.Placeholder(s)` | what it shows while empty, styled by `::placeholder`; `:placeholder-shown` |
| `ui.Type("password")` | shows dots. `"search"` has Escape empty it; `"email"` and `"url"` check their form |
| `readonly`, `maxlength` | kept as it is, or held to that many characters |
| `required`, `pattern`, `minlength` | hold its form's submission; `:valid`, `:invalid` |
| `ui.Disabled()` | takes no edit and no focus, as in a disabled `fieldset`; `:disabled` |

`doc.Value(n)` reads the text and `doc.SetValue(n, v)` sets it, without events.

```css
.tag {
	display: block;
	width: 200px;
	overflow: hidden;
	cursor: text;
}
```

- `overflow: hidden` cuts a line longer than its box and has it follow the caret. `cursor: text` shows the text pointer. Both are an `input`'s own look, so your sheet says them.
- It shows its value, never its children: an icon or a clear button goes beside it.
- Left inline, or as wide as its content, it is 20 characters wide, or its `size`, as an `input`. `display: block` fills its container, where an `input` stays as wide as it is inline.
- `:required`, `:optional`, `:enabled`, `:read-only`, `:read-write` and `:dir()` match it as they match an `input`.

### A number

```go
ui.Element("price-tag", ui.EditLine(), ui.Type("number"),
	kit.Range(0, 100), kit.Step(5), ui.Value("15"),
)
```

`ui.Type("number")` holds a number, as an `input` of that type. Typing takes the characters of a number only. While it has the focus, Up, Down and the wheel step it, ten steps at once with Shift. Enter, or leaving it, keeps it within its bounds and on its step; text that is no number gives the last one back.

| Attribute | |
|---|---|
| `min`, `max` | its bounds, none without them; `:in-range`, `:out-of-range` |
| `step` | its step (1); `"any"` leaves it free |

In a page for browsers (`ui.BrowserSheets()` with `ui.ScrollingViewport()`) an `input` that asks for a number, a date, a month, a week or a time is empty where the page gives it a value that writes none, as in Chrome. A game's holds what it is given.

It has no arrows to click. Give them to two elements beside it, with `ui.Press()`, and set the number with `doc.SetValue`.

## Edit text

![A page of a quest log with an orange edge, two lines on it and the caret](edit-text.png "ember · edit-text")

```go
page := ui.Element("log-page", ui.EditText(),
	ui.Value("Find the old well.\nBring a rope."),
	ui.Placeholder("Write a note"),
	ui.OnChange(save),
)
```

It is [edit line](#edit-line) on several lines, wrapped in its width, as a `textarea`. Enter breaks the line; Up and Down move between lines, and Page Up and Page Down by a page, but on macOS, where [they scroll](05-focus-and-keys.md). The submit shortcut, Command+Enter on macOS and Control+Enter elsewhere, sends `ui.Submitted`, and submits no form.

| Attribute | |
|---|---|
| `ui.Value(v)` | its starting text; without it, the text inside the element |
| `rows`, `cols` | its size in lines (2) and average characters (20), where its style gives none |
| `ui.Placeholder(s)`, `readonly`, `minlength`, `maxlength`, `required`, `ui.Disabled()` | as an edit line's |

```css
.page {
	display: block;
	height: 90px;
	overflow: auto;
	overflow-wrap: break-word;
	cursor: text;
}
```

- `overflow: auto` scrolls text taller than its box, to follow the caret. `overflow-wrap: break-word` cuts a word longer than the line. Both are a `textarea`'s own look, so your sheet says them.
- Its text never makes it taller.
- Its spaces and its line breaks show whatever its `white-space`. `white-space: nowrap` only stops it wrapping.

## Modal

![A question over a dimmed page: Put the lantern out? with Stay and Quit under it](modal.png "ember · modal")

```go
question := ui.Element("quit-panel", ui.Modal(),
	html.Span(ui.Text("Put the lantern out?")),
	ui.Element("quit-answer", ui.Press(),
		ui.Attr("formmethod", "dialog"), ui.Value("quit"), ui.Text("Quit")),
)
doc.ShowModal(question)
```

It is closed until the program opens it, as a `dialog`. `doc.ShowModal(n)` opens it above everything else: the page under it takes neither the pointer nor the focus, which goes to its `autofocus` or its first control. `doc.Show(n)` opens it with the page live round it.

Escape or the pad's East while it is modal, `doc.Close(n, value)`, or a button in it with `formmethod="dialog"` closes it, and sends `ui.Closed` with its value. The focus goes back where it was. `doc.Open(n)` reads it, and its `open` attribute is set while it is open.

```css
.panel {
	position: fixed;
	inset: 0;
	width: 200px;
	height: fit-content;
	margin: auto;
}

.panel::backdrop {
	background-color: rgba(0, 0, 0, 0.5);
}
```

- **A closed one is hidden**, whatever its style says, so a style that lays it out needs nothing more. A `dialog` of HTML is hidden by its own look, which a sheet can go over, as on a page.
- Its place is yours too. `:modal` matches it while it is modal, and `::backdrop` dims the page: clear until your sheet gives it a colour.
- Automation names it by its `aria-label` or its first heading.

## Choice

![Pick a class over an open list of Warrior, Mage and Thief, Warrior highlighted](choose.png "ember · choose")

```go
class := ui.Element("class-pick", ui.Choose(), ui.Placeholder("Pick a class"),
	ui.Element("class-name", ui.Option(), ui.Value("warrior"), ui.Text("Warrior")),
	ui.Element("class-name", ui.Option(), ui.Value("mage"), ui.Text("Mage")),
	ui.OnChange(changed),
)
doc.Value(class)
```

It offers the elements inside it given `ui.Option()`, and the [`option`](02-elements/22-option.md) elements, in an [`optgroup`](02-elements/88-optgroup.md) or not, and shows the text of the one chosen. A click, Enter, Space or the pad's South opens their list. There a click, or the arrows then Enter, chooses; Escape leaves the choice as it was. Typing finds an option by its first letters. Another option chosen sends `ui.Edited` then `ui.Changed`. A `label` gives it the focus and names it.

| Attribute | |
|---|---|
| `ui.Placeholder(s)` | starts with nothing chosen and shows `s` |
| `multiple`, or a `size` above 1 | a listbox: its options are rows of the page, chosen there as in [a select's](02-elements/21-select.md) |
| `required` | `:invalid` until an option is chosen |
| `ui.Disabled()` | takes no press and no focus, as in a disabled `fieldset` |

`doc.Selected(n)` and `doc.SetSelected(n, i)` read and set it by place, `doc.SelectedOptions(n)` and `doc.SetSelectedOptions(n, is...)` in a listbox. Automation's `select` chooses by place, value or text.

- It is as wide as its widest option until your style gives it a width.
- It has no arrow. Draw one with a `background-image`, and keep its room with `padding-right`.
- The list that opens wears the element's font, colours, background and border. `accent-color` is the highlighted option's.
- A listbox scrolls only where its style says `overflow: auto`, and `:checked` on an option shows what is selected: it has no colour of its own.

## Disclosure

![A quest's title, The old well, with its text open under it](disclose.png "ember · disclose")

```go
quest := ui.Element("quest-entry", ui.Disclose(),
	ui.Element("quest-title", ui.Discloser(), ui.Text("The old well")),
	ui.Element("quest-text", ui.Text("Bring three buckets of water to the mill.")),
)
doc.Open(quest)
```

It takes two elements: one that opens and closes, and one of its children that does it. A click on that child, Enter or Space while it has the focus, the pad's South or automation's `press` opens or closes the other. The child sends `ui.Clicked`, the one it opens `ui.Toggled`.

Closed, it shows its first `ui.Discloser()` child and nothing else, text included, whatever the style of the rest. This is what it does, not a look: your sheet has nothing to hide. Open, its children stand in the order you wrote them; only a `details` shows its `summary` first wherever it is written.

| Attribute | |
|---|---|
| `ui.Open()` | starts it open; set while it is open, for `[open]` and `:open`; set or removed by the program, it opens or closes it and sends `ui.Toggled` |
| `ui.Attr("name", "quests")` | one at most of that name is open: the one that opens closes the other, which sends `ui.Toggled` |

`doc.Open(n)` and `doc.SetOpen(n, on)` read and set it, without events.

- The one that opens it is its first `ui.Discloser()` child, not one deeper or after it: those only click. Put what it shows beside its words inside it.
- It has no triangle. Draw a mark with `::before`, another while it is `:open`.
- Its text names it to automation.

## Progress

![A bar filled in orange to two fifths](show-progress.png "ember · progress")

```go
bar := ui.Element("load-bar", ui.ShowProgress(), ui.Value("40"), ui.Attr("max", "100"),
	ui.Element("load-fill"),
)
bar.SetAttr("value", "75")
```

It says how far something is. Automation records it as a bar, its value from 0 to 1, named by its `label` or its `aria-label` and never by the text in it. It takes no focus and no press.

| Attribute | |
|---|---|
| `ui.Value(v)` | how far, from 0 to `max`; without it nothing is known but that it goes on, and `:indeterminate` matches |
| `max` | the end (1) |

`appearance: auto` (`style.Appearance(style.AppearanceAuto)`) has ui draw its own bar in the element's box, the track in `background-color` and the fill in `accent-color`. Without it, what shows it is yours. Your sheet can size a fill from the attributes alone, and follows them as they change:

```css
load-bar {
	--share: calc(attr(value type(<number>), 0) / attr(max type(<number>), 1));
}

load-fill {
	display: block;
	width: calc(var(--share) * 100%);
}
```

## Picture

![A framed panel, three times its size, its pixels sharp](show-picture.png "ember · picture")

```go
frame := ui.Element("wall-frame", ui.ShowPicture(),
	ui.Attr("src", "panel.png"),
	ui.Attr("alt", "A framed panel"),
)
```

It shows a picture at the picture's own size, or at the size your sheet gives it, keeping its ratio where one side is set. Its `alt` names it to automation, and stands in for a picture that isn't found. It takes no focus, and a click on it goes to the control it is in.

| Attribute | |
|---|---|
| `src` | the picture, found as an `img`'s ([img](02-elements/35-img.md)); changed, the element shows the new one |
| `srcset`, `sizes` | pictures to choose from, by the screen's density or the width it takes. The `html.Source`s before it in a `html.Picture` are read too |
| `loading`, `fetchpriority` | when its picture is asked for, as an `img`'s |
| `alt` | its name, and its words while it has no picture |

- What is inside it is not shown: a caption goes beside it.
- An element has one behaviour, so `html.Img(ui.Press())` presses and shows no picture, which leaves it no size either. A picture one presses is an element that presses, with the picture in it:

  ```go
  card := ui.Element("shop-card", ui.Press(), ui.OnClick(buy),
  	html.Img(ui.Attr("src", "lantern.png"), ui.Attr("alt", "Lantern")),
  )
  ```

- `width` and `height` as attributes size an `img` alone. Write them in your sheet.
- `object-fit`, `object-position` and `image-rendering` place and draw it.
- A copy as HTML writes the element as it is, which a browser shows no picture for. Use `html.Img` for what is meant to be copied.

## Try it

[main.go](../../examples/94-behaviours/main.go)

[press.go](../../examples/94-behaviours/press.go)

[check.go](../../examples/94-behaviours/check.go)

[range.go](../../examples/94-behaviours/range.go)

[label.go](../../examples/94-behaviours/label.go)

[editline.go](../../examples/94-behaviours/editline.go)

[edittext.go](../../examples/94-behaviours/edittext.go)

[editnumber.go](../../examples/94-behaviours/editnumber.go)

[modal.go](../../examples/94-behaviours/modal.go)

[choose.go](../../examples/94-behaviours/choose.go)

[disclose.go](../../examples/94-behaviours/disclose.go)

[progress.go](../../examples/94-behaviours/progress.go)

[picture.go](../../examples/94-behaviours/picture.go)

[behaviours.css](../../examples/94-behaviours/behaviours.css)

[94-behaviours](../../examples/94-behaviours)
