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
| `registrar` | `property.go` | the sheets, the medium or a script's definitions change (`transitions.go`, `registered.go`, `restyler.go`), or a declaration is worked out by itself (`resolve.go`) | no property is registered | #1138 |
| `styleReader` | `parse.go` | an element with a `style` attribute is styled or inspected (`restyler.go`, `inspection.go`) | the attribute says nothing | #1159 |
| `tryTurner` | `positiontry.go` | the fallback positions of an element are worked out (`tryfallbacks.go`) | a fallback that turns its values is left out | #1152 |
| `imageWriter` | `imagelanguage.go` | an image is computed (`imagefamily.go`, `imagesourcefamily.go`) | no text is kept | #1198 |

A fallback position (`position-try-fallbacks`) says where a box goes when it does not fit, and a tactic in it, such as `flip-block`, turns the box's values round: `top` becomes `bottom`.

The engine's files are in `internal/cascade`. The language's are still in `ui/css`, and go to `ember/css` at the cut.

**`internal/styletext` stays beside the five.** It is a plug too, set by `css/styletext.go`, but the Document calls it: for the text HTML holds (`sizes`, `media`) and for what a copy writes. The five serve the working out of a style. The plan is for `styleReader`, `registrar` and `customsWorker` to join it at the cut.

**The default look is a plug beside the five, and not the language's.** How elements look before a program says anything names elements, which the engine does not. So the engine asks for that sheet through `DefaultLookPlug` (`defaultlook.go`, #1206): a browser's or a game's, with the page's font family or without. `ui/internal/defaultlook` answers it from `internal/agent`, and `ui` imports it itself, so a program has its default look with the language or without. A program can give the sets itself (decision 0305): the plug then answers with the rules of `ui`'s own boxes alone. Without an answer the sheet has no rule: every element is inline, with no margin and no bold, what a page hides shows, and presentational attributes such as `width` say nothing. The language does not name this plug, so it is not among the names below.

**A seventh plug reads a Document's stylesheets, between `ui` and the language.** It is `rules.Reader`, in `internal/rules`, set by `sheetreader.go` of `ui/css`. Its questions are `Sheet` and `Rules`, a text read whole or rule by rule; `Refused` and `Written`, one of those rules; `Joined`, sheets under one medium; `Imported` and `WithImports`, the imports of a sheet; `Decoded`, its bytes. The engine never calls it, so none counts among the 38 below. A test holds this list to the interface and to what `ui` asks: one more is agreed here first.

**A plug is only for what the engine can do without.** The text a program writes itself is not that: a function that takes CSS text and does nothing because a package was not imported is a trap. So the names that take such text (`ui.Stylesheet`, `ui.Style`, `SetStyle`) get no plug; they leave `ui` for `css` at the cut, and a program that uses them imports the language. The seventh plug keeps to this: a text reaches it only through those names, so the language is there whenever it is asked. Until the cut `ui` imports the language itself.

**Both halves read one table by name**, `internal/properties` (#1157, #1184): the longhands, the shorthands, the logical sides and the pseudo-elements. It imports only `computed`, `selectors` and `rules`, which the language may import itself, so it is no way round the border; a guard holds that.

**The language asks an element through questions** (`Answers`, and `ImageElement` for an image): its units, its scheme, a custom property, an attribute, its place among its siblings. The element notes what was asked, so a style that read an answer of its own is shared with no other element.

**Reading a value back**, for the inspector or a tactic, goes through one type, `ElementRead` (#1174). It places a value in the element's style and gives the result. The engine's working context stays private.

**The contract is these 38 names of the engine, and no other.** A test holds the list of `tools/cssmap` to this table, a second one fails when the language names anything else of the engine, and `go run ./tools/cssmap -contract` prints what it takes. One name more is a widening of the border and is agreed here first; one that is gone leaves the table. A method is written after its type; the methods of an interface count with it.

| Group | Names the language uses | For |
| --- | --- | --- |
| The plugs (5) | `CustomsWorkerPlug`, `RegistrarPlug`, `StyleReaderPlug`, `TryTurnerPlug`, `ImageWriterPlug` | set the language's own |
| What the plugs exchange (4) | `FontDeclarations`, `FontReads`, `RegisteredProperties`, `Shares` | the font a custom property reads, the registered properties, a late shorthand's parts |
| The questions (2) | `Answers`, `ImageElement` | what a value asks of its element |
| The read of a value (10) | `ElementRead` and its `Style`, `Units`, `Place`, `LonghandOf`, `SettledLate`, `LineCount`, `SnappedWidth`; `BlankElement`, `HeldValue` | place a value and read what it computed to |
| A styled element (7) | `StyledElement` and its `Styled`, `Style`, `Applying`, `Inspected`, `InspectedPseudo`, `MovingStyle` | what the inspector is handed in place of a node |
| Its inspection (7) | `InspectedElement` and its `Read`, `Declaration`, `InheritsFrom`, `OwnInitial`, `InTopLayer`; `Found` | the cascade of that element, worked out again |
| The style engine (3) | `Transitions` and its `Redefine`; `TakesPart` | what a script registers, and whether a longhand takes part in animations |

They are exported from `internal/cascade`, since 24 December 2026. Types and functions of the packages the language may import (0299) are not listed: they are plain values, not a border.

None of these names is part of ember's public API.

**Until the cut, `ui/css` passes on 35 names of the engine, so that light and the game compile unchanged; the cut removes them:** the types `Transitions`, `Element`, `StyledElement`, `RunningTransition`, `Scripted`, `AnimationEvent`, `AnimationEventKind`, `TransitionEvent`, `TransitionEventKind`; the functions `NewTransitions`, `Compute`, `Resolve`, `SheetOf`, `Prepare`, `FontFaceRanks`; the constants `AnimationCancel`, `AnimationEnd`, `AnimationIteration`, `AnimationStart`, `TransitionCancel`, `TransitionEnd`, `TransitionRun`, `TransitionStart`, `WholeCounterStyles`, `WholeFocus`, `WholeFonts`, `WholeMedia`, `WholeMediaRead`, `WholePreferences`, `WholeProperty`, `WholeScale`, `WholeSheets`, `WholeTitleBar`, `WholeUnsaid`, `WholeViewport`. All were public before the engine had its package. New until the cut: a program that holds a `Transitions` can call its `Redefine`, and one that holds a `StyledElement` its `Styled`, `Style`, `Applying`, `Inspected`, `InspectedPseudo` and `MovingStyle`, though their package is internal; through what these return it reaches the methods of `InspectedElement` (5) and `ElementRead` (its questions included, 20) and the fields of `Found` (4) and `LateEntry` (3). None is for programs. No version of ember is released while they are reachable. A test holds this list to `ui/css`, so another name joins it here first.

## Alternatives

- One table of functions the language hands over: one value to pass around, but a missing function is a crash, where an answer that does nothing is a program without CSS.
- Export the working context: nothing to write, but each field becomes something the language may read or change, and the engine could no longer change how it styles.
- Pass the language to each Document: two Documents could differ, which nothing asks for, and every function between the Document and the element would carry it.

## Consequences

A program that does not import the language runs, and styles from Go only. A new need of either half shows as a change to one of these interfaces, in review. An answer asked through an interface can cost an allocation, so what is asked for each length measured is a method of the read itself.
