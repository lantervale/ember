# 0302. css reaches a Document through a door no program can open

- Status: Accepted
- Date: 2026-12-24
- Area: core
- Owner: engine

## Context

Decision 0299 has `ui` stop importing the stylesheet language, and the functions that take or give CSS text move to `ember/css`: `css.AddSheet(doc, text)`, `css.ComputedValue(doc, n, name)`. Today they call public methods of `ui`, which the cut deletes. `css` then needs parts of a Document that no program should see, from another package.

## Decision

**Two ways, one in each direction.**

- **`ui` asks the language through a plug.** `internal/rules` declares a `Reader`: a sheet's text read whole or rule by rule, its rules written back, its imports, its bytes decoded. The language sets its own in an `init`, as for the five plugs of [0301](0301-the-engine-and-the-stylesheet-language-meet-at-one-contract.md). Without one, a text is an empty sheet. A Document goes on fetching, keeping and joining its sheets itself.
- **`css` reaches a Document through a door.** A new package, `internal/documents`, declares what `css` may ask of a Document, and `ui` answers in an `init`. The package can't import `ui`, so the door is generic: `ui` sets it in its own types, and `css` opens it once, as it starts, in the same ones.

**What the door gives**, from what light and `css` use today:

| Asked | For |
| --- | --- |
| An element as the cascade reads it, its styles brought up to date first | `MatchedRules`, `ComputedStyle`, `ComputedValue`, `ComputedValueBeforeLayout`, `ComputedPseudoValue` |
| The values layout resolves: grid tracks, insets, origins, margins and paddings, and the matrix and size a transform is written from | the same, where Chrome gives the used value |
| A sheet added, put before another, or read ahead; its text and its media read and changed, a rule put in | `AddSheet`, `InsertSheet`, `PrepareSheet`, `AddPrepared`, `InsertPrepared`, `Text`, `Replace`, `InsertRule`, `MediaText`, `SetMedia`, and the options `CSS`, `CSSPrepared`, `Stylesheet`, `InMedia`, `FetchSheets` |
| A custom property registered, and those that are | `RegisterProperty`, `RegisteredProperties` |

- **A change goes through `ui`.** The door changes a sheet as `ui` does, so however many change between two frames, the cascade is worked out once.
- **The transitions stay behind the door.** `ui.Animate` and `ui.TransitionsOf` take and give typed values, and stay public in `ui`. `css` does not get the `Transitions` themselves.
- **What needs no door:** the `style` attribute, which `css.Style` and `css.SetStyle` write on the element by `SetAttr("style", …)`, whose text the reader's plug reads at the next cascade (the element has no `SetStyle` of its own); a media query, answered for the medium the caller gives; `SheetsLoading`, `Warnings` and a sheet's `Rules`, which stay in `ui`; `KeepParsedSheets` and `KeptSheets`, a limit and a count that hold no CSS.

**The language's reader stays in a package that does not import `ui`**, as `ui/css` is today, and `ember/css` is what imports both. The tests inside `package ui` can then go on writing CSS: 45 files do, and an import of `ember/css` there would be a circle.

**Three guards.** Only `ui` and `ember/css` import the door, the reader least of all. The reader imports nothing of `ui` but the vocabulary 0299 gives it. No code of `ui` but its tests imports the reader: `ui` is off the list `cssImporters` of `withoutcss_test.go`, where it can't come back.

## Alternatives

- **Exported methods on `ui.Document`**, taking or giving types of `ember/internal`. No package to add, but every program sees them, and can call those that ask for no argument.
- **The sheets move to `css` whole**, with their fetching and their cache. The frame lands fetched sheets with the fonts and pictures, so `ui` would have to call `css` back at several points of a frame: a wider border than the one above.
- **The reader inside `ember/css`.** One package less, and the 45 test files rewritten or moved out of `package ui`, where they read private state.

## Consequences

The compiler checks every call through the door. What it can't check is that `css` opens it in the types `ui` set it with: a mistake there stops the program as it starts, naming both types, so no test of `css` could pass with it.

The plug and the door can both land before the cut, with no public name changed. The cut then deletes the text names of `ui`.
