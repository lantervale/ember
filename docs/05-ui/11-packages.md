# The packages of ui

Which package does what, and who imports which. The first table is true on `main` today. What the plan [ember#867](https://github.com/lantervale/ember/issues/867) changes is **planned**, and each package under that heading says how far it is. The plan's target layout is [decision 0299](../99-decisions/0299-the-stylesheet-language-becomes-optional.md); the behaviours of its phase 7 have their own, [decision 0300](../99-decisions/0300-an-element-is-given-its-behaviour-a-tag-only-asks-for-one.md).

Where the plan stands, from its pull requests on `main` `ce6bf7bd` (23 December):

- **Done:** phase 0 (the guard), phase 1 (the loose pieces), phase 2 (the computed style is `ui/internal/computed`, and `ui/style` exists), and phase 7 (the [ten behaviours](12-behaviours.md) on any element).
- **Begun:** phase 3 (each longhand read once, resolved, stored: the maths of a value, the colour maths and tree, the colour longhands and the length and keyword longhands are in, the plain longhands and the element's lengths are read once at parse, a specified length is 56 bytes, and a declaration reads its value once, at parse; the number and shadow longhands are pull requests), phase 4 (selectors, conditions, rules, font faces: `ui/selector`, the conditions, the counter styles, the font faces and their palettes, the declaration, the style rule with its scope, and keyframes and position tries are on `main`, and so is the split of a `Sheet` in two; sheets and transitions are not started), phase 5 (late values: `width` settled on the element when it holds `var()`, `env()`, `attr()` or the sibling functions, through `style.Late`) and phase 8 (the look without a parser: every rule of the kit's look, 346 of them, is written in Go, its declarations still CSS text).
- **Not started:** the typed properties of `ui/style` but `width`, which `style.Rule` gives, the move of the language to `css`, the element names to `html` and the kit one folder up.

Rulings of 23 December (ember#867), of which `style.Rule`, `style.Ruleset` and `style.Width` alone are on `main`:

- `style.Rule` and `style.Sheet` are the functions that make a rule and a sheet, and `style.Ruleset` and `style.Stylesheet` their types (Merlin).
- A typed property is a function call, one shape for every property: `style.Width(style.Px(120))`, `style.MaxWidth(style.Inherit)`, `style.Color(style.Var(accent))`. Its argument is a value of the property's kind, a keyword of the cascade or a late value; a property has no `Is`, `Px` or `As` method (Merlin).
- The default rank of a cascade is given by `ui.Defaults(sets...)`, with `html.Defaults()`, `html.Controls()` (the look of bare buttons, inputs, selects and the other controls) and `kit.Base()` as sets. These are working names (CTO).

![ember's packages today, and after the interface engine stops depending on CSS](../design/ember-without-css.svg)

## Today

| Package | What it is |
|---|---|
| `ui` | the elements, the Document, events, behaviours and the text APIs (`ui.Style`, `ui.CSS`); the element constructors such as `ui.Div` and `ui.Button`; the default look of the elements |
| `ui/css` | the CSS language and, with it, the style engine and the animation engine: tokens, parser, cascade, transitions, animations |
| `ui/internal` | the DOM, the computed style (`ui/internal/computed`), the selectors and their matching (`ui/internal/selectors`), the maths of a value (`values`), the declaration, the style rule and its scope (`rules`), the conditions of `@media` and `@container` (`conditions`), counter styles (`counterstyles`), font faces (`fontfaces`), and what the other packages share |
| `ui/layout`, `ui/paint` | where boxes go, and how they are drawn on a canvas; both free of `ui/css` |
| `ui/control` | what the form controls do, apart from any look |
| `ui/kit` | ember's components and their look, built from the elements; each rule of the look is written in Go, its declarations still CSS text, parsed at start |
| `ui/svg`, `ui/web`, `ui/align`, `ui/export` | SVG pictures, fetching pictures and fonts, the alignment check, writing a Document as an HTML page |
| `ui/media` | what a style asks of its surroundings: font units, scroll and snap state, the title bar's area, and the conditions of `@media` and `@container` |
| `ui/font` | font faces, named by rules |
| `ui/style` | the typed vocabulary of style, begun: `style.Rule(selector.Class("item"), style.Width(style.Px(120)))`, which no Document takes yet, and `style.Value`, `style.Late`, `style.Keyword` and `style.Element` |
| `ui/selector` | selectors written from Go, such as `selector.ID("menu").Child(selector.Class("item").Hover()).Before()`; the engine matches elements against them alone, and `style.Rule` takes them |
| `ease` | the easing curves, `ease.CubicBezier` among them, which `ui/css` no longer holds |
| `tools/rewrite` | the tool that makes the plan's mechanical changes, a name renamed everywhere with its imports ([the rewrite tool](../design/rewrite-tool.md)) |

A program that draws an interface imports `ui`, and `ui` imports `ui/css`: every such program links the CSS parser. `ui/kit` is used by the examples, the tile editor and the game. `light`, the browser, imports `ui/css` itself, for inspection and style text.

## Planned

The last column is the state of each, from its pull requests on `main` `ce6bf7bd`: **on main**, **open** (a pull request is open, and its number is given) or **not started**.

| Package | What it will be | Imports | State |
|---|---|---|---|
| `ui` | the engine: one neutral element with no default look, the Document, events and behaviours | `ui/style`, `ui/selector`, `ui/media`, `ui/font`, `ui/internal` | the behaviours are on main; the neutral element is not started |
| `ui/style` | the typed vocabulary of style: properties, values, rules, sheets, keyframes, transitions; no text | `ui/selector`, `ui/media`, `ui/internal` | begun: `Value`, `Late`, `Keyword`, `Element`, a rule (`Rule`) and its `Width` are on main; the other properties, sheets, keyframes and transitions are not started |
| `ui/selector` | selectors, their states and pseudo-elements, used by rules and by code that is not style | `ui/internal` | on main |
| `ui/media` | the medium and its conditions | `ui/internal` | on main: font units, scroll and snap state, the title bar's area and the conditions |
| `ui/font` | font faces and palettes, named by rules | `ui/internal` | on main |
| `ui/internal` | the style engine, the animation engine, the computed style (`ui/internal/computed`) | nothing above it | on main: the computed style, the selectors, `conditions`, `counterstyles`, `fontfaces`, the maths and the colours of a value in `values`, and the declaration, the style rule, keyframes and position tries in `rules`; the two engines are still in `ui/css` |
| `css` | the language, one folder up: reads CSS text into the typed values, and every API that takes or gives CSS text, `css.Style` among them | `ui`, `ui/style`, `ui/selector`, `ui/media`, `ui/font` | not started |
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
