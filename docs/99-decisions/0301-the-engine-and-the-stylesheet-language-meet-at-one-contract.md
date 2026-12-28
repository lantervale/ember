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

The engine's files are in `internal/cascade`. The language's reader stays in `ui/css`, which does not import `ui` ([0302](0302-css-reaches-a-document-through-a-door-no-program-can-open.md)); `ember/css` is what a program imports.

**`internal/styletext` stays beside the five.** It is a plug too, set by `css/styletext.go`, but the Document calls it: for the text HTML holds (`sizes`, `media`) and for what a copy writes. The five serve the working out of a style. The plan is for `styleReader`, `registrar` and `customsWorker` to join it once the cut is in.

**The default look is no plug: `ui` hands it over.** How elements look before a program says anything names elements, which the engine does not. So a Document gives its styles the rules of the boxes `ui` draws itself (`Transitions.StartFrom`), then the sets of its program (`AddDefault`, decision 0305). Under no sheet every element is inline, with no margin and no bold, what a page hides shows, and presentational attributes such as `width` say nothing. Until 25 December 2026 the engine asked for the look through a plug, `DefaultLookPlug`.

**A sixth plug reads a Document's stylesheets, between `ui` and the language.** It is `rules.Reader`, in `internal/rules`, set by `sheetreader.go` of `ui/css`. Its questions are `Sheet` and `Rules`, a text read whole or rule by rule; `Refused` and `Written`, one of those rules; `Joined`, sheets under one medium; `Imported` and `WithImports`, the imports of a sheet; `Decoded`, its bytes. The engine never calls it, so none counts among the 38 below. A test holds this list to the interface and to what `ui` asks: one more is agreed here first.

**A plug is only for what the engine can do without.** The text a program writes itself is not that: a function that takes CSS text and does nothing because a package was not imported is a trap. So the names that take such text (`ui.Stylesheet`, `ui.Style`, `SetStyle`) get no plug; they are `css`'s, not `ui`'s, and a program that uses them imports the language. The sixth plug keeps to this: a text reaches it only through those names, so the language is there whenever it is asked. `ui` does not import the language.

**Both halves read one table by name**, `internal/properties` (#1157, #1184): the longhands, the shorthands, the logical sides and the pseudo-elements. It imports only `computed`, `selectors` and `rules`, which the language may import itself, so it is no way round the border; a guard holds that.

**The language asks an element through questions** (`Answers`, and `ImageElement` for an image): its units, its scheme, a custom property, an attribute, its place among its siblings. The element notes what was asked, so a style that read an answer of its own is shared with no other element.

**Reading a value back**, for the inspector or a tactic, goes through one type, `ElementRead` (#1174). It places a value in the element's style and gives the result. The engine's working context stays private.

**The contract is these 40 names of the engine, and no other.** The list is `internal/cascade/contract.txt`. Two tests at the module's root hold it: `TestTheLanguageTakesTheContractAlone` type-checks the language's code, its tests apart, and fails on a name of the engine the list does not hold, and on a name of the list the code no longer uses; `TestTheContractIsTheRecords` holds the list to this table. One name more is a widening of the border and is agreed here first; one that is gone leaves the table. A method is written after its type, the type that declares it; a field counts with the type the language holds the value as, the methods of an interface with it; a type the language reaches through a value, as a method's answer, counts as one it names. Constants are not counted. Until 26 December 2026 the list was `tools/cssmap`'s, and went with the tool (#1308); the guard came back the same day.

| Group | Names the language uses | For |
| --- | --- | --- |
| The plugs (5) | `CustomsWorkerPlug`, `RegistrarPlug`, `StyleReaderPlug`, `TryTurnerPlug`, `ImageWriterPlug` | set the language's own |
| What the plugs exchange (6) | `FontDeclarations`, `FontReads`, `RegisteredProperties`, `Shares`, `LateEntry`, `LayerRanks` | the font a custom property reads, the registered properties, a late shorthand's parts, a late value settled on an element, the rank of each cascade layer |
| The questions (2) | `Answers`, `ImageElement` | what a value asks of its element |
| The read of a value (10) | `ElementRead` and its `Style`, `Units`, `Place`, `LonghandOf`, `SettledLate`, `LineCount`, `SnappedWidth`; `BlankElement`, `HeldValue` | place a value and read what it computed to |
| A styled element (7) | `StyledElement` and its `Styled`, `Style`, `Applying`, `Inspected`, `InspectedPseudo`, `MovingStyle` | what the inspector is handed in place of a node |
| Its inspection (7) | `InspectedElement` and its `Read`, `Declaration`, `InheritsFrom`, `OwnInitial`, `InTopLayer`; `Found` | the cascade of that element, worked out again |
| The style engine (3) | `Transitions` and its `Redefine`; `NoKeyframeSets` | what a script registers, and why no keyframe may set a declaration |

They are exported from `internal/cascade`, since 24 December 2026. Types and functions of the packages the language may import (0299) are not listed: they are plain values, not a border.

Amended 26 December 2026, as the guard came back: `TakesPart` left and `NoKeyframeSets` joined with #1373, `LayerRanks` with #1429; `LateEntry`, what `SettledLate` answers, was in use and uncounted, since the old guard counted the names the language wrote, not the types it reached through a value.

None of these names is part of ember's public API.

`css` passes on none of the engine's names, since one given again there would be public: `TestTheLanguagePassesNoEngineNameOn`, at the module's root, reads what it exports, the signatures of its functions and methods, the exported fields of its types and the types of its variables, through pointers, slices, maps, channels, interfaces and aliases, and fails on a type of `internal/cascade` among them (#1443, after `tools/cssmap` went with #1308). A program reaches the engine's work through a Document: `ComputedValue` and `MatchedRules` in place of an `Inspect` of a `StyledElement`, `RegisterProperty` in place of a `DefineProperty` on a `Transitions`, and the `ui.ScriptAnimation` `Animate` gives is a type of `ui`, as `ui.RunningTransition` is: the test reads `ui`'s exports too.

## Alternatives

- One table of functions the language hands over: one value to pass around, but a missing function is a crash, where an answer that does nothing is a program without CSS.
- Export the working context: nothing to write, but each field becomes something the language may read or change, and the engine could no longer change how it styles.
- Pass the language to each Document: two Documents could differ, which nothing asks for, and every function between the Document and the element would carry it.

## Consequences

A program that does not import the language runs, and styles from Go only. A new need of either half shows as a change to one of these interfaces, in review. An answer asked through an interface can cost an allocation, so what is asked for each length measured is a method of the read itself.
