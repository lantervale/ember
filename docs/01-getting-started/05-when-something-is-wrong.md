# When something is wrong

What a program tells you when something is wrong, in the words it uses, and what to do about each. The texts below are copied from runs.

## What a running program says about its pages

A Document gathers what went wrong in `doc.Warnings()`, and a program that runs prints each one once on its error output, as it starts. A misspelt selector, a look not given and a modal that cannot open say so:

```
mine: selector.Class(".card") matches no element: write selector.Class("card")
ui: a Document with no look: every element is a line of text, those hidden too; give it ui.Defaults(html.Defaults(), kit.Base(), html.Controls()), or ui.Defaults() if it needs none
ui: ShowModal of a kit-press: only an html.Dialog, or an element given ui.Modal(), opens
```

- **`selector.Class(".card")`**: a selector written in Go takes the name alone, without CSS's mark. `ID("#card")` and `Tag("<div>")` are the same fault. Without the warning the rule matches nothing and the page is only wrong.
- **A Document with no look** draws every element as a line of text. Give it `ui.Defaults(html.Defaults(), kit.Base(), html.Controls())`, or `ui.Defaults()` with no set to say that is meant ([A first screen](02-first-screen.md)).
- **`ShowModal` of a `kit-press`**, the element a `kit.Button` is, opens nothing: only an `html.Dialog`, or an element given `ui.Modal()`, opens. The line names the element's tag. An element that is in no page has words of its own: `ui: ShowModal of a kit-press that is in no page: append it first, to doc.Body() for one`.

A Document prints twenty, then one line that names `doc.Warnings()`. A test reads them itself: `doc.Warnings()` is a list of errors.

## The graphics library is missing

A program that finds no graphics library says so, and says what to do. For its author:

```
ember found no graphics library, wgpu-native, to draw with.

If you are writing this program, fetch it once, from the program's folder:

	go run github.com/lantervale/ember/tools/wgpu

If the program was given to you, the library ships beside it: installing it again puts it back.

wgpu: the library is missing: no libwgpu_native.dylib, looked for at
	…
(EMBER_WGPU_LIB names another place)
The details are in …/crash.log.
```

The places it looked for, one to a line, are the machine's own, and `crash.log` is where the crash log goes ([the page on windows](../03-windows/01-a-window.md)). The text comes twice, once printed and once as the panic that ends the program.

If the program was given to you, the library ships beside it: install it again. The command fetches the library once into your own caches, and every program run with `go run` or `go build` finds it there ([where a game finds the library](README.md#where-a-game-finds-the-library)).

## A test acts on a name that is not there

`auto.Do(w, id, act, value)` acts on an element of a World, runs the frames that takes, and returns the element or the error. An id that no element answers to says which ones do (here a test of the settings form in [Testing UI](../05-ui/09-walkthroughs/08-testing-ui.md), which meant `settings/save`):

```
automation: element not drawn: settings/sav; drawn are settings, settings/name, settings/volume, settings/music, settings/save, settings/status
```

The names are those `Snapshot` lists, twenty at most: two buttons that read "Delete" are `delete` and `delete#2`, and an act on `delete#2` presses the second ([Testing UI](../05-ui/09-walkthroughs/08-testing-ui.md), [Automation](../05-ui/06-automation.md)).

## When the program dies

A panic that escapes a frame, or a window that cannot open, leaves a `crash.log` and an `errors.log` in the game's folder, which a player sends with a report: [where they are on each system](../03-windows/01-a-window.md).
