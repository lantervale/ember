# 0301. The engine and the stylesheet language meet at one contract

- Status: Accepted
- Date: 2026-12-24
- Area: core
- Owner: engine

## Context

Decision 0299 has the engine style an element without the CSS language. Four things it works out are still text in a page's sheet or markup: the value of a custom property, an `@property` rule, a `style` attribute, and a value that a fallback position turns round. A fifth, the text of an image, is written for the inspector. The two halves need a border that keeps the engine from naming the language, and the language from reaching into the engine's working state.

## Decision

**The language imports the engine, never the reverse.** Where the engine needs the language, it declares a small interface with an answer of its own that does nothing. The language sets its own in an `init`, as the program starts. There are five:

| Plug | Set by the language in | Called by the engine when | Without the language | Pull request |
| --- | --- | --- | --- | --- |
| `customsWorker` | `customproperties.go` | an element's declarations are applied (`applydeclaration.go`) | it has the custom properties it inherits | #1165 |
| `registrar` | `property.go` | the sheets, the medium or a script's definitions change (`transitions.go`, `registered.go`, `restyler.go`) | no property is registered | on `main` |
| `styleReader` | `parse.go` | an element with a `style` attribute is styled or inspected (`restyler.go`, `inspection.go`) | the attribute says nothing | #1159 |
| `tryTurner` | `positiontry.go` | the fallback positions of an element are worked out (`tryfallbacks.go`) | a fallback that turns its values is left out | on `main` |
| `imageWriter` | `imagetext.go` | an image is computed | no text is kept | engine-render's, to come |

A fallback position (`position-try-fallbacks`) says where a box goes when it does not fit, and a tactic in it, such as `flip-block`, turns the box's values round: `top` becomes `bottom`.

The files are those of `ui/css` today. At the cut the engine's go to a package under `ember/internal` and the language's to `ember/css`.

**`internal/styletext` stays beside the five.** It is a plug too, set by `css/styletext.go`, but the Document calls it: for the text HTML holds (`sizes`, `media`) and for what a copy writes. The five serve the working out of a style. The plan is for `styleReader`, `registrar` and `customsWorker` to join it at the cut.

**Both halves read one table by name**, `internal/properties` (#1157, #1184): the longhands, the shorthands, the logical sides and the pseudo-elements. It imports only `computed`, `selectors` and `rules`, which the language may import itself, so it is no way round the border; a guard holds that.

**The language asks an element through questions** (`answers`, and `imageElement` for an image): its units, its scheme, a custom property, an attribute, its place among its siblings. The element notes what was asked, so a style that read an answer of its own is shared with no other element.

**Reading a value back**, for the inspector or a tactic, goes through one type, `elementRead` (#1174). It places a value in the element's style and gives the result. The engine's working context stays private.

None of these names is part of ember's public API.

## Alternatives

- One table of functions the language hands over: one value to pass around, but a missing function is a crash, where an answer that does nothing is a program without CSS.
- Export the working context: nothing to write, but each field becomes something the language may read or change, and the engine could no longer change how it styles.
- Pass the language to each Document: two Documents could differ, which nothing asks for, and every function between the Document and the element would carry it.

## Consequences

A program that does not import the language runs, and styles from Go only. A new need of either half shows as a change to one of these interfaces, in review. An answer asked through an interface can cost an allocation, so what is asked for each length measured is a method of the read itself.
