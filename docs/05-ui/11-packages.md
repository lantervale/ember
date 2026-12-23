# The packages of ui

Which package does what, and who imports which. The first table is true on `main` today. What the plan [ember#867](https://github.com/lantervale/ember/issues/867) changes is **planned**, and each package under that heading says how far it is. The plan's target layout is [decision 0299](../99-decisions/0299-the-stylesheet-language-becomes-optional.md); the behaviours of its phase 7 have their own, [decision 0300](../99-decisions/0300-an-element-is-given-its-behaviour-a-tag-only-asks-for-one.md).

Where the plan stands, from its pull requests on `main` `4899aacd` (23 December, 19:14):

- **Done:** phase 0 (the guard), phase 1 (the loose pieces), phase 2 (the computed style is `ui/internal/computed`, and `ui/style` exists), phase 3 (each longhand read once, resolved, stored: all 328 longhands have a reader that turns their value into a typed one at parse, counted by css-values on `main`), and phase 7 (the [ten behaviours](12-behaviours.md) on any element).
  - What phase 3 holds: the specified colour (`values.ColourValue`) and the specified image (`values.Image`, with its gradients, stops, fades and positions) live in `ui/internal/values`, `ui/css` keeping aliases of them; an image's computed text is written from its typed tree; the transition and animation longhands (times, easings, lists) are read into typed lists, and an easing is a computed value, `computed.Easing`; a specified length is 56 bytes.
- **Begun:** phase 4, phase 5, phase 6 and phase 8.
  - **Phase 4** (selectors, conditions, rules, font faces): on `main` are `ui/selector`, the conditions, the counter styles, the font faces and their palettes, the declaration, the style rule with its scope, keyframes and position tries, the split of a `Sheet` in two (the engine's half is `rules.Sheet`; its text, imports and refusals are functions of `ui/css`), and an element's custom properties as one value, `computed.Customs`. `style.Rule` writes a rule in Go, with `Also` for more selectors and `While` for a look of its control; `style.Sheet` gathers rules into a `style.Stylesheet`, and `ui.Defaults` gives a Document sets of them at the default's rank.
  - **Phase 5** (late values): the plain longhands, `width`, the 34 length longhands (the sides of the margin, padding, inset, scroll margin and scroll padding, the gaps, `column-width` and `column-height`, `shape-margin`, `offset-distance`, `text-underline-offset`, `perspective`, `height`, the minimum and maximum sizes and `flex-basis`), the 59 longhands of an element with no colour (the letter and line spacing, the radii, the opacity, the grid lines and tracks, the shapes, the offsets, the transforms, the image widths), the colour longhands, the image longhands and the layers of the background and the mask. In all 208 of the 328 longhands have a typed late form on `main` (css-values' count; the other 120 do not yet), settled on the element when they hold `var()`, `env()`, an untyped `attr()`, the sibling functions or `random()`, through `style.Late`. `var()` stays on the CSS side: it is parsed in `ui/css` and settled through `style.Late`, and has no Go form.
  - **Phase 8** (the look without a parser): every rule of the kit's look, 346 of them, and the default sheet's rules are written in Go, their declarations still CSS text; the look of the controls is marked as a set of its own, which becomes `html.Controls()`.
  - **Phase 6** (the cut): started, not done. `ember/css` exists and forwards to `ui` and `ui/css`; every caller in ember and in light uses its names (ember#1014, light#378). The language itself has not moved there.
- **Not started:** the typed properties of `ui/style` beyond those the Today table lists; keyframes and transitions in `ui/style`, which have no public name yet (underneath, `rules.Keyframes`, `rules.Keyframe` and `computed.Easing` are typed); the neutral element; the element names to `html`; the kit one folder up; the move of the engine's packages to `ember/internal`. The cut merges when it is ready.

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
| `ui/internal` | the DOM, the computed style (`ui/internal/computed`), the selectors and their matching (`ui/internal/selectors`), the maths of a value (`values`), the declaration, the style rule and its scope (`rules`), the conditions of `@media` and `@container` (`conditions`), counter styles (`counterstyles`), font faces (`fontfaces`), and what the other packages share |
| `ui/layout`, `ui/paint` | where boxes go, and how they are drawn on a canvas; both free of `ui/css` |
| `ui/control` | what the form controls do, apart from any look |
| `ui/kit` | ember's components and their look, built from the elements; each rule of the look is written in Go, its declarations still CSS text, parsed at start |
| `ui/svg`, `ui/web`, `ui/align`, `ui/export` | SVG pictures, fetching pictures and fonts, the alignment check, writing a Document as an HTML page |
| `ui/media` | what a style asks of its surroundings: font units, scroll and snap state, the title bar's area, and the conditions of `@media` and `@container` |
| `ui/font` | font faces, named by rules |
| `ui/style` | the typed vocabulary of style, begun: the documentation, `style.Value`, `style.Late`, `style.Keyword`, `style.Element`, `style.Size`, `style.Rule`, `style.Sheet`, the pictures (`style.Image`, `style.Picture`, `style.NoImage`, `style.Layers`) and the properties written as functions: `Width`, `Color`, `BackgroundColor`, `Display`, `Cursor`, `Position`, `TextAlign`, `AlignItems`, `JustifyContent`, the sides of `Padding` and `Margin`, `RowGap` and `ColumnGap`, the four radii, the five picture properties (`BackgroundImage`, `MaskImage`, `BorderImageSource`, `MaskBorderSource`, `ListStyleImage`), and `Padding`, `Margin`, `Gap` and `BorderRadius` for all sides at once |
| `ui/selector` | selectors written from Go, such as `selector.ID("menu").Child(selector.Class("item").Hover()).Before()`; the engine matches elements against them alone, and `style.Rule` takes them |
| `ease` | the easing curves, `ease.CubicBezier` among them, which `ui/css` no longer holds |
| `tools/rewrite` | the tool that makes the plan's mechanical changes, a name renamed everywhere with its imports ([the rewrite tool](../design/rewrite-tool.md)) |

A program that draws an interface imports `ui`, and `ui` imports `ui/css`: every such program links the CSS parser. `ui/kit` is used by the examples, the tile editor and the game. `light`, the browser, imports `ui/css` itself, for inspection and style text.

## Planned

The last column is the state of each, from its pull requests on `main` `4899aacd`: **on main**, **open** (a pull request is open, and its number is given) or **not started**.

| Package | What it will be | Imports | State |
|---|---|---|---|
| `ui` | the engine: one neutral element with no default look, the Document, events and behaviours | `ui/style`, `ui/selector`, `ui/media`, `ui/font`, `ui/internal` | the behaviours are on main; the neutral element is not started |
| `ui/style` | the typed vocabulary of style: properties, values, rules, sheets, keyframes, transitions; no text | `ui/selector`, `ui/media`, `ui/internal` | values, rules and sheets are on main: `Value`, `Late`, `Keyword`, `Element`, `Size`, `Rule`, `Ruleset`, `Sheet` and `Stylesheet`, the pictures, and the properties listed above; the others are not started, and keyframes and transitions have no name here yet, though the engine's types for them exist in `ui/internal` |
| `ui/selector` | selectors, their states and pseudo-elements, used by rules and by code that is not style | `ui/internal` | on main |
| `ui/media` | the medium and its conditions | `ui/internal` | on main: font units, scroll and snap state, the title bar's area and the conditions |
| `ui/font` | font faces and palettes, named by rules | `ui/internal` | on main |
| `ember/internal` | what the engine and `css` share, and no program can import: the maths of a value (`values`), the computed style, the rules and the tree | nothing above it | not started: Merlin ruled that these packages go there from `ui/internal`, which `ui` and `css` both import |
| `ui/internal` | the style engine, the animation engine, the computed style (`ui/internal/computed`) | nothing above it | on main, until they move: the computed style, the selectors, `conditions`, `counterstyles`, `fontfaces`, the maths and the colours of a value in `values`, and the declaration, the style rule, keyframes and position tries in `rules`; the two engines are still in `ui/css` |
| `css` | the language, one folder up: reads CSS text into the typed values, and every API that takes or gives CSS text, `css.Style` among them | `ui`, `ui/style`, `ui/selector`, `ui/media`, `ui/font` | begun: the package is on main and forwards to `ui` and `ui/css`, every caller uses it; the language has not moved into it |
| `html` | the element names (`html.Div`) and their default look as typed rules | `ui`, `ui/style` | not started |
| `kit` | ember's components and look, one folder up, written with typed rules | `ui`, `ui/style` | begun in place: the rules are written in Go in `ui/kit`, with CSS text declarations; the move and the typed rules are not started |

The engine does not import `css`, `html` or `kit`. A program that never imports `css` loses no feature, since every style feature has a typed Go form and `css` reads text into the same values.

### Who uses what, planned

| Program | Takes |
|---|---|
| any program | the engine, and nothing else |
| a game or a tool with ember's look | the engine and `kit` |
| a program that writes styles as text | the engine and `css` |
| a program showing web content, such as light | the engine, `html` and `css`, and its own choices for how a page looks |

Light's own choices (the control font, the colours of fields) stay in light, and the kit takes the defaults a game wants. This page changes with each phase of the plan.
