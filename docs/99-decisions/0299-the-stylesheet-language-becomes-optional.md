# 0299. The stylesheet language becomes optional

- Status: Accepted
- Date: 2026-12-22
- Area: api
- Owner: user

## Context

ember's interface engine cannot be built without CSS as a language: `ui/css` holds the tokenizer, the parser, the style engine and the animation engine together (176 files, 49,000 lines, and 231 test files), 119 of its files read tokens at the moment a style is computed, `ui` takes 58 names from it, and the engine's own look is CSS text parsed as a program starts. A program that writes its styles in Go still links the parser, and the default look of every element comes from a sheet. Merlin approved the plan on 22 December 2026 ([ember#867](https://github.com/lantervale/ember/issues/867)); this record is its home in the repository: the target layout, the names, the list of features, and the two guards. A lane that needs a new name adds it here first.

![ember's packages today, and after the interface engine stops depending on CSS](../design/ember-without-css.svg)

## Decision

- **CSS becomes one way among others to describe styles.** `ui` does not import the CSS package; the dependency points the other way, the language imports the engine and feeds it. Every style feature has a typed Go form, and CSS text is read into that form, then follows the same path: one engine, one result by construction.
- **HTML follows the same reasoning.** The element names and their default look leave `ui` for a new `html` package; `ui` keeps one neutral element, with every property at its initial value as an unknown tag in Chrome. What an element does (an input edits text, a table repairs its rows) stays in the engine for a later plan, but for the eight behaviours the kit needs.
- **Nine homes replace the one package.** A package outside `ui` may not import `ui/internal`, so only what needs nothing internal leaves `ui`.

| Home | Holds | Imports |
| --- | --- | --- |
| `ember/css` (new) | The language: tokens, parser, selector and media text, the readers that turn text into typed values, the writers back to text, and every API that takes or returns CSS text, `css.Style("…")` among them | `ui`, `ui/style`, `ui/selector`, `ui/media`, `ui/font` |
| `ember/ui/style` (new) | The typed vocabulary: properties and their values, rules, sheets, keyframes, transitions, registered properties, the late value. No text | `ui/selector`, `ui/media`, `ui/internal` |
| `ember/ui/selector` (new) | Selectors and element states, and the matching of an element against them | `ui/internal` |
| `ember/ui/media` (new) | The medium and the conditions asked of it: the window, the scheme, motion, contrast, the font units of the root, the scroll state, the title bar area | `ui/internal` |
| `ember/ui/font` (new) | Font faces: a family, its files, the characters they cover | `ui/internal` |
| `ember/ui/internal` | The style engine (matching, cascade, resolve, store, style cache), the animation engine, the computed style (`ui/internal/computed`), the value and matrix maths, and the types the engine works on, each in the package of its kind: declarations, sheets, rules, keyframes, selectors and compounds, the medium, `Dim` for a value's maths. Not private to `ui`: the packages below name them | nothing above it |
| `ember/ui` | The neutral element, documents, events, behaviours | the five above |
| `ember/html` (new) | Every constructor named after a tag, `Svg`, `Optgroup`, `Canvas` and `Iframe` included, the default look the standard gives them as typed rules, the attributes that style, a place to plug a reader of style text | `ui`, `ui/style` |
| `ember/kit` (moved) | The widgets and ember's look for games, as typed rules | `ui`, `ui/style` |

- **What moves where**, from today's `ui/css`: tokens, parser, grammar, `@import`, `@charset` and `Decode`, selector and media text, the property readers, values written back as text and the inspection devtools use go to `css`; resolve and store, matching, cascade, the style cache, transitions and animations go to `ui/internal`; interpolation and the matrix maths go to `ui/internal`; the presentational attributes go to `html`; the default sheet and the counter styles are rewritten by hand as typed rules, the standard's in `html`, Chrome's choices in light, ember's choices for games in the kit, and the `.css` text is deleted; the facts the engine is given (`FontUnits`, `ScrollState` with `Sides` and `SnapAxes`, `TitleBarArea`) go to `ui/media`; `CubicBezier` goes to `ease`.
- **The constructors move last.** Every constructor named after a tag goes to `html`, `Svg`, `Optgroup`, `Canvas` and `Iframe` included (CTO, 22 December 2026). While the old names stay, their code stays in `ui` and `html`'s functions call it, since `html` imports `ui`; the code moves into `html` in the last pull request, the one that deletes the `ui` names.
- **One type, named twice.** The types the engine works on (`Declaration`, `Sheet`, `Rule`, `Keyframes`, `Selector`, `Compound`, `Media`, and `Dim` for a value's maths) are defined under `ui/internal`, each in the package of its kind, since the engine cannot import the public packages above it. `ui/style`, `ui/selector` and `ui/media` give them their public names as Go type aliases (`type Rule = rules.Rule`), with their constructors: one type, no interface, no forwarding layer. `css`, outside `ui`, uses the public names, so what the language needs of the maths (`Dim` first) is named in `ui/style` by the same rule (CTO, 22 December 2026, from the map of ember#891).
- **Methods that speak text become functions of `css`, the receiver first.** The functions keep the methods' names: `css.SetStyle(n, s)`, `css.AddSheet`, `css.InsertSheet`, `css.ComputedStyle`, `css.ComputedValue`, `css.ComputedValueBeforeLayout`, `css.ComputedPseudoValue`; a sheet's methods that take or give CSS text become `css.Replace`, `css.InsertRule`, `css.SetMedia` and `css.Text`, the sheet first. `Rule` and `Rules` stay methods, since they give typed rules (CTO, 22 December 2026, from ember#896).
- **Names, a first pass.** `media.FontUnits`, `media.ScrollState`, `media.Sides`, `media.SnapAxes`, `media.TitleBarArea`; `selector.Tag`, `selector.Class`, `selector.ID`, `selector.Attr(name)` for `[name]`, a `selector.Attribute`, with the compared forms as its methods, `Equals`, `Word`, `Dash`, `Starts`, `Ends`, `Contains`, and `CaseInsensitive` for the `i` flag, `CaseSensitive` for `s`, neither the default (HTML compares some attributes without case), read back as a `selector.Comparison` (`Present`, `Equals`, `Word`…) and a `selector.Case` (`CaseByName`, `CaseInsensitive`, `CaseSensitive`), `selector.Any` for `*`; a selector's `Class`, `ID` and `Attr` to ask for more of the element, `Is`, `Where`, `Not` and `Has(selector.Child, …)`, and `Child`, `Descendant`, `Next` and `Later` to go on to another, each returning a new selector; a state or a place by the name of its pseudo-class, `Hover`, `FocusVisible`, `Checked`, `FirstChild`, `NthChild(a, b)`, `Lang(tag)`, `Dir(selector.RTL)`, `Heading(levels…)`, with none for `:visited`, `:autofill` and the shadow trees' ones, which match nothing; the engine's package of a kind is the plural of the public one's name, `ui/internal/selectors` under `ui/selector`, `ui/internal/conditions` under `ui/media`, whose name is a plural already, `ui/internal/rules` for what `ui/style` names; `style.Rule(sel, decls…)`, `style.Sheet`, a property's `Is(value)` and `Px(n)`; `style.Late[Specified]{For func(el Element) (Value[Specified], bool)}` for `var()`, `attr()`, `env()`, `random()` and the maths on an element's own size, built by `css`, called by the engine, with `style.Value`, `style.Keyword` and `style.Element` (next point); `css.Style`, `css.CSS`, `css.Parse`. The first pull request of each lane lands one complete case and is the model the others copy; a seat that wants another shape changes the model first.
- **A late value answers for one element** ([ember#900](https://github.com/lantervale/ember/issues/900)). What a declaration gives a property is a `style.Value[Specified]`: a specified value, a `style.Keyword` of the cascade, or a `style.Late[Specified]`, which `For` settles on an element and which is never late again.
  - `For` may give a keyword: `width: var(--x)` is `inherit` where `--x` holds `inherit`. `revert` and `revert-layer` reached through a variable count as `unset`; written plainly, the cascade answers them before this point.
  - `For` gives false where the value is invalid on that element, and the property is then unset.
  - `style.Element` is an interface the engine implements: what a late value may ask of an element, its custom properties first, then its attributes, its place among its siblings, the environment and the medium, each question added by the pull request that needs it. The engine records what was asked, and so knows which elements can share the result; `css` no longer says it by hand.
  - A custom property is opaque to the engine, which stores it and passes it down; `css` gives the function that works it out, cycles included. A registered one carries its typed value beside its text.
- **A pseudo-element ends its selector.** `Before()`, `After()`, `Marker()`, `Placeholder()`, `Selection()`, `InactiveSelection()`, `FirstLine()`, `FirstLetter()`, `Backdrop()` and the parts of bars and controls, named without the vendor's prefix (`ScrollbarThumb`, `SliderThumb`, `ProgressBar`, `MeterOptimum`…), return a `selector.PseudoElement`, which has no method to ask for more: the states come before, `item.Hover().Before()`, and `item.Before().Hover()` does not compile. `Before()` and `After()` return a `selector.GeneratedBox`, whose `Marker()` is `::before::marker`. A rule takes a `selector.Subject`, an interface only a `Selector`, a `PseudoElement` and a `GeneratedBox` satisfy. A bar's part takes its states as arguments, each a `selector.BarState`: a `BarPlace` (`Vertical`, `Horizontal`, `AtStart`, `AtEnd`, `Decrement`, `Increment`, `NoButton`, `CornerPresent`) or a `PointerState` (`Hovered`, `Pressed`); a control's part takes a `PointerState` alone (css-om, 23 December 2026).
- **What a type of the engine shows.** Its fields are private, set by its constructors and methods and read back by getters, since an alias shows every exported field and method to everyone. What the engine alone asks of it (the states, classes and places a selector reads) is an exported function of the internal package, never a method.
- **A selector's text.** `String()` builds the canonical text from the parts, the same for a selector read from CSS and one built in Go. The text as CSSOM writes it, which the parts can't give back (their order, a vendor's name), is kept beside them: the constructor that takes a compound's parts takes it as one, `Parts.Written`, and the `Written()` getter reads it back, empty for a compound built in Go. `ui/selector` names that constructor when `css` leaves `ui`. The CSSOM writer prefers the written text when there is one.
- **The features, and whether the typed form exists.** The cut waits until every line but the last three reads "exists".

| Feature | Typed home | Typed form |
| --- | --- | --- |
| Colours | `color` | exists |
| Easing: `cubic-bezier()` | `ease` | exists (ember#874) |
| Easing: `steps()`, `linear()` | `ease` | not yet |
| The facts the engine is given: font units, scroll state, title bar area | `ui/media` | exists (ember#875, ember#877, ember#878) |
| Property values: box, sizing, margins, padding, borders | `ui/style` | not yet |
| Property values: position, insets, anchor positioning, `@position-try` | `ui/style` | not yet |
| Property values: flex, grid, columns, floats | `ui/style` | not yet |
| Property values: text, fonts, writing modes, direction | `ui/style` | not yet |
| Property values: lists, counters, `content` | `ui/style` | not yet |
| Property values: backgrounds, border images, masks, clips, shapes | `ui/style` | not yet |
| Property values: transforms, individual transforms, filters | `ui/style` | not yet |
| Property values: overflow, scroll snap, scrollbars | `ui/style` | not yet |
| Property values: colours, `color-scheme`, system colours | `ui/style` | not yet |
| Images and gradients | `ui/style` | not yet |
| Maths: `calc()`, `min()`, `max()`, `clamp()`, rounding, trigonometry, `calc-size()` | `ui/style` | not yet |
| Late values: `var()`, `attr()`, `env()`, `random()`, `sibling-index()`, `sibling-count()`, `if()`, custom functions, element maths | `ui/style` and `css` | not yet (phase 5) |
| Registered properties (`@property`) | `ui/style` | not yet |
| Rules, declarations, sheets, `!important`, `@layer`, `@scope` | `ui/style` | not yet |
| Transitions, `@starting-style`, their events | `ui/style` | not yet |
| Keyframes, animations, scripted keyframes and timing, their events | `ui/style` | not yet |
| `@view-transition`, `@page` | `ui/style` | not yet |
| Selectors: type, class, id, attribute, combinators, `:is()`, `:where()`, `:not()`, `:has()` | `ui/selector` | exists (ember#892) |
| Element states: tree, link, form, focus, hover, `:target`, `:lang()`, `:dir()`, `:heading` | `ui/selector` | exists (ember#892) |
| Pseudo-elements: `::before`, `::after`, `::marker`, `::placeholder`, `::selection`, `::first-line`, `::first-letter`, `::backdrop`, the parts of a scrollbar, a range, a progress and a meter; `::part()`, `::slotted()` and `::highlight()`, which match nothing, and `::details-content`, which is refused, have no typed form | `ui/selector` | exists (ember#892) |
| Media queries, `@container` (size, style, scroll state), `@supports` | `ui/media` | not yet |
| Font faces (`@font-face`, sources, unicode ranges) | `ui/font` | exists (ember#892) |
| `@font-palette-values` | `ui/font` | not yet |
| The default look, the counter styles, the presentational attributes | `html`, light, the kit | not yet (phase 8) |
| `@import`, `@charset`, a sheet's bytes decoded | `css` | text by nature |
| Values written back as text, the inspection devtools use, warnings | `css` | text by nature |
| `var()` and `attr()` substitution | `css` | text by nature |

- **Two guards run in the gate** (`withoutcss_test.go`). One lists the packages whose code may import `ui/css`: on main 9574bb0f, `ui`, `ui/export`, `ui/internal/assets`, `ui/internal/chrome`, `ui/internal/reftest` and `ui/kit`; one more fails, one less fails too, so the list stays the measure, and it only shrinks. The other lists the files of `ui/css` that name neither `Token` nor `Component`: 57 of 176 on that main; a listed file that takes a token up fails, an unlisted file free of them fails too, and the list only grows. Tests may import `css` everywhere: engine tests move to external test packages and keep speaking CSS, which keeps the typed vocabulary complete.
- **The steps.** 0 this record and the guards (ember#876); 1 the loose pieces leave (ember#869); 2 `ui/internal/style` becomes `ui/internal/computed` and `ui/style` is created (ember#885), one mechanical pull request by `tools/rewrite`; 3 read, then resolve and store (ember#882), the three-part entry with its adapter on `width` first, then one family per pull request, then the declaration keeps what it read, once, at parse, and each element places it (the gate of the track: profile and memory measured), benchmarks no slower; the colour family reads a colour into a typed expression tree (`colourExpr`, read by `readColour`, worked out on the element by `eval`), no component kept in it, in two pull requests: first the split of the reading from the working out alone, the same results (every colour of the colour tests evaluated as the one walk read it, out-of-gamut, none channels and relative colours from currentcolor among them; the token benchmarks no slower, no more allocations), then the colour longhands on the described entry, a system colour and `light-dark()` read in both schemes and resolved by the element's used scheme, the `CurrentColorFields` bit set by the entry's one store function (the shape of the store itself is a later question), and the colour properties taken off the exclusion of the read at parse, the three benchmarks shown before and after (CTO, 23 December 2026); 4 the typed structures, one kind per pull request; 5 the late values; 6 the cut, one mechanical pull request by a tool, the import guard then covering `ui`; 7 the eight behaviours on the neutral element; 8 the look without a parser; 9 an example with the kit and typed styles only, its size and start measured. Merlin picks the moments of 2 and 6. A pull request changes structure or behaviour, never both; new code goes in new files; old names stay as forwarding names until the last user has moved, then go in one pull request. Every pull request updates the guide pages, the README lines and the AGENT.md lines it makes false.

## Alternatives

- `ui.Style` kept, working only when the program also imports `css`, as image formats register in Go: no rewrite of 2,000 call sites, but a missing import shows at run time. Rejected for `css.Style`, checked at compile time, the calls rewritten by one tool.
- Keeping the constructors `ui.Div`, `ui.Button` as a second name beside `html.Div`: two names for one thing. Every program changes its calls, by the tool.
- Generating the default sheet and the kit's rules from their `.css` text at build time: the text would stay the source. They are rewritten by hand, the reference pictures and the web platform tests guarding them.
- `html` importing `css`, as the standard refers to CSS: a page would always link the parser. `html` keeps the text of `style` attributes and plugs a reader in.
- Rewriting the 231 test files to typed styles: a year of work that would also let the typed vocabulary fall behind what CSS can say.
- One new internal package for the facts the engine is given: `ember/css`, outside `ui`, could not name them after the cut.

## Consequences

The package is split in place first, file by file, then moved last, so `main` stays shippable after each pull request and the two guards measure the way. The property table is one seat's, since two seats on it conflict; the other lanes hang from the record. Until phase 8 the kit stays as it is, since the tile editor is built on it, and every example that relies on the default look changes when it leaves unless it takes the kit's base rules. The public surface of `ui` grows, since light needs matching, inspection and custom properties from outside. How much smaller or faster a program is without the parser is unknown until phase 9; what is certain is structural: typed styles, one description per property, an engine that can be tested without text.
