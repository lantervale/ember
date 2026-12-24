# The packages of ui

Which package does what, and who imports which. The first table is true on `main` today. What the plan [ember#867](https://github.com/lantervale/ember/issues/867) changes is **planned**, and each package under that heading says how far it is. The plan's target layout is [decision 0299](../99-decisions/0299-the-stylesheet-language-becomes-optional.md); the behaviours of its phase 7 have their own, [decision 0300](../99-decisions/0300-an-element-is-given-its-behaviour-a-tag-only-asks-for-one.md).

Where the plan stands, from its pull requests on `main` `1bf2806e` (24 December, 14:00):

- **Done:** phase 0 (the guard), phase 1 (the loose pieces), phase 2 (the computed style is `computed`, now in `ember/internal`, and `ui/style` exists), phase 3 (each longhand read once, resolved, stored: all 328 longhands have a reader that turns their value into a typed one at parse, counted by css-values on `main`), phase 5 (late values: all 328 longhands have a typed late form on `main`, #1042 and #1044), and phase 7 (the [ten behaviours](12-behaviours.md) on any element, and the attributes a tag gives, which live in `ui/internal/agent`: `ui/css/hints.go` is gone, #1085 and #1091).
  - What phase 3 holds: the specified colour (`values.ColourValue`) and the specified image (`values.Image`, with its gradients, stops, fades and positions) live in `ember/internal/values`, `ui/css` keeping aliases of them; an image's computed text is written from its typed tree; the transition and animation longhands (times, easings, lists) are read into typed lists, and an easing is a computed value, `computed.Easing`; a specified length is 56 bytes.
- **Begun:** phase 4, phase 6 and phase 8.
  - **Phase 4** (selectors, conditions, rules, font faces): on `main` are `ui/selector`, the conditions, the counter styles, the font faces and their palettes, the declaration, the style rule with its scope, keyframes and position tries, the split of a `Sheet` in two (the engine's half is `rules.Sheet`; its text, imports and refusals are functions of `ui/css`), and an element's custom properties as one value, `computed.Customs`. The eleven packages the engine and `css` share, `outline`, `orient`, `computed`, `dom`, `values`, `counterstyles`, `fontfaces`, `conditions`, `selectors`, `rules` and `properties`, now live in `ember/internal` (#1045, #1060, #1064, #1066, #1157); what only `ui` uses stays in `ui/internal`. `style.Rule` writes a rule in Go, with `Also` for more selectors and `While` for a look of its control; `style.Sheet` gathers rules into a `style.Stylesheet`, and `ui.Defaults` gives a Document sets of them at the default's rank.
  - **Phase 8** (the look without a parser): every rule of the kit's look is written in Go, and so is a part of the default look's 183 rules: 86 of them are still CSS text and need the parser (css-values' count on #867); 207 of the kit's 334 rules have typed declarations (#1075, #1098, #1105); of the rest, 127 hold a variable and wait for Merlin's ruling on it, staying CSS at the cut; the look of the controls is marked as a set of its own, which becomes `html.Controls()`. `ui` takes less from `css`: the fade table is `computed`'s (#1084), the default sheet's pictures are `agent.Pictures()` (#1086), the CSS text of HTML (an `img`'s sizes, a `source`'s media, a copy's styles) goes through one plug, `ember/internal/styletext`, which `css` fills from `css/styletext.go` (#1087, #1093); a program's animation is typed from Go (`style.Keyframe`, `style.Timing`, `style.Easing`; #1094).
  - **Phase 6** (the cut): started, not done. `ember/css` exists and forwards to `ui` and `ui/css`; every caller in ember and in light uses its names (ember#1014, light#378). The language itself has not moved there. Every family of longhands is parted into an engine half and a language half, and the longhands are two tables, the engine's and the language's (#1102, #1109). The language's files imported no `dom` after #1088, and three still do: `computedvalue.go`, `matched.go` and `shorthandtext.go` (css-om settles the homes of the first two); and `compute.go` is split in eight files, six of them token-free. The engine computes no value from tokens (#1143, #1145). `sheetof.go` is cut in two: `Prepare` and `SheetOf` are the engine's, the text of a rule and of a refusal the language's (#1146). By css-om's tool, counted before the stack of #1143 to #1145, 32 files of the engine still name the language, and 173 names run the other way, from the language into the engine. The engine and the language meet at one contract, five plugs the language sets as the program starts and the engine calls, each with an answer of its own that does nothing: the custom properties of an element (`customsWorker`, #1165), the registered properties (`registrar`), a `style` attribute (`styleReader`, #1159), the turned values of a fallback position (`tryTurner`) and the text of an image (`imageWriter`, not on `main` yet); `internal/styletext` stands beside them. The record of it, decision 0301, is open in #1176. The cut is set for the evening of Monday 28 December, by engine-core's count; the checklist is on #867.
- **Not started:** the typed properties of `ui/style` beyond those the Today table lists (112 functions today); transitions and the keyframes of a stylesheet in `ui/style`, which have no public name yet (underneath, `rules.Keyframes`, `rules.Keyframe` and `computed.Easing` are typed); the neutral element; the element names to `html`; the kit one folder up. The cut merges when it is ready.

The first WPT and reftest run since the split began (ember#1048, 24 December): `css/` gains 426 subtests against the base and loses none, the reftests pass 7,322 of 7,322 (on `c649eb5a`), and outside `css/` the results are equal. The run found two regressions, both fixed (#1072, and #1089 with #1097). A third, #1130, was found during the refactor, while typing the default look, and is fixed too; the `css/cssom` tests do not see it, and `html/` and rendering were not run.

Rulings of 23 December (ember#867), the names kept as they are:

- `style.Rule`, `style.Ruleset`, `style.Sheet` and `style.Stylesheet` are on `main` (Merlin).
- A typed property is a function call, one shape for every property: `style.Width(style.Px(120))`, `style.MaxWidth(style.Inherit)`. Its argument is a value of the property's kind, a keyword of the cascade or a late value; a property has no `Is`, `Px` or `As` method (Merlin). `width`, the colours, `display`, `cursor`, `position`, the alignments, the paddings, the margins, the gaps, the radii and the five picture properties are so spelt on `main`.
- The default rank of a cascade is given by `ui.Defaults(sets...)`, with `html.Defaults()`, `html.Controls()` (the look of bare buttons, inputs, selects and the other controls) and `kit.Base()` as sets. `ui.Defaults` is on `main`; the three sets are not.
- The twelve names of the first pass are kept: `css.InMedia`, `css.MediaText`, `css.ScriptKeyframe`, `style.NativeLook`, `style.BaseSelectLook`, `ui.Defaults`, `html.Defaults`, `html.Controls`, `kit.Base`, `style.Setting`, `style.Look` and `style.Size` (Merlin).

![ember's packages today, and after the interface engine stops depending on CSS](../design/ember-without-css.svg)

## Today

| Package | What it is |
|---|---|
| `ui` | the elements, the Document, events, behaviours and the text APIs (`ui.Style`, `ui.CSS`, which `css` forwards to); the element constructors such as `ui.Div` and `ui.Button`; the default look of the elements |
| `css` | the stylesheet language under its own name: `css.Style`, `css.CSS`, `css.Stylesheet`, `css.AddSheet`, `css.MatchedRules`; it forwards to `ui` and `ui/css`, and every caller in ember and light uses it |
| `ui/css` | the CSS language and, with it, the style engine and the animation engine: tokens, parser, cascade, transitions, animations |
| `ember/internal` | what the engine and `css` share, no program being able to import it: the DOM (`dom`), the computed style (`computed`), the selectors and their matching (`selectors`), the maths of a value (`values`), the declaration, the style rule and its scope (`rules`), the conditions of `@media` and `@container` (`conditions`), counter styles (`counterstyles`), font faces (`fontfaces`), `outline`, `orient`, `properties` (the property tables, shorthands and logical sides, which the engine and the language both read), and `styletext`, where the language plugs in its reading of the CSS text HTML holds |
| `ui/internal` | what only `ui` uses: the agent, the box tree, the effects, the kept paint, the fonts, and the rest |
| `ui/layout`, `ui/paint` | where boxes go, and how they are drawn on a canvas; both free of `ui/css` |
| `ui/control` | what the form controls do, apart from any look |
| `ui/kit` | ember's components and their look, built from the elements; each rule of the look is written in Go, 207 of 334 with typed declarations and the rest still CSS text, parsed at start |
| `ui/svg`, `ui/web`, `ui/align`, `ui/export` | SVG pictures, fetching pictures and fonts, the alignment check, writing a Document as an HTML page |
| `ui/media` | what a style asks of its surroundings: font units, scroll and snap state, the title bar's area, and the conditions of `@media` and `@container` |
| `ui/font` | font faces, named by rules |
| `ui/style` | the typed vocabulary of style, begun: the documentation, `style.Value`, `style.Late`, `style.Keyword`, `style.Element`, `style.Size`, `style.Rule`, `style.Sheet`, the pictures (`style.Image`, `style.Picture`, `style.NoImage`, `style.Layers`) and 112 properties written as functions, longhands and shorthands: the sizes (`Width`, `Height` and the minimums and maximums), the paddings, margins, insets and gaps, the radii, the borders and the outline, the colours (`Color`, `BackgroundColor`, `AccentColor`, `CaretColor`, `ColorScheme`), the five picture properties (`BackgroundImage`, `MaskImage`, `BorderImageSource`, `MaskBorderSource`, `ListStyleImage`), `Display`, `Position`, `Cursor`, `Float`, `Clear`, the alignments, flex (`Flex`, `FlexGrow`, `FlexShrink`, `FlexBasis`, `FlexDirection`), the overflows, `Visibility`, `ZIndex`, `Opacity`, `BoxSizing`, `ObjectFit`, the shadows, the text (`TextAlign`, `WhiteSpace`, `OverflowWrap`, `TextOverflow`, `VerticalAlign`), the font (`FontFamily`, `FontSize`, `FontWeight`, `FontStyle`) and the grid (`GridTemplateColumns`, `GridTemplateRows`, `GridColumn`, with `Fr`, `MinMax`, `Repeat`, `Line` and `Span`), the layers of the background (`BackgroundRepeat`, `BackgroundSize`) and the list properties, and a program's animation (`Keyframe`, `Frame`, `Timing`, `Easing`, `Bezier`, `Steps`) |
| `ui/selector` | selectors written from Go, such as `selector.ID("menu").Child(selector.Class("item").Hover()).Before()`; the engine matches elements against them alone, and `style.Rule` takes them |
| `ease` | the easing curves, `ease.CubicBezier` among them, which `ui/css` no longer holds |
| `tools/rewrite` | the tool that makes the plan's mechanical changes, a name renamed everywhere with its imports ([the rewrite tool](../design/rewrite-tool.md)) |

A program that draws an interface imports `ui`, and `ui` imports `ui/css`: every such program links the CSS parser. `ui/kit` is used by the examples, the tile editor and the game. `light`, the browser, imports `ui/css` itself, for inspection and style text.

## Planned

The last column is the state of each, from its pull requests on `main` `1bf2806e`: **on main**, **open** (a pull request is open, and its number is given) or **not started**.

| Package | What it will be | Imports | State |
|---|---|---|---|
| `ui` | the engine: one neutral element with no default look, the Document, events and behaviours | `ui/style`, `ui/selector`, `ui/media`, `ui/font`, `ember/internal`, `ui/internal` | the behaviours are on main; the neutral element is not started |
| `ui/style` | the typed vocabulary of style: properties, values, rules, sheets, keyframes, transitions; no text | `ui/selector`, `ui/media`, `ember/internal` | values, rules and sheets are on main: `Value`, `Late`, `Keyword`, `Element`, `Size`, `Rule`, `Ruleset`, `Sheet` and `Stylesheet`, the pictures, and the properties listed above; the others are not started, and the keyframes of a stylesheet and transitions have no name here yet, though the engine's types for them exist in `ember/internal` |
| `ui/selector` | selectors, their states and pseudo-elements, used by rules and by code that is not style | `ember/internal` | on main |
| `ui/media` | the medium and its conditions | `ember/internal` | on main: font units, scroll and snap state, the title bar's area and the conditions |
| `ui/font` | font faces and palettes, named by rules | `ember/internal` | on main |
| `ember/internal` | what the engine and `css` share, and no program can import: the maths of a value (`values`), the computed style, the rules and the tree | nothing above it | on main: the eleven packages moved or made there (#1045, #1060, #1064, #1066, #1157) |
| `ui/internal` | what only `ui` uses, and the style engine and the animation engine | `ember/internal` | the two engines are still in `ui/css`; `agent` becomes `html` at the cut |
| `css` | the language, one folder up: reads CSS text into the typed values, and every API that takes or gives CSS text, `css.Style` among them | `ui`, `ui/style`, `ui/selector`, `ui/media`, `ui/font` | begun: the package is on main and forwards to `ui` and `ui/css`, every caller uses it; the language has not moved into it |
| `html` | the element names (`html.Div`) and their default look as typed rules | `ui`, `ui/style` | not started |
| `kit` | ember's components and look, one folder up, written with typed rules | `ui`, `ui/style` | begun in place: the rules are written in Go in `ui/kit`, 207 of 334 with typed declarations; the move is not started |

The engine does not import `css`, `html` or `kit`. A program that never imports `css` loses no feature, since every style feature has a typed Go form and `css` reads text into the same values.

### Who uses what, planned

| Program | Takes |
|---|---|
| any program | the engine, and nothing else |
| a game or a tool with ember's look | the engine and `kit` |
| a program that writes styles as text | the engine and `css` |
| a program showing web content, such as light | the engine, `html` and `css`, and its own choices for how a page looks |

Light's own choices (the control font, the colours of fields) stay in light, and the kit takes the defaults a game wants. This page changes with each phase of the plan.
