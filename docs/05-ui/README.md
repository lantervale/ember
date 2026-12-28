# UI

`ember/ui` builds a game's screens, menus and HUD from Go. You write HTML elements, style them with a subset of CSS, and ember lays them out as Chrome lays out the same page, then draws them through twod ([decision 0049](../99-decisions/0049-ui-is-modern-html-elements-and-a-css-subset-written-from-go.md)). It replaced the first `ember/ui` in [decision 0059](../99-decisions/0059-ember-ui-is-uiv2.md).

![A settings panel: a title, a form of a name, a volume slider and a music switch, then Cancel and Save](settings.png "ember · settings")

```go
doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	kit.Theme(),
)
doc.Body().Append(
	kit.Form(kit.Field("Name", kit.TextInput("Ayla"))),
	kit.Button("Save", kit.Primary()),
)
win.Add(doc)
```

- A **Document** is one screen: the tree of elements a window shows. It is an entity, added to its window.
- **Elements** are built with functions named after their HTML tags (`html.Div`, `html.Button`…) and arguments (`ui.Arg`): attributes, classes, styles and callbacks.
- The **kit** (`kit`) is ember's own components and look, built from those elements.

## In this section

| Page | |
|---|---|
| [Document](01-document.md) | a screen: its options, pictures, fonts and SVG |
| [Elements](02-elements/README.md) | every HTML element, how to build and change it |
| [CSS](03-css.md) | what the CSS subset styles, and what it refuses |
| [Events](04-events.md) | callbacks and World events: what the player did |
| [Focus and keys](05-focus-and-keys.md) | Tab, the arrows and pads; keys in text fields |
| [Automation](06-automation.md) | element IDs and the actions tests and tools take |
| [Kit](07-kit/README.md) | ember's components: buttons, forms, tables, windows… |
| [Matches Chrome](08-chrome.md) | how close each component is to Chrome's, measured |
| [Walkthroughs](09-walkthroughs/README.md) | small programs, file by file |
| [What is missing](10-missing.md) | the known gaps, where a page written for a browser expects more |
| [The packages of ui](11-packages.md) | which package does what, who imports which, and what is planned |
| [Behaviours](12-behaviours.md) | what a control does, given to any element |
| [Selectors in Go](13-selectors-in-go.md) | selectors built from Go: begin, narrow, join, states, parts |

## Where it is going

![ember's packages today, and after the interface engine stops depending on CSS: ui, ui/style, ui/selector, ui/media and ui/font stand alone, and kit, html and css sit beside them](../design/ember-without-css.svg)

**Today (on main):** `ui` holds one element with no look of its own (`ui.Element`), the documents, the events and the behaviours, and imports no package of the CSS language. The language (36,000 lines, the package `css` since 26 December) imports the style and animation engines, now `ember/internal/cascade` (18,000 lines), and opens a door of `ember/internal` into a Document (decision 0302). A Document has only the look its program gives, `ui.Defaults(html.Defaults(), kit.Base(), html.Controls())` (decision 0305). The kit is `kit`, and HTML's elements, such as `html.Div`, are in `html` with their look. A program that gives CSS text links the parser; one that does not, such as example 95 or a program that uses the kit alone (its rules and its styles are Go since ember#1327 and ember#1346), does not.

**Planned**, and begun: `ui/selector`, `ui/media`, `internal/computed` and the [behaviours](12-behaviours.md) are on main, and the rest is marked on [the packages page](11-packages.md). The plan is [ember#867](https://github.com/lantervale/ember/issues/867), approved on 22 December 2026.

- The CSS package leaves `ui`, one folder up, and becomes `css`, one way among others to write styles. `css` imports the engine, and the engine does not import it.
- Every style feature gets a typed Go form in `ui/style`, with `ui/selector`, `ui/media` and `ui/font` beside it. CSS text is read into the same typed values.
- The element names have left `ui` for `html`, with their default look, `html.Defaults()` and `html.Controls()`; `ui` keeps one neutral element, `ui.Element`.
- The kit moves out of `ui` too, is written with typed rules, and depends on `ui` alone.

[The packages of ui](11-packages.md) is updated as each phase lands, and [Selectors in Go](13-selectors-in-go.md) shows what exists of the typed form.

## Try it

The kit gallery shows every component alone, its events logged: `go run ./examples/92-ui-kit -element button`.

[main.go](../../examples/92-ui-kit/main.go)

[look.go](../../examples/92-ui-kit/look.go)

[elements.go](../../examples/92-ui-kit/elements.go)

[core.go](../../examples/92-ui-kit/core.go)

[fetched.go](../../examples/92-ui-kit/fetched.go)

[controls.go](../../examples/92-ui-kit/controls.go)

[layout.go](../../examples/92-ui-kit/layout.go)

[inputs.go](../../examples/92-ui-kit/inputs.go)

[lists.go](../../examples/92-ui-kit/lists.go)

[windows.go](../../examples/92-ui-kit/windows.go)

[92-ui-kit](../../examples/92-ui-kit)
