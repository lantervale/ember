# Focus and keys

A screen works with the keyboard and a pad as well as the mouse: one element has the focus, the keys and the pad move it and press it, and Escape or the pad's East goes back. With nothing focused, the keys are the game's.

![The settings panel, Save focused by Tab](focus.png "ember · settings")

## What the player presses

| Input | Does |
|---|---|
| Tab, Shift-Tab | moves to the next or previous focusable element, in `tabindex` order, once something has the focus. A field of one line it comes to has its text selected, so typing replaces it; a click, an arrow, a pad or `doc.Focus` selects nothing |
| the arrows | moves the focus to the nearest element that way; in a page written for browsers, they [scroll it](#in-a-page-for-browsers) |
| the pad's cross or stick | the same as the arrows |
| Enter, Space, the pad's South | presses the focused element, when it is one that presses: a `tabindex` alone [does not](12-behaviours.md). A checkbox, a switch and a radio input take Space and South: Enter submits their form, and without one is the program's |
| Escape, the pad's East | closes a menu or a modal dialog, else sends `BackPressed` |
| a click | focuses quietly, without the outline |
| Cmd/Ctrl+C, Cmd/Ctrl+A, Shift and a moving key | copies, selects all and extends the [selected text](04-events.md#selected-text), while no field has the focus and there is text to select; otherwise they are the game's |

### What is not seen

What has `visibility: hidden` or `collapse`, `display: none` or no width takes no focus, as in Chrome: Tab, the arrows and a pad pass it, and it loses the focus it had once it is hidden. One that fades by a `transition` of `visibility` keeps it until the end. `opacity: 0` hides nothing from the keys.

### A list that scrolls

Tab stops at a box that scrolls (`overflow: auto` or `scroll`), as in Chrome, when it holds more than it shows and nothing in it takes the focus: a long text can be read without a mouse. The arrows, Space, Page Up, Page Down, Home and End then scroll it. In a program the arrows and a pad come to it too, and leave it where it scrolls no further.

- A list of buttons, links or fields is no stop of its own: Tab goes to what it holds.
- `ui.TabIndex(-1)` on the box takes it out of the order.
- `doc.Focus(box)` gives the focus to any box that scrolls, whatever it holds. A click gives it none.
- The box loses the focus once its content fits.

### In a page for browsers

With `ui.BrowserSheets()` and `ui.ScrollingViewport()`, a Document is a browser's page, and the keys that no control takes scroll it, whatever has the focus: the arrows by 40 points, Space by a page, back with Shift. They never move the focus. A pad's cross and stick still do. Tab gives the focus to the first control of a page where nothing has it.

The same holds for such a page in an iframe, where a scroll it has no more room for goes on to the page round it. A program that shows one in a pane is left by Tab, or by the pad. A pane without `ui.BrowserSheets()` lets the arrows walk out of it.

More keys do there what they do in a browser:

- Enter on a check, a radio or a range submits its form, as in a text field. Space is what checks.
- Space on a link scrolls the page. Enter is what follows it.
- Escape in a text field leaves the focus where it is.
- A field nobody has touched has its caret before its text. In a program it is after it.
- Up and Down move a range as Right and Left do. Written from right to left, its Left is more and its Right less.
- Each step of a number field by an arrow or the wheel sends `ui.Changed` at once, not as the focus leaves.

## Giving and reading the focus

| | |
|---|---|
| `ui.Attr("autofocus", "")` | the first focus, as on a page's load. A page written for a browser (`ui.BrowserSheets()` with `ui.ScrollingViewport()`) gives it once: to the first element that has the attribute and can take the focus, unless something has it already or the page has a target (`doc.SetTarget`). In a `html.Iframe` of a program it waits until the iframe has the focus, and a click in the page ends the wait |
| `doc.Focus(n)`, `doc.Focused(n)` | give or read the focus, shown as from Tab. An element shown this frame gets it at its first layout, so a screen is shown and focused in one call; a later `Focus` replaces it, and leaving the Document drops it |
| `doc.Blur()` | takes the focus away, as an address field after Enter: a text field commits its edit, and the keys are the game's again |
| a modal dialog | keeps the focus inside until it closes, and owns its window's input: other Documents and twod widgets get no hover, clicks or keys, and the game reads `PointerCaptured` and `KeyboardCaptured` true ([decision 0053](../99-decisions/0053-a-modal-owns-its-windows-input.md)) |

## Styling by device

| Selector | Matches |
|---|---|
| `:focus-visible` | only focus from keys or a pad |
| `html[data-input-device="keyboard"]` | the last device used: `keyboard`, `mouse`, `gamepad` or `touch`, so CSS shows its glyphs |

## Keys in a text field

A key nothing takes is a `KeyPressed` on the focused element. With nothing focused and no modal dialog, the keys are the game's.

- **On macOS, Home, End, Page Up and Page Down in a text field scroll** the field, else what holds it, and leave the caret, as in Chrome there. With Shift they select: Home and End to the ends of the text, the page keys by a page; with Option the page keys move the caret. Command with an arrow goes to the end of a line or of the text. On Windows and Linux these keys move the caret.
- In a focused text field, `OnKey` hears each key pressed or repeated before the field acts on it, as a page's keydown. `e.PreventDefault()` keeps the field from it: a console walks its history on Up, or takes Shift+Enter for a new line.
- A Document made with `ui.KeysFirst()`, as a browser's page, has `OnKey` hear every key that way, on the focused element, else the open modal, else the body, before ui moves the focus, presses or goes Back. `e.PreventDefault()` keeps ui from it ([decision 0277](../99-decisions/0277-a-page-document-hears-its-keys-before-ui-acts.md)). It hears the modifiers as they go down too.
- In a page written for browsers, Space clicks a button, a checkbox, a radio or a summary as it comes up, and the element matches `:active` until then. It clicks nothing when a callback prevented it, in `OnKey` or in `OnKeyUp`, or when the focus left the element. In a program it clicks as it goes down.
- The event says which modifiers were held, `e.Shift`, `e.Alt`, `e.Control`, `e.Super`, and `e.Command` the shortcut one (Super on macOS, Control elsewhere), even while the field has the keyboard and `win.Input()` reads them up.
- A callback of the field's own events sets its value with `doc.SetValue` at once, the caret at the end. The game's other `SetValue`s wait while the player types. In a page for browsers (`ui.BrowserSheets()` with `ui.ScrollingViewport()`) they count at once, as a script's `field.value`: the caret goes to the end where the text changes, and the field has changed, as it is left, where its text is another than when it was entered ([decision 0142](../99-decisions/0142-the-pointer-and-the-keys-reach-callbacks-as-a-pages-dom-events.md)).

### Text an input method composes

While an input method composes (Japanese, Chinese, Korean, an accent made with a dead key), the focused field shows the unfinished text at its caret, underlined, in place of the selection. `doc.Value(field)` has none of it until it ends. The part being converted is shown selected.

- While it composes, the keys are the input method's: the field acts on none of them.
- When the focus leaves the field, or a press falls in it, the field keeps the text as it stands.
- `doc.SetValue` ends it, and the value is the program's.
- A test plays a person composing with `win.Input().SetComposition(input.Composition{Text: "にほん", From: 3, To: 3})`, then an empty one and the finished text.

macOS tells ember of a composition, and keeps from the program the keys the input method uses meanwhile; the list of candidates opens at the field's caret. Windows, Linux and the browser do not yet ([ember#914](https://github.com/lantervale/ember/issues/914)): there, only the finished text arrives.

## Several Documents in a window

A window can hold several Documents: a screen and a dialog of its own, for instance. While a modal dialog of another Document is open in the window, a Document's focused element keeps the focus: `doc.Focused(n)` stays true and no event is sent. It matches neither `:focus` nor `:focus-visible`, though, so it doesn't look focused under the dialog. Both return when the dialog closes or its Document is hidden ([decision 0073](../99-decisions/0073-a-focused-element-under-anothers-modal-looks-unfocused.md)).

## The first frame

A Document takes no key or pad press in its first frame, nor in the first frame it draws after being hidden. So the Escape that opened a pause menu is never also that menu's `BackPressed`.

```
go run ./examples/92-ui-kit -element settings
```
