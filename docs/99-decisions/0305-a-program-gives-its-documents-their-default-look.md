# 0305. A program gives its Documents their default look

- Status: Accepted. Since 25 December 2026 `ui` gives no look to a Document given no set.
- Date: 2026-12-25
- Area: api
- Owner: user

## Context

What an element looks like before any sheet (a heading is large, a paragraph has margins, `hidden` hides) was part of `ui`, one list for every Document. It mixes what HTML says, what a game's screen wants and what only a browser needs. Decision 0299 takes HTML out of `ui`.

## Decision

- **Three sets, given in this order:** `ui.Defaults(html.Defaults(), kit.Base(), html.Controls())`. `html.Defaults()` is what the standard says, with the attributes that style. `kit.Base()` is what a game's screen starts from. `html.Controls()` is the look of bare buttons, fields and gauges. `Controls` comes after `Base`, which clears a control's edges at the same weight.
- **A Document has the sets it is given, and nothing else.** One given none has no look: every element is a line of text.
- **A Document given no `ui.Defaults` has one warning.** It is no failure, since a game may draw everything itself; `ui.Defaults()` with no set says that is meant, and there is no warning.
- **`html.Controls()` without `html.Defaults()` before it is a failure:** `ui.NewDocument` panics, and says what to write. The rules correct those of `html.Defaults()`, so nothing a program wants looks like that. `kit.Base()` without it is not caught, on purpose: the kit is written with public names, a set has none to say what it needs, and this alone is no reason to add one. Its doc comment says what it expects.
- **The rules of the boxes `ui` draws itself stay in `ui`:** a title's tip, what a drag carries, a selection's handles, a closed menu.
- **A browser's own rules are inside `html.Controls()`**, and apply only under `ui.BrowserSheets()`, after every set. A game that takes `html.Controls()` gets none of them.
- **The Go font is in `html.Defaults()`**, and left out where the Document has a family of its own (`ui.GenericFamilies`).
- **The rules are in `internal/agent`**, written with `ui/style`. The tests inside `ui` need the look and can't import `html`, which imports `ui`.
- **`kit.NewDocument(options…)` gives a program of the kit the three sets and `kit.Theme()` in one call** (28 December 2026), the program's options after them. The kit imports `internal/agent` for it, in `kit/document.go` alone, the one named exception to "the kit is written with public names", and links no `html`. `ui.NewDocument` stays, for a Document with another look or none.

## Alternatives

- **Importing `html` plugs the look in**, as `css` does the language: nothing in the program would say it, and a program could not choose.
- **The browser's rules written in light, the one program that needs them:** `ui/style` can't say them. It lacks `word-spacing`, `user-select`, the system colours, `font-stretch` and the `font-variant` family. light takes them over once it can.
- **The three sets in one:** a program with a look of its own could not leave out the controls or the screen's rules.

## Consequences

Each program says one line for its look, and one that wants none has none. A program that forgets it draws every element inline and shows what a page hides, and `Warnings` says why. A test that gives a set of its own gives `html.Defaults()` too: without it a `div` is inline and has no width. In ember's tests `internal/usual` gives the three sets. `kit.Base()` and `internal/agent` hold the same rules twice, kept the same by a test.
