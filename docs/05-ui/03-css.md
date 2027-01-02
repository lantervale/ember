# CSS

ui styles its elements with a subset of CSS, laid out and drawn as Chrome draws the same page. A game writes its own sheets; a page written for browsers is read with [`ui.BrowserSheets()`](#browser-sheets). What a sheet gets wrong is a warning in `doc.Warnings()`, never a crash. What ui refuses on purpose is under [What ui refuses](#what-ui-refuses); what it does not do yet is in [What is missing](10-missing.md).

| On this page | |
|---|---|
| [Where styles come from](#where-styles-come-from) | sheets, the style attribute, old pages' attributes |
| [Selectors](#selectors), [Values](#values), [Properties](#properties) | the reference: what ui reads |
| [Tables](#tables), [Floats and columns](#floats-and-columns) | how tables, floats and columns lay out |
| [Scrolling](#scrolling) | scrollbars, resizing, scrolling from the program, snapping |
| [Text](#text) | fonts, lines, decorations, vertical alignment |
| [Borders and backgrounds](#borders-and-backgrounds), [Masks and clip paths](#masks-and-clip-paths) | how boxes are painted |
| [Controls drawn from their CSS](#controls-drawn-from-their-css) | ranges, progress bars and meters styled by their parts |
| [Lines and scripts](#lines-and-scripts) | clamping, balancing, Chinese and Japanese, OpenType, writing modes, right to left |
| [What ui refuses](#what-ui-refuses) | what to write instead |
| [Anchor positioning](#anchor-positioning), [Animations](#animations), [Pseudo-elements](#pseudo-elements), [Selecting text](#selecting-text) | |
| [Media queries](#media-queries), [Container queries](#container-queries), [Nesting and scope](#nesting-and-scope) | |
| [Where a sheet came from](#where-a-sheet-came-from), [Imported sheets](#imported-sheets), [Sheets changed while a Document shows](#sheets-changed-while-a-document-shows), [Browser sheets](#browser-sheets) | sheets from the web and sheets that change |

![A card styled by its style attribute: a grid of an orange disc beside a title and a muted line](styled.png "ember · styled")

```go
html.Div(css.Style("display: grid; grid-template-columns: 48px 1fr; gap: 4px 12px; border-radius: 8px"),
	html.Div(css.Style("grid-row: span 2; width: 48px; height: 48px; border-radius: 24px; background-color: #e0a040")),
	html.Strong(ui.Text("Ember Quest")),
	html.Span(ui.Text("Area 2 · 1.5k to home")),
)
```

## Where styles come from

Stylesheets come from `css.Stylesheet(fsys, name)`, after the user-agent sheet; `css.Style(text)` is an element's style attribute, adding to what earlier arguments, such as `kit.Padding`, set. What a sheet gets wrong is in `doc.Warnings()`, never a crash.

The presentational attributes of old pages style their element as Chrome reads them, under every rule of the sheets (decision 0092):

- `width` and `height` on an `img`, an `iframe`, a `table`, a `td` or a `th` (pixels or a percentage);
- `bgcolor` on `body` and a table's parts, and `text` on `body`;
- `align` on a `div`, a `p`, a heading and a table's parts;
- `valign` on a cell, its row or its row group, and `nowrap` on a cell;
- `cellspacing` and `cellpadding` on a `table`.

So are, since [decision 0152](../99-decisions/0152-the-old-attributes-of-tables-rules-and-fonts-are-hints-as-chromes.md):

- `border` and `bordercolor` on a `table`: an outset border, a solid one in its colour, and a pixel's inset or solid border on its cells;
- `frame` (thin solid sides, the others hidden; of `border` and `frame` the later sets the width, as in Chrome) and `rules` (`all`, `rows`, `cols` lines on its cells, `groups` on its row and column groups, collapsing its borders);
- `align="left"` and `"right"` floating a `table`, an `img` or an `iframe`, and an `img`'s other aligns (`top`, `texttop`, `absmiddle`, `absbottom`, `bottom`, `middle` as `vertical-align: -webkit-baseline-middle`, its middle on the baseline);
- an `img`'s `border`, `hspace` and `vspace`;
- `background` on `body` and a table and its parts;
- `align` and `valign` on a `col` or a `colgroup` (their own style: no cell takes it, as in Chrome);
- `clear` on a `br`;
- `size`, `width`, `align`, `color` and `noshade` on an `hr`;
- `size` (1 to 7, or a step from 3), `face` and `color` on a `font`.

A colour attribute is read by HTML's legacy rules, as Chrome: a name, `#rgb`, else any text as three runs of hexadecimal digits (`bgcolor="fff"` is `#0f0f0f`). The others are in [What is missing](10-missing.md).

## Selectors

| Selector | Matches |
|---|---|
| `div`, `.class`, `#id`, `[attr]`, `[attr="value"]` | simple |
| `[attr~="word"]`, `[attr\|="en"]`, `[attr^="start"]`, `[attr$="end"]`, `[attr*="part"]`, each with the `i` flag | an attribute's value by a word, a prefix before a hyphen, its start, its end, a part; `i` compares whatever the case, and so do the values of `type`, `lang`, `rel`, `dir`, `align` and HTML's other enumerated attributes on an HTML element (`[type=checkbox]` matches `type="CHECKBOX"`), as in Chrome. The `s` flag drops the rule, as Chrome drops it |
| `a b`, `a > b`, `a + b`, `a ~ b` | descendant, child, the next sibling, a later sibling |
| `:hover`, `:focus`, `:focus-visible`, `:active`, `:disabled`, `:enabled`, `:checked`, `:open`, `:popover-open` | states; `:popover-open` is a popover shown ([below](#popovers)); `:enabled` and `:disabled` match controls only, by what an element does ([behaviours](12-behaviours.md)) whatever its tag, a control in a disabled `fieldset` (but in its first `legend`) disabled as in Chrome, an `optgroup` and the options of a disabled one too; `:checked` is also a select's chosen `option` |
| `:valid`, `:invalid`, `:user-valid`, `:user-invalid` | a field (an `input`, a `textarea`, a `select`, a submit button) by constraint validation as Chrome runs it: `required`, `pattern`, `min`, `max`, `step`, `minlength` and `maxlength` once the player edited the field, `type` `email` (and `multiple`), `url`, `number`, a required `select` left on its empty first option or a required listbox with none selected, a required radio group none of which is checked. A disabled or read-only field, a hidden input, a plain or reset button is neither; a `form` is `:invalid` when a field it owns is (one inside it, or one whose `form` attribute names it), a `fieldset` when a field in it is. `pattern` is read as JavaScript's v flag reads it, lookarounds, backreferences, `\p{…}` and class set operations with it, and one Chrome refuses constrains nothing; an email typed or given in the `value` attribute has its domain turned to punycode first ([decision 0159](../99-decisions/0159-a-pattern-is-read-as-javascript-and-a-form-is-submitted-by-its-button.md)). `:user-valid` and `:user-invalid` wait for the player to change the field (its `Changed`, `Submitted`) or to submit its form. `doc.Valid(n)` answers the same in Go (decision [0124](../99-decisions/0124-a-fields-validity-is-a-state-ui-keeps.md)) |
| `:in-range`, `:out-of-range` | a number input against its `min` and `max`: an empty or unreadable one is in range, one with a value and neither limit neither; a range input is always in range |
| `:required`, `:optional` | the `required` attribute on a `select`, a `textarea` or an input asked for a value (not `hidden`, `range`, `color` or a button); `:optional` is every other `input`, `select`, `textarea` and `button`. An element given a [behaviour](12-behaviours.md) counts as the tag that has it |
| `:placeholder-shown` | an empty text, search, email, url, tel, password or number input, or `textarea`, with a `placeholder` attribute, even an empty one |
| `:indeterminate`, `:default` | a checkbox `doc.SetIndeterminate(n, true)` set so until it is clicked or checked (`:checked` leaves it out meanwhile, ticked or not), a radio of a group none of which is checked, a `progress` (or an element given `ui.ShowProgress()`) without a value; `:default` a checkbox or radio with the `checked` attribute, an `option` with `selected`, its form's first submit button |
| `:dir(ltr)`, `:dir(rtl)` | the `dir` attribute of the element or of the nearest one above it with `ltr`, `rtl` or `auto`; `auto` (and a `bdi` without one) takes the direction of the first letter of its text that has one, an input's of its value (or of an element given text to edit), leaving out a `bdi` and the elements with their own `dir`; ltr without one |
| `:autofill`, `:-webkit-autofill` | nothing: ui fills no field itself |
| `:fullscreen`, `:picture-in-picture`, `:xr-overlay` | nothing: ui shows no element that way (a window that fills the screen is no element, in Chrome either) |
| `:playing`, `:paused`, `:muted`, `:volume-locked`, `:seeking`, `:buffering`, `:stalled`, `:current`, `:past`, `:future` | nothing: ui plays no media |
| `:active-view-transition`, `:active-view-transition-type()`, `:target-current`, `:target-before`, `:target-after`, `:interest-source`, `:interest-target` | nothing: ui has no view transitions, scroll markers or interest |
| `:defined` | every element, but one of HTML named with a dash (`x-menu`), as a web page names its own: that one once the program says that it is built, with `dom.MarkDefined(n)` |
| `:focus-within` | the focused element and its ancestors; an iframe holding its Document's focus holds the page's, so the elements round it match too |
| `:target` | the element `doc.SetTarget(n)` made the Document's target, as a browser does the one a fragment names; `ScrollToStart` scrolls to it |
| `:read-write`, `:read-only` | a text field (an `input` typed in, a `textarea`, an element given `ui.EditLine()` or `ui.EditText()`) neither `readonly` nor disabled, or an element a `contenteditable` on it or above it makes editable; `:read-only` is every other element |
| `:lang(en)` | the `lang` attribute of the element or of the nearest one above it, else the Document's language (`ui.Language(tag)`, `doc.SetLanguage`, a page's Content-Language): that range or it followed by a hyphen, whatever the case. As in Chrome, one identifier only, no list and no string, both tags well formed, and a `*` matches nothing |
| `:first-child`, `:last-child`, `:only-child`, `:nth-child()`, `:nth-last-child()`, `:first-of-type`, `:last-of-type`, `:only-of-type`, `:nth-of-type()`, `:nth-last-of-type()`, `:root`, `:empty` | structure; `:empty` is an element with no element in it and no text but empty text (a space is text, as in Chrome); `:root` is the root of a page, and not the top of a tree that stands in none |
| `:nth-child(2 of .done)`, `:nth-last-child(odd of :not([hidden]))` | the same counted among the siblings that match a list of selectors after `of`, which the element must match too: `tr:nth-child(even of :not([hidden]))` stripes the rows shown. It weighs as a class and its heaviest selector. A class, an id, an attribute or a state that changes on a sibling counts them again |
| `:not()`, `:is()`, `:where()` | a list of selectors: `:is()` and `:not()` weigh as their most specific one, `:where()` nothing; a selector `:is()` or `:where()` cannot read is left out of its list, as in Chrome |
| `:has()` | relative selectors from the element: `.card:has(img)`, `li:has(> a)`, `h2:has(+ p)`, `:has(~ .x)`, weighing as their most specific one. As in Chrome, a `:has()` in another, a pseudo-element or an empty one drops the rule; a change below or after an element restyles it where its `:has()` reads what changed (decision [0113](../99-decisions/0113-has-flags-its-anchors-before-the-cascade.md)), and a `:has()` above the subject (`.card:has(:hover) .label`) restyles its subjects alone, not the whole subtree (decision [0290](../99-decisions/0290-a-has-above-the-subject-restyles-its-subjects.md)) |
| `&`, `:scope` | in a nested rule, the rule it stands in, weighing as `:is()` of its list ([nesting](#nesting-and-scope)); `:scope` is an `@scope`'s root, weighing as a class, and the root element elsewhere, as `&` outside any rule |
| `:link`, `:any-link`, `:visited` | an `a` or an `area` with an `href`, as in a browser, and no other element that has one; nothing is visited, ui keeping no history, so a `:visited` rule is kept and matches nothing |
| `::before`, `::after`, `::marker`, `::first-line`, `::first-letter`, `::placeholder`, `::selection`, `::backdrop` | pseudo-elements, last in their selector: `li:nth-child(2)::before`, `a:hover::after` ([below](#pseudo-elements)) |

## Values

| Value | What it is |
|---|---|
| `px` (a point), `%`, `em`, `rem`, `fr`, and the absolute `pt`, `pc`, `in`, `cm`, `mm`, `Q` at 96 `px` an inch | units |
| `ex`, `ch`, `cap`, `ic`, `lh`, and the root's `rex`, `rch`, `rcap`, `ric`, `rlh` | the element's font: its x-height, the advance of its `0`, the height of its capitals, the advance of its `水`, its line height; half an em, half an em, the ascent and an em where the face says nothing, as Chrome. In `font-size` they read the parent's font, and `lh` in `line-height` the parent's line. A font that lands styles again the lengths written in them |
| `vw`, `vh`, `vmin`, `vmax`, `vi`, `vb`, and each with `s`, `l` or `d` before it (`dvh`, `svw`…) | hundredths of the Document's viewport, an iframe's being its own box, less the bars the root always shows (`overflow: scroll` on it, not `auto` nor `body`'s), which the root's own lengths and `@media` count in, as Chrome's; the small, large and dynamic viewports are the one there is; `vi` goes along the lines of the element's own `writing-mode` and `vb` across them. A viewport that changes styles again the lengths written in them, and nothing where none is |
| `cqw`, `cqh`, `cqi`, `cqb`, `cqmin`, `cqmax` | hundredths of the nearest [container](#container-queries)'s content box on their axis, the small viewport's where there is none |
| `auto`, `min-content`, `max-content`, `fit-content`, `minmax()`, `repeat()`, `calc()`, `var()` | sizes and functions |
| `inherit`, `initial`, `unset`, `revert`, `revert-layer` | on any property: `revert` rolls an author's declaration back to the user-agent sheet's, the property unset where that sheet has none; `revert-layer` back to the cascade of the layers under its own, as `revert` from the first; both the same through a `var()`, and `unset` in a keyframe |
| `all: unset` and the other keywords above | every property at once but `direction`, `unicode-bidi` and the custom ones, in its place: what a rule declares after it wins over it, as in Chrome |
| `env()` | `titlebar-area-x`, `-y`, `-width`, `-height`: the part of the title bar a window with `platform.OwnTitleBar()` leaves its Document between the system's buttons (`win.TitleBarArea()`), undefined elsewhere, as in Chrome without the window controls overlay; `safe-area-inset-top`, `-right`, `-bottom`, `-left`: what a phone covers of the window's edges (`win.SafeArea()`), `0px` on a desktop and in an iframe; `keyboard-inset-height`: the height of the keyboard on a phone's screen, the home bar's included, `0px` while it is put away and on a desktop, the other `keyboard-inset-*` always `0px`; an undefined name takes its fallback, else the declaration is invalid at computed-value time, as `var()` ([decision 0142](../99-decisions/0142-the-pointer-and-the-keys-reach-callbacks-as-a-pages-dom-events.md)) |
| `@property --name { syntax: "<length>"; inherits: false; initial-value: 0px; }`, and `css.RegisterProperty(doc, css.PropertyDefinition{…})` as a page's `CSS.registerProperty` | a registered custom property: its value computes as its syntax's type (`<length>`, `<number>`, `<percentage>`, `<length-percentage>`, `<color>`, `<integer>`, `<angle>`, `<time>`, `<resolution>`, `<image>`, `<url>`, `<string>`, `<custom-ident>`, `<transform-function>`, `<transform-list>`, keywords, alternatives of them, `+` and `#` lists, or `*`) and is written back as Chrome's getComputedStyle writes it (`calc(1em + 2px)` is `22px`, `0.25turn` is `90deg`); a value its syntax refuses is unset, it inherits only where it says so, and its initial value stands where nothing sets it. A rule without a syntax, `inherits` or a valid initial value is dropped with a warning, of the rules of one name the last in the strongest [layer](#browser-sheets) wins, and a Go registration wins over every rule ([decision 0174](../99-decisions/0174-registered-custom-properties-and-the-functions-a-cascade-substitutes.md)). One holding a unit of the font (`em`, `ex`, `ch`, `cap`, `ic`, `lh`, the root's units on the root) that `font-size` reads, or `lh` that `line-height` reads, makes a cycle, as `var()`s reading each other do: the longhand is unset, a registered property in the cycle inherits or takes its initial value as it says, and an unregistered one, as one whose `var()` has nothing and no fallback, is invalid, so a `var()` of it takes its fallback ([decision 0208](../99-decisions/0208-custom-properties-in-a-cycle-compute-as-invalid-as-chromes-cascade-finds-them.md)) |
| `if(style(--n: 3): a; media(width > 600px): b; supports(display: grid): c; else: d)` | the value of the first branch whose condition holds, nothing when none does; conditions join with `and`, `or` and `not`, inside `style()` too. `style()` reads the element's own custom property, as its registration computes it |
| `attr(data-x type(<length>), fallback)`, `attr(data-x px)`, `attr(data-x)` | the attribute in any property: parsed as the syntax `type()` names, as a number in a unit or `%`, or as a string; else the fallback, and the declaration is unset without one. Under a `type()` the functions in the attribute's own value (`data-x="var(--gap)"`) are replaced too; an attribute in a cycle takes the fallback. In `content`, `attr(name)` alone reads the attribute as before |
| `@function --name(--a <length>, --b: 1px) returns <length> { --local: …; result: …; }` | a custom function, called as `--name(1em)` (an argument holding commas in `{ }`): its parameters, typed or not, with defaults, its local custom properties and its `result`, under the `@media` and `@supports` rules in its body; inside, `var()` reads the parameters and locals of the calls under way, then the element's. A default reads the parameters before it; an argument that is invalid or of another type leaves the default. `initial` on a local gives the parameter's own value, `inherit` the caller's; the other keywords leave it without a value. A function that calls itself, or whose result its `returns` type refuses, leaves the declaration unset. Of the functions of one name the last in the strongest [layer](#browser-sheets) wins |
| `sibling-index()`, `sibling-count()` | the element's place among its parent's elements, from 1, and how many they are, in any math (`z-index: sibling-index()`, `transition-delay: calc(sibling-index() * 50ms)`), read again as elements come and go; a custom property keeps them as written, as Chrome |
| `progress(value, start, end)`, `random(min, max)`, `random(min, max, step)`, `random(--key element-scoped property-scoped, …)`, `random(fixed 0.5, …)` | where value stands from start to end, a number from 0 to 1; a random value from min to max (min where max is below it), in steps from min when given, one per element, property and place in the value unless its key shares it, as Chrome: a `--name` alone across the document, `element-scoped` across the element's properties, `property-scoped` across the elements of a property, `property-index-scoped` (or a `ua-` name) across those of one place in it; kept as the element is styled again; `fixed` picks it; read back with the key Chrome writes (`random(element-scoped ua-width-1, …)`), and, left for a percentage, as `random(fixed n, …)` |
| `calc-size(auto, size * 0.5 + 10px)` | in `width`, `height`, their min and max, `block-size`, `inline-size` and `flex-basis` (which alone takes `content` as a basis), the size a keyword (`auto`, `min-content`, `max-content`, `fit-content`, `stretch`), a length-percentage or another `calc-size()` gives, worked on by a calculation where `size` stands for it, kept whole where it is no line through `size` (`min(size, 100px)`); `any` takes the calculation alone. Every box lays it out from the size its basis gives it, in the box its `box-sizing` names, as Chrome, but a table cell's height, which Chrome lays out as its keyword ([decision 0269](../99-decisions/0269-calc-size-is-worked-in-every-place-a-size-is-chosen.md)) |
| `min()`, `max()`, `clamp()` | the least, the greatest, a value between two (`none` for no bound), of lengths and percentages, of angles or of numbers, in each other and in `calc()`; over a percentage they are worked out by layout against what the percentage is of, as `width: min(100%, 500px)`, in a `line-height`, a `word-spacing`, a `vertical-align` and a gradient's stop too ([decision 0123](../99-decisions/0123-math-functions-over-percentages-are-a-program-layout-runs.md)) |
| `round()` (`nearest`, `up`, `down`, `to-zero`), `mod()`, `rem()`, `abs()`, `sign()`, `hypot()` | stepped and signed values, over percentages too: `width: round(50%, 8px)`, `calc(10px * sign(50% - 100px))` |
| `sin()`, `cos()`, `tan()`, `asin()`, `acos()`, `atan()`, `atan2()`, `pow()`, `sqrt()`, `exp()`, `log()`, and `e`, `pi`, `infinity`, `-infinity`, `NaN` | numbers and angles, as `rotate(atan2(1em, 20px))`; units multiply and divide as Chrome's (`calc(1em / 10px)` is a number), a declaration whose math ends in a type its property doesn't take is dropped with a warning; NaN at the top is 0, an infinity the longest length |
| times in math (`transition: opacity calc(1s + 100ms)`, `animation-delay: max(2s, 300ms * 10)`) | worked out in seconds; a negative duration is 0, as Chrome clamps it. In a `line-height`, a percentage inside `sign()` is of the font size, as the rest are, as Chrome reads it from 159 on ([decision 0279](../99-decisions/0279-chrome-159s-computed-values-are-followed-where-they-follow-the-spec.md)) |
| hex, named colours, `transparent`, `currentColor`, `rgb()`, `hsl()`, `hwb()`, `lab()`, `lch()`, `oklab()`, `oklch()`, `color()` (`srgb`, `srgb-linear`, `display-p3`, `a98-rgb`, `prophoto-rgb`, `rec2020`, `xyz`, `xyz-d50`, `xyz-d65`) | colours, their channels numbers, percentages, `none` or math (`rgb(calc(255 / 2) 0 0)`); `rgb()` and `hsl()` take the legacy commas too. Whatever the space, a colour is drawn in sRGB, clipped to it as Chrome clips ([decision 0139](../99-decisions/0139-colours-in-any-space-are-worked-out-in-srgb-as-the-cascade-reads-them.md)) |
| `rgb(from <colour> r g b / alpha)` and the other functions' (`hsl(from teal calc(h + 120) s l)`, `color(from red srgb r g b)`) | a relative colour: each channel's name is the origin's channel in the function's space, a number, in math too |
| `color-mix(in <space> [shorter, longer, increasing or decreasing hue], <colour> [<%>], <colour> [<%>])` | the two mixed in any space above, premultiplied, a missing channel taking the other's; percentages under 100% in all fade the mix. `currentColor` in a mix or an origin is the element's colour |
| `linear-gradient(<angle> or to <side or corner>, <colour> [<length or %> [<length or %>]], …)` | in `background-image` or `background`: two stops or more, two positions on one stop a hard edge; `deg`, `rad`, `grad` or `turn`; `to` a corner follows the box's shape; colours blend in encoded sRGB, as Chrome's; a transition hint between two stops bends their blend, halfway where it stands; a colour interpolation method (`in lab`, `in hsl longer hue`, before or after the direction) is drawn, colours given without one in a non-legacy syntax mixing in Oklab, as CSS says |
| `radial-gradient([circle or ellipse] [closest-side, closest-corner, farthest-side or farthest-corner, or one or two sizes] [at <position>], <colour> [<length or %>], …)` | an ellipse to the farthest corner from the middle by default; length stops measure along the horizontal radius; an explicit size, one length a circle's radius, two an ellipse's, each a length or a percentage of the box's side |
| `conic-gradient([from <angle>] [at <position>], <colour> [<angle or %> [<angle or %>]], …)` | stops at angles or percentages of a turn, two positions a hard stop: a cooldown sweep is `conic-gradient(transparent 0 70%, rgba(0,0,0,.72) 70% 100%)` |
| | all three blend in encoded sRGB as Chrome's and are cut to the box, rounded or not |
| `repeating-linear-gradient()`, `repeating-radial-gradient()`, `repeating-conic-gradient()` | the same, their stops repeated along the line past the last and before the first; the seam between a period's last colour and the next's first is a hard edge, as Chrome's; stops all at one place fill with the last one's colour, as Chrome does (the specification says their mean) |
| `image-set(<image or "address"> [<resolution>] [type("image/…")], …)` | wherever an image goes: of the pictures of a type the program reads, the one of the least resolution that covers the screen's, else of the greatest; `x`, `dppx`, `dpi`, `dpcm` or math, `1x` where none is written. A picture of `2x` is drawn at half its pixels, and only the picture chosen is fetched. `-webkit-image-set()` is read as it |
| `filter(<image or "address">, <filter functions>)` | in `background-image` and `background` alone: the picture shown through the functions of the `filter` property but `url()`, as `filter(url(hero.png), grayscale(1))`, the element and its other backgrounds left as they are. The filters work on the picture at the size it is drawn, their lengths unscaled, and what they draw past it is cut. The specification has it; Chrome doesn't |

## Properties

### Layout properties

- `display` (block, inline, inline-block, flex, inline-flex, grid, flow-root, table, inline-table, table-row-group, table-header-group, table-footer-group, table-row, table-cell, table-column, table-column-group, table-caption, none, contents, and `-webkit-box` and `-webkit-inline-box`, [below](#clamping-lines))
- `position` (static, relative, absolute, fixed, sticky)
- `will-change`: names of properties by commas, or `auto`. As in Chrome it is more than a hint: an element that names `transform`, `perspective`, `filter`, `contain` and their like holds its fixed and absolute boxes, one that names `position` its absolute ones, and one that names any of these, `opacity`, `clip-path`, `mask`, `mix-blend-mode` or `isolation` stacks on its own, whatever the value of the property now. An animation or a transition of `transform`, `translate`, `rotate` or `scale` does as naming it would until it ends, in its delay too, and one of `filter` or `backdrop-filter` while it shows a filter
- `float` (left, right, inline-start, inline-end, none)
- `clear` (left, right, both, inline-start, inline-end, none)
- `top` `right` `bottom` `left` `inset`
- the logical names of the sides and sizes ([below](#logical-properties))
- `z-index`
- `box-sizing` (border-box by default; content-box under [browser sheets](#browser-sheets))
- `container-type`
- `container-name` and `container` ([below](#container-queries))
- `anchor-name`
- `anchor-scope`
- `position-anchor`
- `position-area`
- `position-try-fallbacks`
- `position-try-order`
- `position-try`
- `position-visibility`
- `anchor()` and `anchor-size()` ([below](#anchor-positioning))
- `width` `height` and their `min-` `max-` (lengths, percentages, `auto`, `none`, `min-content`, `max-content`, `fit-content`, and `stretch` for a width or a height, [below](#clamping-lines))
- `aspect-ratio`
- `margin`
- `padding`
- `overflow` (visible, hidden, clip, auto, scroll) and its axes (clipping on both with a `border-radius` clips to the rounded inner border, the padding box's curve, and a pointer in a cut corner reaches what's under it; nested rounded clips round only the innermost, [decision 0058](../99-decisions/0058-rounded-clips-through-a-per-batch-rounded-rect.md); under a rotation or a skew the clip, its curve, and the backgrounds, gradients and pictures cut to the box turn with it, [decision 0216](../99-decisions/0216-a-clip-under-a-rotation-or-a-skew-cuts-in-its-own-space.md))
- `visibility`
- `order`

### Column properties

- `column-count`
- `column-width`
- `columns`, a `column-height` after a slash (`10px 2 / 100px`), resetting `column-wrap`
- `column-height` (interpolated as a length) and `column-wrap` (CSS Multi-column 2), read and computed but not laid out yet
- `corner-shape`, its corners (`corner-top-left-shape`…, the logical `corner-start-start-shape`…) and the shorthands of two corners (`corner-top-shape`…, `corner-block-start-shape`…): a keyword or `superellipse()`, computed as `superellipse(K)` and interpolated by the half corners as Chrome does, but not drawn yet
- the corner shorthands `corner`, a corner's (`corner-top-left`…) and a side's (`corner-top`…, `corner-block-start`…): its corners' shapes and radii in either order (`bevel 10px 20px / 5px`)
- `border-shape` (CSS Borders 4): `none`, or a basic shape and its box, then an inner one (`circle(40px) half-border-box circle(30px)`), computed without the boxes a shape takes when none is written and interpolated shape by shape as `clip-path`, but not drawn yet
- `column-gap` (normal is 1em)
- `column-rule` and its `-width` `-style` `-color`
- `row-rule` and its `-width` `-style` `-color`, read and computed but not drawn
- `rule`, `rule-width`, `rule-style`, `rule-color`: the column and the row rules at once
- `column-rule-break`, `row-rule-break`, `rule-break`, `column-rule-visibility-items`, `row-rule-visibility-items`, `rule-visibility-items` and `rule-overlap`, read and computed but not drawn
- the rules' insets, read and computed but not drawn: `column-rule-inset-cap-start`, `-cap-end`, `-junction-start` and `-junction-end` and the `row-rule-` ones, each a length, a percentage or `overlap-join`; `column-rule-inset` sets the caps, then the junctions after a slash (`10px 20px / 4px`), `-cap`, `-junction`, `-start` and `-end` part of them, and `rule-inset…` the column and the row rules' at once
- `column-fill` (balance, auto)
- `column-span` (none, all)
- `break-inside` (auto, avoid; `page-break-inside` is read as it)
- `break-before` `break-after` (auto, avoid, column)
- `orphans`
- `widows`

### Flex and grid properties

- `flex` and its parts
- `flex-wrap: balance` (alone or with `wrap-reverse`: lines as long as each other) and `flex-line-count` (the fewest lines it balances across, and the room each has across, [decision 0228](../99-decisions/0228-flex-lines-balance-by-least-squares-as-chrome-sizes-them.md))
- `gap` `row-gap` `column-gap`
- `align-*`
- `justify-*`
- `place-*` (with `first baseline` and `last baseline`: a flex line or grid row aligns its items on their first baselines at its start and on their last at its end, a column on baselines made up from their left border edges or an orthogonal item's own; `safe` puts what overflows at the start, as a block's `align-content` does unless `unsafe`, [decision 0209](../99-decisions/0209-last-baselines-and-safe-alignment-share-groups-as-chromes.md))
- `grid-template-columns` `-rows` `-areas`; a `repeat(auto-fill, …)` or `repeat(auto-fit, …)` of intrinsic tracks (`auto`, `min-content`, `fit-content()`) is read, but laid out with no explicit grid, as one of tracks it cannot count
- A flex row measured for its content, or in a room too narrow for it, is as wide as its items ask, though they may shrink further in it: an item of `width: 60px` asks for 60. A picture whose `width` or `max-width` is a percentage asks for none, so an icon of `width: 100%` in an `inline-flex` box fits the room, as in Chrome.
- A grid measured for its content, as one in another grid, a flex container or a `min-content` box is, is as narrow as its items may be: an `auto` or `fr` column takes an item's own smallest size, by its `min-width` or its `overflow`, and nothing of one that spans several columns, one of them `fr`. That is Chrome's way. The spec's text takes the item's min-content contribution there, which makes the grid as wide as its widest content, and WPT's `grid-flex-spanning-items-001` follows the text
- Rows of `fr` in a grid with no height of its own take what their items ask, and then share out the height that gives, held between `min-height` and `max-height`. So `grid-template-rows: 0.5fr` is half as high as its grid. A `min-height` of `min-content` on an item asks its row for nothing, as in Chrome.
- the `grid-template` shorthand and `grid` (a template, `rows / auto-flow [dense] columns-sizes` or `auto-flow [dense] row-sizes / columns`, resetting the implicit tracks and the flow but not the gaps, as Chrome)
- `subgrid` for either template with the names of its lines (`subgrid [a] repeat(2, [b]) repeat(auto-fill, [c])`: its tracks are those it spans of its grid, its items size them with its margin, border and padding at its edges and half what its own gap differs from the grid's beside a gutter, it inherits the grid's names of those lines, and it is stretched over them, [decision 0125](../99-decisions/0125-a-subgrids-items-size-its-grids-tracks-hoisted-to-its-lines.md); one of another direction or writing mode takes the grid's tracks that run along its own axis, from the other end where they run the other way, so a `vertical-rl` subgrid's rows are its grid's columns, [decision 0215](../99-decisions/0215-a-subgrids-axes-are-its-grids-by-their-frames.md); its items aligned on their baseline align with the grid's in the rows they share), with names of lines in brackets (`[full-start] 1fr [content-start]`, in `repeat()` too)
- `grid-column` `grid-row` and their `-start` `-end`
- `grid-lanes-direction`, `grid-lanes-pack` and `fit-tolerance` (CSS Grid 3's lanes), read, computed and `fit-tolerance` interpolated as a length, but no container is laid out in lanes yet
- `grid-area` (an area's name, or its four lines)
- a line by number, by name (an area's `-start` or `-end` line, or the first of that name), by `name n` and by `span name n`, a name no line has standing for the lines after the grid, as in Chrome
- `grid-auto-*`

### Text properties

- `font-family` `font-size` `font-weight` `font-style` `font-stretch` `font-synthesis` (and its longhands `font-synthesis-weight`, `-style`, `-small-caps`, `-position`) `font-variation-settings` `font-palette` and the `font` shorthand
- `line-height`
- `letter-spacing` (a length or a percentage of the font size, after each grapheme cluster, but none in a run of a cursive script, Arabic, Syriac, Mongolian, N'Ko, Mandaic, Phags-pa or Hanifi Rohingya, whose letters, digits and punctuation stay joined and only spaces are spaced, as Chrome, [decision 0225](../99-decisions/0225-letter-spacing-leaves-cursive-scripts-unspaced-and-old-arabic-faces-join.md))
- `font-variant` and its longhands `-caps`
- `-ligatures`
- `-numeric`
- `-east-asian`
- `-alternates`
- `-position`
- `font-feature-settings` and `font-kerning` (each kept as Chrome writes it back, and the text shaped with the face's OpenType features they ask for, [below](#opentype-features))
- `word-spacing` (a length or a percentage of the font size, after each space and no-break space but a space an element keeps first in a block that collapses its own, as Chrome)
- `text-align`
- `text-indent`
- `direction` and `unicode-bidi` ([below](#right-to-left))
- `writing-mode`
- `text-orientation` and `text-combine-upright` ([below](#writing-modes))
- `text-transform`, by the rules of the text's language (its `lang`) for Turkish, Azeri, Lithuanian and Greek: `istanbul` in Turkish is `İSTANBUL`, and Greek capitals drop their accents (in text fields too: drawn cased, the value kept as typed, the caret and selection following what's drawn)
- small capitals (in text fields, a select's list and a broken picture's alt text too)
- `white-space` (a tab it keeps goes to the next stop, `tab-size` spaces of the font apart or a length, measured from the line's start before its indent; under `pre` spaces and tabs do not hang: they wrap as a word does where they do not fit; and a carriage return takes no room and breaks no line, nor does a form feed, which is a character as any other where spaces collapse; under `break-spaces` the spaces and tabs take room at a line's end too, a line may break after any of them but not before the first after a word, unless `overflow-wrap` or `word-break: break-word` lets words break and it does not fit, and `justify` widens those between words alone, [decision 0178](../99-decisions/0178-spaces-break-spaces-keeps-are-units-of-a-line-and-break-all-reads-letters-as-ideographs.md)) and its longhands `white-space-collapse` (`collapse`, `preserve`, `preserve-breaks`, `break-spaces`) and `text-wrap-mode` (`wrap`, `nowrap`)
- `text-align: justify` shares a line's room out at its spaces and beside ideographs, kana, their punctuation, emoji and boxes in the line, once between two of them, and not in Hangul, as in Chrome. `text-justify: inter-word` keeps it to the spaces, `none` shares none.
- An ideographic space (U+3000) never collapses. A line may break after it, and at a line's end it hangs, with the spaces between it and another; `break-spaces` has it take room there, and `pre` keeps it on its line. It counts in a box's `max-content` width, and `justify` widens it, as in Chrome.
- `text-wrap` and `text-wrap-style` ([below](#balanced-and-pretty-lines))
- `ruby-align` (`space-around`, `space-between`, `center`, `start`): how a ruby's base or annotation stands in a column wider than it. The two `space-` values share the room out at the places `text-align: justify` takes, beside ideographs and at spaces, and centre a text that has none. Under `space-around`, the initial value, an annotation keeps at most its font size at each end, a base in a block of `text-align: justify` starts flush, and an `rt` whose `text-align` is neither `start` nor `justify` keeps to it, as in Chrome.
- `hyphens` and `hyphenate-character` (a soft hyphen takes no room and shows nothing, but where its line breaks, which then ends in the hyphen; `none` breaks at none)
- `text-box`
- `text-box-trim` and `text-box-edge` ([below](#trimming-the-text-box))
- `margin-trim` ([below](#trimming-the-margins-at-a-blocks-edges))
- `tab-size`
- `text-overflow`
- `line-clamp` and `-webkit-line-clamp` ([below](#clamping-lines))
- `overflow-wrap`
- `word-break` (`break-all` breaks between letters to fill each line, and beside punctuation where UAX #14 would beside ideographs, between two elements by the text before them, `keep-all` keeps words of ideographs whole, `break-word` as `overflow-wrap: anywhere`)
- `line-break` ([below](#line-breaking-rules))
- `text-spacing-trim` and `text-autospace` ([below](#spacing-chinese-and-japanese))
- `text-shadow`
- `text-decoration` and its `-line` `-style` `-color` `-thickness`
- `text-decoration-skip-ink`
- `text-underline-offset` and `text-underline-position` (below)
- `vertical-align` (every value, below)
- `color`
- `list-style-type`
- `list-style-image` and `list-style-position` ([lists](#lists-and-counter-styles))
- `-webkit-text-fill-color` (the glyphs' fill, and a `currentColor` decoration's colour, as Chrome; `transparent` with a stroke for outlined text)
- `fill`, `stroke`, `fill-opacity`, `stroke-opacity`, `stroke-width`, `stroke-linecap`, `stroke-linejoin`, `stroke-miterlimit`, `stroke-dasharray`, `stroke-dashoffset`, `fill-rule`, `clip-rule`, `paint-order` and `text-anchor`, inherited: what an [`svg`](02-elements/85-svg.md) hands to its shapes. The attributes of the same names on the `svg` count under every rule, and so do those of a [shape](02-elements/85-svg.md#shapes) in it. `fill` and `stroke` take `none`, a colour, `currentcolor`, and `url(#id)` with what stands in for it
- `-webkit-text-stroke` and its `-width` and `-color` (each glyph's outline over its fill, half outside and half inside, mitred, shaped glyphs and variable instances alike; `thin`, `medium` and `thick` 1, 3 and 5 pixels wide as Chrome draws them, decision [0151](../99-decisions/0151-stroked-text-is-a-font-of-its-own-glyphs-outlines.md))
- `-webkit-font-smoothing: none` (glyphs unsmoothed on the pixel grid, for pixel fonts) and `antialiased` (glyphs at their exact coverage, without the stem darkening of the default: thinner, and a square glyph on whole pixels is those pixels alone, as in Chrome on macOS)
- `text-rendering` (`optimizeSpeed` turns off the common ligatures and contextual alternates `font-variant-ligatures` doesn't name, as Chrome; the others draw as `auto`)

### Look properties

- `background-color` `-image` `-repeat` (repeat, no-repeat, repeat-x, repeat-y, space, round, or one of repeat, no-repeat, space and round for each axis) `-attachment` (scroll, fixed, local) `-origin` `-clip` (border-box, padding-box, content-box, text) `-size` (lengths, percentages, auto, cover, contain) `-position`
- `border` and its parts (solid, dashed, dotted, double, inset, outset, groove, ridge; sides of other colours meet on a smoothed diagonal, decision [0132](../99-decisions/0132-border-sides-are-mitered-pieces-smoothed-by-their-own-geometry.md); round corners in every style, width and colour, dashes and dots laid round them, decision [0149](../99-decisions/0149-rounded-sides-are-bands-of-the-ring-cut-to-their-side-as-chrome-paints-them.md))
- `border-radius`
- `border-image` (nine-patches; a gradient as the source is drawn at the border image area's size, then cut as a picture)
- `border-image-repeat` and `border-image-width`
- `box-shadow`
- `outline` (every border style, round corners too, and `auto`, Chrome's focus ring: a stroke two thirds of its width over a white one a third wide)
- `opacity` (on an inline element, the blocks it holds fade with it, as Chrome's)
- `perspective` and `perspective-origin`, and `transform-origin`'s z: computed, animated and read back as Chrome's, a laid out element's origins in pixels of its border box, drawing nothing. A perspective other than none has the element hold its fixed and absolute boxes and stack on its own, but for an inline one ([decision 0267](../99-decisions/0267-3d-transform-values-are-kept-and-drawn-flattened.md))
- `transform` `transform-origin` (2D and 3D functions; a 3D one is drawn flattened, the box as seen along z without perspective, and `perspective()` as nothing, [decision 0267](../99-decisions/0267-3d-transform-values-are-kept-and-drawn-flattened.md)). As in Chrome, a box that is scaled, turned or skewed is put on a whole pixel of the screen first; one that is only moved keeps its part of a pixel, unless its `will-change` names `transform`, `scale`, `rotate`, `perspective` or `transform-style`. In it, borders, backgrounds and baselines lie on the pixels of its own space, before the transform.
- `translate`, `rotate` and `scale` (applied in that order, then `transform`, about `transform-origin`; a z and an axis other than z are kept and drawn flattened, the box as seen along z without perspective, [decision 0267](../99-decisions/0267-3d-transform-values-are-kept-and-drawn-flattened.md); each grows its scroller's scrollable overflow and is hit where it is drawn, by the whole pixel under the pointer as every box is, decision [0326](../99-decisions/0326-the-pointer-hits-by-a-whole-css-pixel-everywhere.md), decision [0214](../99-decisions/0214-translate-rotate-and-scale-are-their-own-values-before-transform.md); any of the four makes its element the containing block of its fixed and absolute descendants, and turns the overflow it adds to a vertical scroller, a line or the viewport, decision [0219](../99-decisions/0219-a-transform-holds-fixed-boxes-and-a-point-hits-through-it-as-its-pixel-square.md); turned or skewed, a picture's, a border's and a border-image's edges are anti-aliased as Chrome's, decision [0220](../99-decisions/0220-a-turned-pictures-and-borders-edges-are-covered-by-their-distance.md))
- `filter` (`blur()`, `brightness()`, `contrast()`, `grayscale()`, `hue-rotate()`, `invert()`, `opacity()`, `saturate()`, `sepia()`, `drop-shadow()`, in any list: the element and its content filtered as one picture, a stacking context holding its absolute and fixed descendants, decision 0118; and `url(#id)`, a `filter` element inside an `svg` element of the Document (`html.Svg`, with `ui/svg` imported), its primitives run on the GPU over the element's picture, before or after functions in the same list, a list naming no such element left out as Chrome leaves it, a `url()` to another file refused as ui fetches none, decision [0165](../99-decisions/0165-a-filter-element-runs-on-the-gpu-over-an-elements-picture-and-a-drop-cap-is-a-trimmed-float.md))
- `backdrop-filter` (the same functions and `url(#id)` on what lies behind the element in its rounded border box, up to its backdrop root)
- `mix-blend-mode` and `background-blend-mode` (`normal`, `multiply`, `screen`, `overlay`, `darken`, `lighten`, `color-dodge`, `color-burn`, `hard-light`, `soft-light`, `difference`, `exclusion`, `hue`, `saturation`, `color`, `luminosity`; `mix-blend-mode` also `plus-lighter`, the element's colours and alpha added to its backdrop's up to white, as Chrome adds them)
- `isolation` (decision 0130)
- `box-decoration-break` (slice, clone; a box cut by columns is drawn as slice whatever it says: [What is missing](10-missing.md#backgrounds-and-borders))
- `clip-path` (basic shapes and reference boxes, below)
- `offset-path`, `offset-distance`, `offset-position`, `offset-anchor` and `offset-rotate` (a `ray()`, a basic shape, a box or a `path()`, positions and angles; computed and animated as Chrome's, two `path()`s of the same commands number by number, but the box is not yet moved along its path: [What is missing](10-missing.md#clips-masks-and-transforms))
- `shape-outside`, `shape-margin` and `shape-image-threshold` (a basic shape and a box, `margin-box` by default, or an image; computed and animated as Chrome's, but lines still go round a float's margin box: [What is missing](10-missing.md#line-boxes-and-boxes-of-text))
- `clip` (`rect()` of four lengths or `auto`s, by commas or by spaces, on an absolutely or fixed positioned box: it and all it holds, its fixed boxes too, are drawn and hit only inside, `auto` the border box's edge; [decision 0246](../99-decisions/0246-clip-cuts-a-positioned-box-to-its-rect-as-an-overflow-clip-its-fixed-boxes-keep.md))
- `transition` (every property that interpolates, below)
- `animation` and `@keyframes` (below)
- `cursor`
- `pointer-events` (auto, none: the pointer passes through, inherited)
- `app-region` (drag, no-drag, none, which set computes no-drag as in Chrome; inherited: a left press in a drag region moves the system's window and a double press is a double click on its title bar, for a header in a window with `platform.OwnTitleBar()`; what clicks is never part of the region)
- `image-rendering` (pixelated)
- `image-orientation` (from-image, the default: a picture turned upright by its EXIF orientation; none)
- `object-fit` `object-position` `object-view-box`
- `accent-color`
- `caret-color`
- `scrollbar-width`
- `appearance`
- `resize`

### Table properties

- `border-spacing`
- `border-collapse` (separate, collapse; inherited)
- `caption-side` (top, bottom; inherited)
- `table-layout` (auto, fixed)
- `empty-cells` (show, hide; inherited)

### Selection properties

- `user-select` (auto, text, none, all; inherited)
- `::selection` ([below](#selecting-text))


## Tables

A table is what its `display` says, not its element (decision 0105): `table`, `tr`, `td` and the others only start with theirs, from ui's own sheet, and any element is a table, a row, a cell, a column or a caption by saying so.

- What misses round a part is made as CSS 2.1 §17.2.1 says and Chrome does: cells with no row get an anonymous one, rows with no table an anonymous table, and what stands in a row without being a cell goes in an anonymous cell; white space alone between parts makes nothing.
- Parts whose parent is an inline element stand in an anonymous inline table on its line, and white space alone right after one makes nothing either; in a table, a row group or a row, white space alone makes nothing whatever its `white-space`, as Chrome.
- A `td` shown as a `block` is a block.
- `col` and `colgroup` (`span`, `width`) size their columns and paint behind their cells: a table's backgrounds are layers, the column groups under the columns, under the row groups, under the rows, under the cells, each behind the cells alone, never in the spacing (§17.5.1).
- A cell spanning columns with a percentage `width` shares it out to its columns that have none, in proportion to their content.
- With `table-layout: fixed` the columns and the first row's cells size the columns, borders and padding included, a percentage the table's width less its spacing and borders, with its cell's borders and padding; the columns neither sizes share what is left evenly, nothing when nothing is, whatever their own padding, as Chrome does.
- A table's `height`, held to its `min-height` and `max-height` but never below its rows, which share what it adds; its captions stand outside it.
- `visibility: collapse` on a row, a row group, a column or a column group takes it out with its room and a spacing, the table narrower or shorter, its own `width` or `height` too, as Chrome does: the other rows and columns keep the sizes they had, and a cell it narrows keeps its content laid out as before, clipped to its box.
- A table stretched in a grid area or across a flex column narrows by the column too, while an item of a flex row keeps the width its container gave it, its rows too, as Chrome; a height a container gives a table counts from before its rows collapse (decision 0179).
- With `empty-cells: hide` a cell with nothing in it, white space aside, draws no border nor background, while the borders are apart; the layers behind it still show.
- Cells whose `vertical-align` is `baseline` have their first lines on one baseline in their row, and an `inline-table` stands on its first row's.

### Collapsed borders

With `border-collapse: collapse` a table has no spacing and no padding, and each edge of its grid has one border: the one that wins among those of the cells beside it, their rows, row groups, columns, column groups and the table (§17.6.2.1): a `hidden` one first, which leaves the edge bare, then the widest, then by style (double, solid, dashed, dotted, ridge, outset, groove, inset), then the nearest the cell, the left and the top first.

- A cell and the table get half of each of their edges for borders, and the table draws them all over its cells' backgrounds: an inset as a ridge and an outset as a groove, as Chrome shades them, and a double's two lines crossing those of a double as wide.
- Where edges meet, the one Chrome picks goes through the corner: the widest, then by style, then the one from the earlier box (the cells in the document's order, then the rows, the row groups, the columns, the column groups, the table); the others stop beside it.

## Floats and columns

Lay a screen out with flex or grid; tables are for tabular data, floats for text that goes round a picture or a note, and columns for text that reads down one column and on at the top of the next.

### Floats

![A quest card: its text goes round an orange portrait floated left and a tip floated right, each paragraph's first line indented, the reward below both](floated.png "ember · floated")

```css
.quest    { display: flow-root; text-indent: 16px; }
.portrait { float: left; margin: 2px 12px 6px 0; }
.tip      { float: right; width: 96px; text-indent: 0; }
.reward   { clear: both; }
```

```
go run ./examples/92-ui-kit -element floated
```

A float leaves the flow for the left or right edge of its container, and the lines after it take the room beside it; a line whose first word is wider than that room goes below the float. In a block whose lines do not wrap (`white-space: nowrap` or `pre`), it stays beside the float and overflows.

- `clear` puts a block below the floats of a side.
- On a `br` (or `<br clear="all|left|right">`) it starts the next line below them, or, where the `br` ends its block's lines, has the block reach below them, as Chrome does; a `br` just before the end of an element clears nothing, as in Chrome ([decision 0218](../99-decisions/0218-a-br-clears-from-the-end-of-its-line-and-blocks-follow-the-floats-where-they-were-laid-out.md)).
- A container is only as tall as its flow: give it `display: flow-root` (or an `overflow` other than visible) to hold its floats; such a block, like a picture, a control or a table, also stands beside the floats before it and never under them.
- `display: table` on an element that is no `table` makes such a block too, as narrow as its content unless it has a width ([decision 0094](../99-decisions/0094-display-table-off-a-table-is-a-block-that-shrinks-and-holds-its-floats.md)): the empty `::after { content: ""; display: table; clear: both }` that old sheets end a container of floats with holds them, and `display: table; margin: 0 auto` centres a block of unknown width; `inline-table` is an `inline-block`.
- Its rows and cells are not read: `display: table-row`, `table-cell` and the others are refused.
- An `input`, a `textarea`, a `select` or a `button` that is a block, or `display: flex` or `grid`, is as wide as it is inline unless it has a width, as in Chrome. `width: 100%` has it fill its container, `width: stretch` less its margins.
- Floats paint over the backgrounds of the blocks after them and under their text.
- A float is a block whatever its `display`, and one in a flex or grid container is an item like the others.
- A float written inside a paragraph's text, after some of it, stands on the line it is written in when it fits beside what comes before it there, the rest of the line going round it, and below that line otherwise, as in Chrome ([decision 0194](../99-decisions/0194-a-float-after-text-is-placed-as-its-lines-are-broken.md)).
- A float's `shape-outside` is computed but not wrapped round yet: lines go round its margin box.

### Columns

![A journal of three entries in two columns with a thin rule between them: Tuesday's entry starts at the foot of the first column and goes on at the top of the second](columns.png "ember · columns")

```css
.journal { column-count: 2; column-gap: 24px; column-rule: 1px solid #4a4f5c; }
.journal .last { break-inside: avoid; }
```

```
go run ./examples/92-ui-kit -element columns
```

A block with a `column-count` or a `column-width` lays its content out in columns ([decision 0088](../99-decisions/0088-columns-cut-one-flow-and-a-cut-box-stays-one-box.md)), as Chrome does.

- `column-count` is the most columns, `column-width` the least width of one: the container takes as many columns of at least that width as fit, up to the count, and shares its width out between them, `column-gap` apart.
- `columns` sets both, in either order.
- Without a height the columns are balanced: as short as they can be made, all the same height.
- With a `height` or a `max-height` the columns are still balanced when the content fits (`column-fill: balance`), or filled one after the other (`column-fill: auto`); what doesn't fit goes on in more columns of the same width, past the container's end.
- `column-rule` draws a line in the middle of each gap between two columns that have content, as high as the columns; it takes no room.
- A rule's width, style and colour are lists, as CSS Gaps writes them: `column-rule: 2px solid red, repeat(auto, 1px dotted gray)`, or each longhand alone, `column-rule-width: 4px, repeat(3, 1px)`. The lists are read and computed as written; every gap is drawn with the first value of each.
- A child with `column-span: all` spans the columns ([decision 0129](../99-decisions/0129-spanners-cut-the-flow-in-parts-each-laid-out-alone.md)): it is as wide as the container, and cuts the columns in rows, each balanced on its own and ruled only as high as it goes; with `column-fill: auto` and a height only the last row fills in turn.
- Its margins don't collapse with the columns', only with an adjacent spanner's.
- A spanner deeper down spans the columns too when the blocks round it start no formatting context: those blocks show on either side of it, as Chrome's ([decision 0170](../99-decisions/0170-what-columns-cut-and-a-line-clamp-hides-follow-chromes-ends.md)), their margins, borders and padding at the top of their part above it and at the bottom of their part below ([decision 0185](../99-decisions/0185-boxes-side-by-side-are-lanes-and-a-framed-wrapper-is-laid-out-per-part.md)).

Content is cut between blocks and between lines.

- A margin at a cut is dropped, at the foot of a column and at the top of the next.
- A paragraph keeps at least `orphans` lines at the foot of a column and `widows` at the top of the next (2 each, inherited).
- A table is cut between its rows, its header not repeated and its captions with it, the spacing below its last row given up at the column's end; a table's row between the lines of its cells; a flex container between its items and its lines and inside its items; a grid container between its rows and inside its items; the boxes side by side in a flex or grid row and a row's cells each where its own content allows, the row's parts as tall as the tallest of them ([decision 0185](../99-decisions/0185-boxes-side-by-side-are-lanes-and-a-framed-wrapper-is-laid-out-per-part.md)); and an absolutely positioned box whose containing block is in the columns is cut by its own content, beside the flow, more columns past the container showing what the columns can't, as Chrome cuts them ([decision 0200](../99-decisions/0200-positioned-boxes-and-forced-breaks-in-lanes-follow-chromes-runs.md)).
- A float is cut as a block, the room beside the lines cut round them, its own lines kept with those beside them.
- A picture, a control, a box that scrolls and a multi-column container inside another are never cut, nor is a box with `break-inside: avoid` but where a block in it forces a break; one taller than the columns makes them as tall as it is.
- `break-before: column` and `break-after: column` start a new column, inside one of boxes side by side that box's alone, the others going on as Chrome balances them; `avoid` keeps two blocks together where it can.
- A cut box is still one element: its background and border are drawn on each part, open where it is cut, the pointer reaches it on its parts only, and its `Box()` and `BoxOf` are the box round its parts, as `getBoundingClientRect()`'s.
- A container is a formatting context: it holds its floats, and its margins don't collapse with its content's.
- An absolutely positioned child with no inset stays where its column shows it.
- How columns cut what they hold is decision [0156](../99-decisions/0156-columns-cut-what-they-hold-through-one-flow-of-units.md).

Limits are in [What is missing](10-missing.md): a positioned box beside the lines of a flex or grid item or a cell is cut only where their lines line up, and a box that scrolls and a nested multi-column container stay whole.

## Scrolling

A box whose `overflow` is `auto` or `scroll` shows a scrollbar in a gutter of 15 points beside its content, kept always for `scroll` and once the content overflows for `auto`; `scrollbar-width: none` scrolls with no bar and no gutter, and `thin` asks for the system's bars, as `scrollbar-color` does (below).

With `scrollbar-color` left `auto`, the bar is drawn as Chrome draws its classic bars: a light track with a line along each side, and a round gray thumb that darkens under the pointer and while pressed. An element whose `color-scheme` makes it dark has them in Chrome's dark colours; kit's scrolling boxes declare `color-scheme: dark` for its dark screens ([decision 0291](../99-decisions/0291-classic-bars-are-drawn-as-chromes.md)).

- `scrollbar-gutter: stable` keeps the vertical bar's gutter whenever the box clips (`hidden` too), whether its content overflows or not, and `stable both-edges` keeps one as wide at the inline start as well, a textarea's text standing between the two; no bar stands in the start gutter, nor in a stable one while the content fits, so what overflows into them shows, as in Chrome.
- A `textarea` with no width is as wide as its `cols` and the system's bar, whether the bar stands or not: 15 points, 11 for `scrollbar-width: thin`, none for `none` or while `overflow` hides or clips. Under `ui.OverlayScrollbars()` they are 16 and 14, as Chrome's with a Mac's overlay bars. `overflow-x: scroll` leaves as much below its `rows`. A gutter its own bars keep is taken from that room, and from the columns where it is wider.
- Sideways, such a box scrolls as Chrome's: as far as its content passes the padding box less the bar that stands, a right-to-left one starting scrolled by its empty gutters ([decision 0198](../99-decisions/0198-scrollbar-parts-take-the-pointers-states-and-gutters-scroll-as-chromes.md)).
- In a vertical writing mode the gutter is the horizontal bar's, the vertical bar stands on the right whichever side the blocks start from, and the box scrolls across its lines as far as its content passes the padding box, along them as far as it passes the padding box less the horizontal bar that stands ([decision 0207](../99-decisions/0207-a-resizer-writes-the-boxs-size-into-its-style-and-parts-restyle-as-chromes-bars.md)).
- The viewport keeps none, as Chrome's viewport whose bars are styled.
- `scrollbar-color: thumb track` asks for the system's bars, as in Chrome, which on macOS lie over the content: the box keeps no gutter, and ui draws its overlay thumbs in the first colour ([decision 0181](../99-decisions/0181-scrollbar-color-bars-lie-over-the-content-and-both-edges-keep-two-gutters.md)).
- For every box of a Document, the Document's [`ui.OverlayScrollbars()`](01-document.md) does the same.

### Styled scrollbars

A sheet styles a box's bars as real pages do, through Chrome's `::-webkit-scrollbar` and its parts ([decision 0158](../99-decisions/0158-styled-scrollbars-are-boxes-of-their-parts-as-chromes.md)). Once a rule styles the box's `::-webkit-scrollbar`, and its `scrollbar-color` and `scrollbar-width` are `auto`, its bars are drawn from its sheets alone, each part a box of its own with backgrounds, borders, rounded corners and shadows, as in Chrome:

```css
.list::-webkit-scrollbar { width: 10px; height: 10px; background-color: #2b2722; }
.list::-webkit-scrollbar-track { margin: 4px 0; border-radius: 5px; background-color: #3a332c; }
.list::-webkit-scrollbar-thumb { border: 2px solid transparent; border-radius: 5px; background: #ad9773 padding-box; }
.list::-webkit-scrollbar-thumb:horizontal { background-color: #6b8f5a; }
.list::-webkit-scrollbar-corner { background-color: transparent; }
```

| Part | |
|---|---|
| `::-webkit-scrollbar` | each bar: its `width` is the vertical bar's gutter, its `height` the horizontal one's (15 points when `auto`); `display: none` leaves the box no bar and no gutter |
| `::-webkit-scrollbar-track` | along the bar, less its `margin` at the bar's two ends |
| `::-webkit-scrollbar-track-piece` | the track before the thumb (`:start`) and after it (`:end`) |
| `::-webkit-scrollbar-thumb` | as thick as the bar, as long as the share of the content in view, no shorter than its `min-height` (`min-width` across), 26 points when that is `auto`, the whole track where that is longer; the track's pieces meet under its middle |
| `::-webkit-scrollbar-corner` | where the two bars meet: white unless a rule styles it |
| `::-webkit-scrollbar-button` | of `display: block` (as Chrome on macOS, whose own bars have none), two at each end of the bar, as long as their `height` (`width` across, 16 points when `auto`): at the start one going back (`:start:decrement`) then one going forward (`:start:increment`), at the end one going back then one going forward; the track lies between them, and a press on one scrolls 40 points |
| `::-webkit-resizer` | in the corner of a box whose `resize` isn't `none` and that clips, where the bars meet, square beside a lone bar (which it shortens), or 15 points with none; unstyled, Chrome's grip: two diagonal strokes, dark over light |

A part's rule may end with the pseudo-classes Chrome gives them: `:vertical` and `:horizontal`, `:start` and `:end`, `:decrement` and `:increment` (buttons and track pieces), `:enabled`, `:no-button` (the track pieces) and `:corner-present` hold where Chrome's on macOS do; `:hover` holds on the part under the pointer, on the bar while the pointer is on any part of it and on the track while it is on a piece or the thumb, `:active` the same for the part the left button presses (the thumb staying so while it is dragged), and `:window-inactive` while the window isn't focused, the corner and the resizer taking it alone; `:disabled`, `:single-button` and `:double-button` never hold.

- As in Chrome, a part keeps the style it was last shown in until the pointer reaches or leaves it (the part reached and the one left restyle, with their bar and its track), or the element's own style, its `::-webkit-scrollbar`'s or the window's focus changes, which restyle them all: `.box:hover::-webkit-scrollbar-thumb` shows once the pointer is on the thumb, and stays after it left the box until the pointer comes back to the thumb.
- The viewport's bars, which Chrome restyles whole as body's or the root's hover changes, the pointer on them hovering neither (decision [0213](../99-decisions/0213-a-pages-textarea-resizes-and-sideways-lines-are-spaced-as-horizontal-ones.md)), are styled by body's rules when they style its `::-webkit-scrollbar`, else the root's, as Chrome's.
- The parts are read in every sheet, with or without `ui.BrowserSheets()`.

### Resizing

`resize` (`both`, `horizontal`, `vertical`, and `block` and `inline` along the writing mode's axes) on a box that clips lets the user drag its size by the resizer in its bottom-right corner (bottom-left right to left), a resize cursor over it, as in Chrome: the box grows and shrinks with the pointer, no smaller than the corner, and the new size is written into the element's style attribute as Chrome writes it, `width` and `height` in whole pixels of the size `box-sizing` names (a form control's margins beside them), so `Node.Style()` reads it and `SetStyle` undoes it; `min-width`, `max-height`… bound it as any width ([decision 0207](../99-decisions/0207-a-resizer-writes-the-boxs-size-into-its-style-and-parts-restyle-as-chromes-bars.md)).

- `resize: auto` is `both`, as Chrome computes it.
- Under `ui.BrowserSheets()` a textarea takes `resize: auto`, as Chrome's sheet gives it, so a page's textareas show Chrome's grip and drag; a game's screen gives its textareas none unless its sheet asks ([decision 0213](../99-decisions/0213-a-pages-textarea-resizes-and-sideways-lines-are-spaced-as-horizontal-ones.md)).

### Scrolling from the program

A program scrolls by an element ([decision 0111](../99-decisions/0111-a-program-scrolls-a-document-by-an-element.md)); a box of direction `rtl` scrolls from zero at its right end to below zero, as Chrome's `scrollLeft` ([decision 0146](../99-decisions/0146-a-right-to-left-scroller-scrolls-from-zero-to-below-it.md)).

- `doc.ScrollIntoView(n)` scrolls every box round `n` by the least that shows it, as `scrollIntoView({block: "nearest"})`; `doc.ScrollToStart(n)` puts its top at the top of each, as far as each scrolls, as `scrollIntoView()` and a browser going to a fragment.
- Both wait for an element not laid out yet.
- `doc.Scroll(n)` is how far a box's content is scrolled and `doc.SetScroll(n, off)` scrolls it there, in the Document's own points before its zoom, kept within what the box scrolls; with a scrolling viewport, below, the viewport's scroll is `doc.HTML()`'s.
- An offset set before the first layout holds from it, so a page can be shown where it was left.
- `doc.ScrollBy(n, by)` scrolls by an offset, as `scrollBy()`.

### Snapping

A scroll container snaps its scroll to its descendants as Chrome does ([decision 0163](../99-decisions/0163-scrolls-snap-and-glide-as-chromes-strategies-on-the-documents-clock.md)): `scroll-snap-type` (`none`, `x`, `y`, `block`, `inline` or `both`, then `mandatory` or `proximity`, the default) names the axes, and each element whose nearest scroll container it is and whose `scroll-snap-align` (`none`, `start`, `end`, `center`; block then inline) isn't `none` is a snap area, lined up with the container's snapport, its scrollport less `scroll-padding`, its own box as its transforms and those round it show it, grown by `scroll-margin`.

- `SetScroll`, a thumb let go, `ScrollIntoView`, `ScrollToStart` and a drag of the selection past the container's edge, once let go, land on the snap position nearest where they were sent; `ScrollBy` and each notch of the wheel on the nearest of those ahead, an arrow on the first ahead, a page key, Space and a click on the track on the nearest a page ahead among those from 0.4 of a page to a page away, a trackpad once two frames pass without it on the nearest ahead, and none past an area of `scroll-snap-stop: always`; with none ahead, a `mandatory` container lands on the nearest to where it began.
- Such a relative scroll that snaps on one axis stays where it began on the other, and one that finds no area on any axis lands where it was sent, unsnapped, as Chrome's ([decision 0175](../99-decisions/0175-relative-snaps-keep-their-unsnapped-axes-and-a-held-track-pages-on.md)).
- A `proximity` container snaps only within a third of its snapport, and an area bigger than the snapport lets the scroll rest anywhere it covers it, where a layout that moves it leaves the scroll too; once it no longer covers it, the scroll goes to the nearest of its positions.
- A container snapping on both axes lands where the areas it snaps to on each are seen together, as Chrome: each axis is searched among the areas that meet the snapport where the scroll goes on the other; when the two found don't show together, the axis nearer where the scroll was sent is kept and the other searched again among the areas seen with it, and with none found, it lands on an area aligned on both axes nearest the scroll.
- Of areas lined up alike, it is snapped to one that has the focus or holds it, else one that is or holds the Document's target; of several still, to the innermost inside the first in the document, else to one aligned on both axes, else to the first. The choice is made as the scroll snaps: a focus that comes later, scrolling nothing, does not change it.
- The first layout snaps a container, and a layout that moves its areas snaps it again to the ones it was snapped to; when the areas on its two axes aren't seen together any more, such a snap keeps the one with the focus, else the Document's target, else the one on the axis it alone was snapped on, else the block axis's, and snaps the other axis again among the areas seen with it.
- `scroll-padding` also keeps `ScrollIntoView` and `ScrollToStart` clear of a sticky header, and `scroll-margin` keeps room round the element they show.
- On a scrolling viewport these are `html`'s.

`scroll-behavior: smooth` has `SetScroll`, `ScrollBy`, `ScrollIntoView` and `ScrollToStart` glide on the Document's clock, as Chrome glides `scrollTo()` on the desktop: along `cubic-bezier(0.4, 0, 0, 1)`, in as many sixtieths of a second as the square root of the distance in points, at most a second and a half.

- A trackpad's snap, and a thumb's once let go, glide that way whatever the property.
- The user's own scrolls glide as Chrome's do on the desktop, whatever the property: a notch of the wheel along `cubic-bezier(0.42, 0, 0.58, 1)` for 12 frames of 1/60 s down to 6 as it goes from 120 to 480 points, a key or a click on the track for 9, a scroll during a glide going on from where it goes at the speed it had; a trackpad and a held thumb move at once.
- A click held on the track pages on after a quarter of a second at twenty pages a second, as Chromium's, until the thumb reaches the pointer or the pointer leaves the track; let go, it snaps ahead.
- [`ui.InstantScrolls()`](01-document.md) has them all move at once.
- `doc.Scroll(n)` reads where the glide is.

`overscroll-behavior` (`auto`, `contain`, `none`; x then y, and its `-x`, `-y`, `-inline` and `-block` longhands) keeps a wheel or a page key that reaches a box's end on an axis from scrolling the boxes round it, and an iframe's page from scrolling its host.

### The window

The window itself does not scroll: `html` is the outermost box, and a screen taller than its window is cut.

- A Document made with [`ui.ScrollingViewport()`](01-document.md) scrolls its viewport as a browser does.
- `html` then has its own height, the page's, and percentages on `html` and `body` are still of the window.
- `overflow` on `html`, or on `body` while `html`'s is visible, is the viewport's: `hidden` stops the wheel and the keys and shows no bar, `scroll` keeps the bar's room.
- A `position: fixed` box stays where it is in the window, and a sticky one sticks to the window's edges.
- The canvas background, `html`'s or else `body`'s, covers the window; its picture is placed in `html`'s padding box (the box its `background-origin` names), so `bottom right` is the page's end, and it scrolls with the page.
- Without the option it is placed in `html`'s box too, which then stays put.
- A fixed box inside a box that scrolls on its own stays put as that box scrolls, and so does an absolutely positioned one whose containing block is above it, as in Chrome ([decision 0137](../99-decisions/0137-a-box-placed-past-a-scroller-is-moved-back-as-it-scrolls.md)).

## Text

`text-indent` starts a block's first line in by a length or a percentage of the block's width, negative to hang it out (`-9999px` still hides a replaced heading's text). It is inherited, counts in shrink-to-fit widths, and form controls reset it to 0, as in Chrome. `each-line` and `hanging` are refused.

The `font` shorthand is `[style] [small-caps] [weight] [stretch] size[/line-height] family, …`, as CSS writes it: `font: italic bold condensed 12px/1.5 Georgia, serif`; it resets `font-variant`, `font-feature-settings` and `font-kerning`. The system fonts (`caption`, `menu`…) are refused.

A line's height and its baseline are Chrome's to the layout unit, at every size and device scale ([decision 0217](../99-decisions/0217-line-metrics-round-to-device-pixels-as-chromes.md)): `line-height: normal` is the face's ascent, descent and line gap rounded each to whole device pixels (on macOS the machine's Times, Helvetica and Courier stand 15% taller, as Chrome has them there), a number or a length floors to 1/64 of a device pixel, and the line's baseline stands below the ascent by half the leading floored to device pixels; `sub` and `super` move a box by a fifth or a third of its parent's font size and a device pixel more.

A one-line field (`input`) has Chrome's line: it stands in the middle of the field whatever its `align-content`, also when the field is too short for it. It does without its `line-height`, as if it were `normal`, where that is no taller than the font's size, shorter than the field's own `height` (not its `min-height`), or where that `height` is a percentage. The caret of a field or a text area is as tall as the letters, however tall the line.

### Font faces

An `@font-face` says more of its face than its family, weight, style and `unicode-range`, as in Chrome ([decision 0143](../99-decisions/0143-a-faces-look-and-the-faces-a-family-has-follow-its-sheets.md)): `font-stretch` (one width or a variable font's range) chooses among a family's faces by `font-stretch`, before style and weight; `size-adjust` scales its glyphs, advances and metrics; `ascent-override`, `descent-override` and `line-gap-override` set its metrics as a percentage of the font size; `font-feature-settings` shapes its text with those features ([below](#opentype-features)).

- Where a family has no bold (600 and up) or no italic, its face is made bold or slanted as Chrome makes it up, its advances kept, unless `font-synthesis` leaves out `weight` or `style` (`oblique-only` makes up an oblique, never an italic); without `small-caps` the small capitals `font-variant-caps` asks for are drawn as the letters are.
- A variable font is drawn at the instance its text asks for ([decision 0148](../99-decisions/0148-variable-fonts-are-read-in-pure-go-and-font-display-is-timed-on-the-documents-clock.md)): `font-weight` on its `wght` axis and `font-stretch` on `wdth`, each kept within the face's `font-weight` and `font-stretch` (the font's own axes when the face gives none, or `auto`), then `font-variation-settings` (`"wght" 650, "wdth" 75`) on any axis it has; a face fixed at one weight is made bold past 600 as a static one.
- `font-display` sets how its text shows while its file is on its way ([fonts that aren't files](01-document.md#fonts-that-arent-files)).
- A colour font draws its glyphs in colour, as Chrome ([decision 0172](../99-decisions/0172-colour-fonts-are-drawn-in-pure-go-as-pictures-of-their-glyphs.md)): `COLR` layers and paint graphs (gradients, transforms, composites), `sbix` and `CBDT` bitmaps (Apple's and Noto's emoji); the text's colour stands for the font's foreground entry, and a stroke leaves the glyphs as they are.
- `font-palette` picks the palette: `normal` (the font's first), `light` or `dark` (the first the font marks for that background), or the `--name` of an `@font-palette-values` rule for the family (`@font-palette-values --brand { font-family: Icons; base-palette: 1; override-colors: 0 #c03; }`).
- A source's `tech(color-COLRv0)`, `color-COLRv1`, `color-sbix` and `color-CBDT` are read and `@supports font-tech(…)` says so; `tech(color-SVG)` is not, and an `SVG` table's glyphs show their outlines, as in Chrome (twod draws them).
- A collection (`.ttc`) draws its first font, whatever fragment its address ends in.
- A family is one of the Document's own (`@font-face`, from a file or [fetched](01-document.md#fonts-that-arent-files), ember's faces) unless the Document has [`ui.SystemFonts()`](01-document.md), which adds the machine's.
- `serif`, `sans-serif` and `system-ui` are drawn in Go, `monospace` in Go Mono, and a list of families the Document lacks in Go. `ui.GenericFamilies(ui.Families{Serif: []string{"Times"}, SansSerif: []string{"Helvetica"}, Monospace: []string{"Courier"}, Initial: []string{"Times"}})` names other faces, as a browser's standard fonts, the first of each list the Document has; `Initial` becomes `font-family`'s initial value, what a page that names no family draws with, and what `getComputedStyle` writes for it ([decision 0281](../99-decisions/0281-a-document-names-the-faces-of-the-generic-families.md)).

### Decorations

`text-decoration` draws `underline`, `overline` and `line-through`, `solid`, `double`, `dotted` or `dashed`, in the text's colour or `text-decoration-color`, a tenth of the font size thick or `text-decoration-thickness`.

- A box's lines go on all the text inside it, in its own thickness and colour, whatever its descendants set; floats, positioned boxes and inline blocks leave them behind.
- Places and thicknesses are Chrome's, measured.
- An underline or an overline leaves a gap round each glyph drawn whose ink crosses it (a face's own small capitals, a ligature), as wide as the line is thick on either side, and every line casts the text's `text-shadow` under it, as Chrome draws them ([decision 0182](../99-decisions/0182-skipped-ink-follows-the-glyphs-drawn-and-chromes-table-of-characters.md)).
- `text-decoration-skip-ink: auto` leaves the ink of CJK ideographs and symbols, kana, Hangul, slashes and the low line whole, `all` skips it too but the low line's, `none` skips none; a line through is never cut; `wavy` is refused.
- `text-underline-offset` moves an underline from the baseline by a length or a percentage of the font size (`auto` leaves it half its thickness below), `text-underline-position: from-font` lies it where the face's post table says, `under` a pixel below the em box, clear of descenders, and `text-decoration-thickness: from-font` takes the face's own thickness; on vertical lines an underline goes on the left, or on the right for `right` and for Japanese and Korean text unless `left`.
- The offset, position and thickness are those of the box that set the decoration, as in Chrome ([decision 0189](../99-decisions/0189-an-underline-is-placed-by-its-decorating-box-as-chrome-places-it.md)).

`text-align` also takes Chrome's `-webkit-left`, `-webkit-right` and `-webkit-center`, which HTML's `align` attribute and the `center` element stand for: lines as the plain word, and a block narrower than its container, a table or a sized box with no `auto` margin, placed the same way.

### Vertical alignment

`vertical-align` places an inline box, an inline-block or a picture on its line (decision 0104): `baseline`, `sub` (a fifth of its parent's font size and a pixel down), `super` (a third and a pixel up), a length or a percentage of its own line height (up), `middle` (its middle half an x-height above the baseline), `-webkit-baseline-middle` (its middle on the baseline, as Chrome), `text-top` and `text-bottom` (on its parent's text), `top` and `bottom` (on the line, sized by the rest first), the line growing to hold each, as in Chrome. An inline-block stands on the baseline of its last line, or on its bottom margin edge when it has none or scrolls. On a table cell it places the content: `top`, `middle` (the default) or `bottom`, the other values as `top`.

A list item (`display: list-item`, an `li`, a `::before` or an `::after`) has its marker outside its box, beside its first line, or inside it with `list-style-position: inside`: a `disc`, `circle` or `square` bullet, its number in its list written in a counter style, a string, or a picture ([below](#lists-and-counter-styles)). The number is the `list-item` counter ([counters](#counters)), which `ol`'s `start` and `reversed` and `li`'s `value` set, and `ol`'s and `li`'s `type` attribute (`1`, `a`, `A`, `i`, `I`) and `ul`'s (`disc`, `circle`, `square`, `none`) pick the style, as in Chrome; `::marker` styles the marker, its `cursor` shown over it and its transitions run as an element's.

## Borders and backgrounds

Solid sides of more than one colour, or seen through, meet on the diagonal of their corner, as Chrome draws them: a box of no size with one coloured side and its neighbours transparent is a triangle, the arrow of a menu or a tooltip. Dashed and dotted sides run corner to corner, their dashes counted and placed in device pixels as Chrome strokes them, at fractions of a pixel and smoothed there; dots up to three pixels wide are squares, wider ones round ([decision 0153](../99-decisions/0153-text-is-rasterized-at-its-own-size-and-dashes-are-laid-in-device-pixels.md)).

### Border pictures

A `border-image` draws its corners and sides `border-image-width` thick and lays its edges and centre along their length, as `border-image-repeat` says, one value for both axes or two (across, then down): `stretch` (the default) stretches the piece, `repeat` lays copies at their size, centred, the ends cut, `round` fits a whole number of copies, scaled, and `space` fits a whole number at their size with the leftover shared out as equal gaps. A patterned frame (ivy, cloth, iron) keeps its pattern with `round`: `border-image: url(frame.png) 8 fill round`. Without `fill` the middle is left empty. An SVG picture is drawn at the screen's density, its slices counted in its own units.

`border-image-width` takes one to four values, as margins do: a number times the border's width, a length, a percentage of the box's side, or `auto` for the slice's own size. Its initial 1 is the border's widths, so `border: 8px solid` with an 8-texel slice draws the slice as it is, a thinner border draws it thinner, and `border-width: 0 16px` draws no top or bottom row, stretching the slice's middle band over the box. The shorthand takes it after the slice: `border-image: url(frame.png) 8 / 16px`. When opposite sides would overlap, all four shrink by the same factor, and repeated copies scale with their side: an 8-texel slice drawn 16 thick tiles 16-long copies.

### Backgrounds

`background-size` takes `cover` or `contain`, or a width then a height, each a length, a percentage of the padding box or `auto`; one value is the width.

- `auto` keeps the picture's proportions beside the other side, and its own size when both are auto.
- `background-position` places the picture at that size and `background-repeat` tiles it at that size.
- The `background` shorthand takes the size after the position and a slash: `background: url(beach.png) no-repeat center / cover`.
- An SVG picture may have no size of its own either ([SVG pictures](01-document.md#svg-pictures)): with a `viewBox` alone `auto` is `contain`, with nothing it is the whole padding box, and it is drawn at the tile's size whatever that is.
- A gradient has no size of its own: `auto`, `cover` and `contain` are the whole padding box, and a length or a percentage sizes the box the gradient is drawn in, which then repeats, so `background-size: 20px 20px` over a radial gradient makes dots. A batch of plain gradients, with nothing lit, rounded, masked or mixed, is drawn by a shader of its own that reads the same ramp and draws the same pixels, for less GPU time (#1378).
- Where two tiles of a scaled picture meet, each keeps its own edge, where Chrome blends the two over a pixel.

A background shows in the box `background-clip` names (the border box, so it shows between the dashes of a border), and its picture is placed in the one `background-origin` names (the padding box).

- `background-attachment: fixed` places the picture in the Document's viewport, an iframe's own, and shows the part of it under the element; `local` places it in a scroller's content, with which it scrolls; `scroll` keeps it in the box.
- The `background` shorthand takes them in any order with its other parts: one box is the origin and the clip, two the origin then the clip, and `text` the clip alone.
- `background-clip: text` shows the layer through the glyphs and decorations of the element's text and of all it holds ([decision 0144](../99-decisions/0144-a-background-clipped-to-text-shows-through-a-picture-of-its-glyphs.md)); the text draws over it in its own colour, so a gradient heading is `background: linear-gradient(90deg, #c33, #36c) text; color: transparent`, or, as pages write it under `ui.BrowserSheets()`, `-webkit-background-clip: text; -webkit-text-fill-color: transparent`.
- Under a `transform`, on the element or round it, a `fixed` picture is placed in the element's box, as Chrome places it.
- An inline element over several lines is one box sliced by its lines (`box-decoration-break: slice`): its picture is placed in the lines laid end to end, so one at the right shows after the last word. Under `clone` each line's part is a box of its own: its borders, padding, margins, corners, shadow and background. As in Chrome 159, a line does not break sooner for the room of the edges repeated at its end: they may stand past the box.

A background has as many layers as `background-image` has pictures, comma-separated, the first on top: `background: linear-gradient(transparent, rgba(0, 0, 0, 0.6)), url(beach.png) center / cover` darkens a picture's bottom.

- Each other longhand takes a list too, a value a layer: one shorter than the pictures starts again from its first value, one longer is cut, so `background-repeat: no-repeat` holds for every layer.
- In the shorthand a layer's parts are written as one background's, and the colour only in the last layer; it is painted under all of them, in the box the last layer's `background-clip` names.
- `none` is a layer that draws nothing.
- `background-repeat: space` repeats a picture as often as it fits whole, the first and the last at the edges of the area and the room left shared out between them, the position then not used; where it fits less than twice it is placed alone, as by `no-repeat`.
- `round` scales it so a whole number of copies, the nearest, fills the area; when one axis alone is round, the other side follows the picture's proportions unless `background-size` gives it.
- The layers of a box showing in all of it are drawn under one clip, so the colour and pictures over it batch together.

`image-rendering: pixelated` draws an `<img>` or a background from its nearest texels. A pixel whose centre falls exactly on the line between two texels takes the upper left one, as Chrome does; that happens when a texel is a whole number and a half of device pixels wide, such as 16 texels over 24 points under a `Zoom` of 1.5 on a 2× screen. Smooth images are not concerned.

## Masks and clip paths

`mask-image` shows an element and everything it holds through pictures: a page fades a list out with `mask-image: linear-gradient(#000 70%, transparent)` and draws an icon in one colour as an empty element with a `background-color` and a `mask` (decision [0133](../99-decisions/0133-a-masked-element-is-a-picture-cut-by-the-picture-of-its-mask.md)).

- Its layers, the first on top, take `url()` and gradients, and `mask-size`, `mask-repeat`, `mask-position`, `mask-origin` and `mask-clip` size, tile, place and show each as their `background-` twins do, in the border box by default (`fill-box` is the content box, `stroke-box` and `view-box` the border box; `mask-clip: no-clip` shows the mask wherever the element draws).
- `mask-mode: luminance` masks by a layer's colours, white showing and black hiding; `alpha` and `match-source` by its alpha.
- `mask-composite` joins a layer to those under it: `add` over them, `subtract` where they are clear, `intersect` where they are opaque, `exclude` where exactly one is.
- The `mask` shorthand sets them all, layer by layer.
- Under `ui.BrowserSheets()`, Chrome's `-webkit-mask` and `-webkit-mask-position` are read as the plain ones, a position of three values included (`right 4px top`), and `-webkit-mask-composite` takes the compositing operators (`source-over`, `source-in`, `source-out`, `source-atop`, `destination-over`, `destination-in`, `destination-out`, `destination-atop`, `xor`, `copy`, `clear`, `plus-lighter`), kept as written and joined as Chrome joins them, so the gradient border of the web (`-webkit-mask: linear-gradient(#000 0 0) content-box, linear-gradient(#000 0 0); -webkit-mask-composite: xor`) draws.
- `mask-position` is the shorthand of Chrome's `-webkit-mask-position-x` and `-webkit-mask-position-y`, which place each layer along one axis (`-webkit-mask-position-x: right 4px`), and `-webkit-mask-box-image` (with its `-source`, `-slice`, `-width`, `-outset` and `-repeat`) masks by a picture cut in nine as a border image is, over the border box grown by its outset, its middle filled unless a slice longhand leaves `fill` out, with the mask's layers. The standard `mask-border-source`, `-slice`, `-width`, `-outset`, `-repeat` and `-mode` are computed and animated as values of their own, but not drawn yet: [What is missing](10-missing.md#clips-masks-and-transforms).
- A masked element starts a stacking context, its clip-path and opacity apply to it whole, and its content is hit in its border box alone, wherever its mask is clear, as Chrome hits it.
- Each masked element is two offscreen pictures, more for each layer joined by another word than `add` or masking by luminance; an element that paints only its background colour through one picture's alpha, an icon, costs none.

`clip-path` cuts an element and everything it holds to a shape: what falls outside is neither drawn nor hit, and the element starts a stacking context (decision [0119](../99-decisions/0119-a-clip-path-is-a-mask-the-gpu-cuts-by-and-an-outline-the-pointer-is-tested-against.md)).

- It takes `inset()` (with `round` and its corners' radii, a slash before the vertical ones), `xywh()` and `rect()` (computed as the `inset()` they leave), `circle()` and `ellipse()` (lengths, percentages, `closest-side`, `farthest-side`, and `at` a position of one, two or four values), `polygon()`, `path()` and `shape()` (each after an optional `nonzero` or `evenodd`; `shape()`'s commands `move`, `line`, `hline`, `vline`, `curve`, `smooth`, `arc` and `close`, `to` a position or `by` an offset, in lengths and percentages of the box), placed in `border-box` (the default), `padding-box`, `content-box` or `margin-box` (`fill-box` is the content box, `stroke-box` and `view-box` the border box).
- A box alone cuts to that box with its rounded corners.
- In Go, `style.Filter` and `style.BackdropFilter` take their functions in turn, and `style.ClipPath` one shape:

```go
style.Filter(style.Grayscale(1), style.Brightness(0.8))
style.BackdropFilter(style.Blur(style.Px(6)))
style.ClipPath(style.InsetShape(style.Percent(30), style.Px(0), style.Px(0), style.Px(0)))
```

  A sheet drops, with a warning as CSS's, what CSS has no text for: a negative blur, amount or radius, a percentage in a blur or a shadow, a polygon with no corner. `Filter` and `BackdropFilter` take no keyword and no late value; `ClipPath` takes both.
- Its shape is drawn once into a mask the GPU cuts by, and the pointer is tested against the outline itself, as Chrome does: on a rectangle's left and top edges and not its right and bottom ones, on any other outline.
- Two shapes of a kind in the same box transition and animate between each other (a polygon with as many points and the same fill rule; two `path()`s or two `shape()`s of the same commands, value by value); any other pair flips, as Chrome does.

A `url()` whose address is a `data:` one, base64 or percent-encoded, is read from the address itself, in a sheet as in an `img`'s `src`.

## Controls drawn from their CSS

A control keeps ui's own look while its `appearance` is `auto` (or one of the old keywords, `checkbox`, `menulist`…, which compute as written). With `appearance: none` it is drawn from its CSS alone, as Chrome draws it ([decision 0160](../99-decisions/0160-a-control-of-appearance-none-is-drawn-from-its-css-and-its-parts.md)): the user agent's rules of its look hold no more, so a checkbox or a radio is an empty box, 0 by 0 until sized, with no tick or dot; a select has no chevron; a text field takes a 2-point inset border and a button a 2-point outset one, as in Chrome's sheet. A checked checkbox or radio of ui's own look whose `accent-color` is set is filled (ringed) in it, the tick white or dark grey, whichever shows more.

Set a border or a background on a field, a select or a button, and its corners are yours to set too: as in Chrome, it then drops its own frame, round corners and thin border ([decision 0324](../99-decisions/0324-a-control-the-page-frames-drops-its-own-frame.md)). A shadow does the same to a field and a select, and `appearance: menulist-button` to a select that drops down. A checkbox, a radio, a range and a select's arrow keep their look. What a base style or `ui.Defaults` sets does not count, only what the program or the page writes.

An element of no HTML tag is drawn from its CSS alone, whatever it does. With `appearance: auto`, one given `ui.Range()` or `ui.ShowProgress()` has the look of a range or a progress ([decision 0310](../99-decisions/0310-an-element-is-drawn-as-the-gauge-it-is-where-its-appearance-is-auto.md)).

A range, a progress and a meter of `appearance: none` are drawn as boxes of their parts, styled as real pages style them:

```css
input[type="range"] { appearance: none; }
input[type="range"]::-webkit-slider-runnable-track { height: 4px; border-radius: 2px; background: #6b5a45; }
input[type="range"]::-webkit-slider-thumb { appearance: none; width: 16px; height: 16px; margin-top: -6px;
  border-radius: 50%; background: #ad9773; }
progress { appearance: none; }
progress::-webkit-progress-bar { border-radius: 7px; background-color: #3a332c; }
progress::-webkit-progress-value { border-radius: 7px; background-color: #6b8f5a; }
```

| Part | |
|---|---|
| `::-webkit-slider-container` | the range's content box less its margins, holding the track; the range is at least as tall as the container round its track when its height is `auto` |
| `::-webkit-slider-runnable-track` | across the container's content box, between the range's `::before` and `::after`, centred down it, as tall as the thumb unless sized; the range is at least as tall as the track when its height is `auto` |
| `::-webkit-slider-thumb` | at the value along the track's content box less its own width, from its top and its `margin-top`; Chrome's blue disc, in the range's `accent-color`, unless its own `appearance` is `none` |
| `::-webkit-progress-inner-element`, `::-webkit-meter-inner-element` | the control's content box, or a block as tall between the lines of its `::before` and `::after` |
| `::-webkit-progress-bar`, `::-webkit-meter-bar` | the inner element's content box, a meter's half as tall and centred; grey for a progress, Chrome's grey gradient for a meter |
| `::-webkit-progress-value` | the bar's content box cut to the value, never narrower than its own padding, borders and `min-width`, as at 0 while the progress is indeterminate; green |
| `::-webkit-meter-optimum-value`, `-suboptimum-value`, `-even-less-good-value` | the bar's content box cut to the value, styled by the region the value is in; Chrome's green, yellow and red gradients |

Each part takes `:hover` and `:active` (`::-webkit-slider-thumb:hover`), as the elements of Chrome's shadow tree take them ([decision 0199](../99-decisions/0199-a-controls-parts-are-hovered-and-pressed-as-chromes-shadow-elements.md)): a part is hovered while the pointer is over it or over a part it holds (the thumb hovers the track and the container), and active from a press on it until the button is let go.

- A press on the track moves the thumb under the pointer, hovered, not pressed; a press on the thumb drags it from where it was taken.
- A range whose `writing-mode` is vertical lays its parts down its box, its value from the top (from the bottom in `rtl`, and up a `sideways-lr` line), the track's `width` its thickness; `appearance: slider-vertical` turns a range of ui's own look upright, its value from the bottom.
- A range's sizes left `auto` are its natural ones, as Chrome's: 129 along its track, 16 across it, and 129 tall for `slider-vertical` in horizontal lines; a block shrinks it to them, a grid or a flexbox that stretches stretches it ([decision 0212](../99-decisions/0212-a-picture-takes-its-natural-size-in-its-own-writing-mode.md)).

A range of ui's own look draws its thumb in its `accent-color` where one is set, else in its `color`. Its fill, its thumb and a checked checkbox's or radio's accent are drawn darker while hovered and lighter while pressed (the other way round for a light accent), Chrome's shades of the accent: the fill while the range is hovered, the thumb while the pointer is on it.

A progress and a meter stand 0.2 em below the baseline of a line of text, as Chrome's sheet sets them, whatever their look. A switch of `appearance: none` is an empty box as a checkbox is, as Chrome, which draws no switch, shows it. A meter of its own look takes its styled bar's and values' `background-color`s. The parts are read in every sheet; `-webkit-appearance` is read under `ui.BrowserSheets()` only, so a game's sheet writes `appearance`.

## Lines and scripts

### Clamping lines

A card's text cut after a few lines, its last ending in an ellipsis, is the web's `display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 3; overflow: hidden`, and ui lays it out as Chrome does (decision [0147](../99-decisions/0147-lines-are-clamped-as-chrome-clamps-them.md)): the box is a `flow-root`, its height ends below its third line, counted through the blocks in its flow (not those that start a formatting context of their own), and that line makes room for an ellipsis when anything follows it.

- The lines after it are laid out and drawn, as Chrome draws them, so `overflow: hidden` is what hides them.
- The ellipsis comes after whatever ends the line: a word, a line break, a box. It is in the block's style, whatever the last word's. The line stays where `text-align` put it, so the ellipsis of a line flush right stands past the box, which `overflow: hidden` cuts, as in Chrome.
- `line-clamp: 3` does the same on any block container, starting a formatting context, and draws nothing after the clamp, a float that hangs below it cut at the end of the box's content: the standard property, which Chrome reads behind its `CSSLineClamp` flag; `line-clamp: 3 no-ellipsis` leaves the ellipsis out, and the box ends below the bottom margin of the block holding its last line.
- Past that line nothing is drawn nor takes the pointer: lines, an inline element's background and border on them, floats, blocks; the positioned boxes still are, as in Chrome.
- `line-clamp: auto` (or `no-ellipsis` alone) clamps at the last line the box's `height` or `max-height` holds, the box then as tall as its lines; `line-clamp: 3 -webkit-legacy`, which is what Chrome reads `-webkit-line-clamp: 3` as, clamps only a vertical `-webkit-box`, as the prefixed property.
- Its longhands `max-lines`, `block-ellipsis` and `continue` are refused, as Chrome has none.
- Any other `-webkit-box` is laid out as Chrome lays out its old flexbox: as `flex` on one line, in a row, or in a column with `-webkit-box-orient: vertical`, reversed by `-webkit-box-direction: reverse`, packed by `-webkit-box-pack` (start, end, center, justify as space-between) and aligned by `-webkit-box-align` (stretch, start, end, center, baseline), its items growing and shrinking both by `-webkit-box-flex` and ordered by `-webkit-box-ordinal-group`; `justify-content`, `align-items`, `align-self`, `flex-grow`, `flex-shrink` and `order` are not read there, `flex-basis` is.
- An item shrinks to nothing at least, and one of a row is no wider than the box unless it says so.
- The box's inline children stay inline: the text and inline elements between two blocks are one item, the white space between them dropped.

```css
.blurb { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 3; overflow: hidden; }
.title { line-clamp: 1; }
```

`width: stretch` and `height: stretch` fill the containing block less the box's margins, where `auto` would shrink a table, a form control, a float, an inline block or an absolutely positioned box to its content; a height stretches only in a containing block whose height is known. So do `stretch` in `min-width`, `max-width`, `min-height`, `max-height` and `flex-basis`, a flex item's stretch filling its container (then growing and shrinking as any item), a grid item's its area; on a table cell or a column, `stretch` is `auto`, as in Chrome. Under [browser sheets](#browser-sheets) Chrome's `-webkit-fill-available` is read as `stretch`.

### Balanced and pretty lines

`text-wrap: balance` (or `text-wrap-style: balance`) makes the lines of a short block about as long as each other, for a heading or a caption, and `text-wrap: pretty` keeps a paragraph from ending in a word alone, as Chrome 157 does ([decision 0177](../99-decisions/0177-lines-are-chosen-again-after-the-greedy-ones-and-calc-size-is-a-keyword-scaled.md)): the lines are broken as usual first, then broken again where a score of each line's room left, squared, and of each break is least, Chrome's own.

- `balance` breaks the block's first paragraph so, when it has up to six lines and at least three places to break, else narrows the width the whole block breaks at, to within a pixel, as far as it keeps as many lines, when it holds no forced break; its lines are still aligned in the block's width.
- `pretty` breaks so the last four lines of each paragraph whose last line is a single word under a third of the line, or whose two lines before the last end in hyphens.
- Both keep the lines as they were where the new ones would be more or fewer, and where a word is too wide for its line, cut or not.
- Under a `line-clamp` or a `-webkit-line-clamp`, both take the lines it shows for the whole paragraph, ending where they did.
- Beside floats, `pretty` keeps the lines as they were. `balance` evens them where the text starts beside the floats, their room changes once, below them, and every line is as high as the block's own text: no image, no float among the words, nothing raised or lowered.
- Under a `::first-line`, `balance` only narrows the width, and `pretty` keeps the lines as they were.
- `text-wrap: nowrap` is `white-space`'s `nowrap`; `stable` breaks as `auto`.
- Vertical lines balance, wrap pretty and break at soft hyphens the same way.

```css
h1, h2, figcaption { text-wrap: balance; }
p { text-wrap: pretty; }
```

### Trimming the margins at a block's edges

`margin-trim` drops the margins of a block's children that meet its own top or bottom, so the first and the last need no rule of their own.

- `block-start` trims the top, `block-end` the bottom, `block` both. The inline edges are refused, as in Chrome.
- It holds past the block's own padding, and reaches a margin deeper down where it would collapse with the child's.
- Empty blocks at the end lose both margins, and stand where the last block with a height ends.
- In columns, only what stands first and last in the whole box is trimmed.
- Floats, and the items of a flex or grid container, keep their margins.

### Trimming the text box

`text-box-trim` takes the room above the first line's text and below the last line's off a block, so its content box starts at the top of its capitals and ends on its baseline (`text-box: trim-both cap alphabetic`), and a button's padding centres its label's ink, as in Chrome.

- `text-box-edge` says to which edges: over the text, `text` (the font's ascent, `auto`'s too), `cap` (its capitals' height) or `ex` (its x-height), and under it `text` (its descent) or `alphabetic` (the baseline), measured in the block's first available font whatever its line height.
- `trim-start` and `trim-end` trim one end.
- A block with no text of its own trims the first line of its first block and the last of its last, through blocks with no padding or border on that side, but never into a flex, grid or table container's items, whose own `text-box-trim` trims them; a float standing on a trimmed first line rises with it.
- In columns each column's first and last lines are trimmed, as Chrome does ([decision 0192](../99-decisions/0192-text-box-trim-follows-chromes-lines-into-columns-and-floats.md)).
- An inline element trims its background's box the same way on each line.
- `text-box: normal` is none of either; an edge alone trims both ends.

### Spacing Chinese and Japanese

Full-width punctuation standing together is set half wide, as Chrome sets it ([decision 0187](../99-decisions/0187-han-punctuation-is-trimmed-by-halt-and-autospace-is-room-after-a-character.md)): an opening bracket after punctuation (`」「` takes the room of one and a half), and a closing bracket or an ideographic full stop or comma before closing punctuation (`」。`).

- The face's `halt` feature says how far: a face without it trims nothing.
- Whether a dot, a colon or a curly quote counts is read from its glyph in the face that draws it, so `：` is a middle dot in a Japanese face that centres it and a stop in a Chinese one that sets it on the left, and `“` a bracket only where the face draws it an em wide.
- `text-spacing-trim` says where: `normal` (the default) trims the pairs, an opening bracket starting a line full width, and a closing bracket a line ends at where that alone makes the line fit, at the content's end too (as Chrome 158, where 157 draws it whole); `space-first` trims an opening bracket starting a wrapped line too, `trim-start` one starting any line; `space-all` trims none.
- Each character trims by its own value, across elements.

`text-autospace: normal` puts an eighth of the font size between an ideograph (Han, kana, bopomofo) and a Latin letter or a digit, after the first of the two, both under `normal`; `no-autospace`, the default, none. The room goes where a line breaks between the two inside an element's text, and stays at an element's end, as in Chrome. A line also breaks before an opening curly quote and after a closing one between ideographs, as Chrome does.

```css
:lang(ja) { text-spacing-trim: trim-start; text-autospace: normal; }
```

Where the face has a `chws` feature of its own, Chrome hands it every pair of punctuation in place of its rules, across elements as well, and so does ui ([decision 0211](../99-decisions/0211-a-faces-chws-spaces-its-pairs-and-vertical-text-trims-by-vhal.md)): a line's start and end keep the rules, except that a closing bracket a line parts from the punctuation after it is drawn whole and never trimmed to fit.

- Vertical text trims by the same rules through the face's `vhal`, the punctuation standing upright moved up its line, and `text-autospace` adds its room beside the letters turned with the line, none under `text-orientation: upright`.
- Sideways lines (`text-orientation: sideways`, `writing-mode: sideways-rl` and `sideways-lr`) are spaced as horizontal ones, by `halt`, as Chrome spaces them ([decision 0213](../99-decisions/0213-a-pages-textarea-resizes-and-sideways-lines-are-spaced-as-horizontal-ones.md)).
- Text fields, a select's open list and an input's caret and selection are spaced as the text of the page.

### Line breaking rules

`line-break` says how strictly lines break round the small characters of Chinese and Japanese, by the rules Chrome takes from ICU for the element's language (its `lang`, else the Document's, [decision 0195](../99-decisions/0195-line-break-strictness-reclasses-characters-before-uax-14.md)).

- `auto` (the default) and `normal` let a line start with a small kana (`ぁ` `ッ`) or a prolonged sound mark (`ー`); `strict` does not.
- In Chinese, Japanese and Korean, `normal` also breaks before `〜` and `゠`, and Chinese takes that for `auto` too.
- `loose` also lets a line start with an iteration mark (`々` `ゝ`) and break between two ellipses (`……`); in Chinese, Japanese and Korean it also breaks before a CJK hyphen (`‐` `–`) after an ideograph, before centred punctuation (`・` `：` `！` `？`), before a postfix (`％` `℃`) after an ideograph or a digit, and after a full-width prefix (`＄` `￥` `€`).
- Korean has no `strict` and breaks as `normal`.
- `word-break: break-all` breaks between letters, but never before one the rules keep off a line's start.
- Where two elements meet, a line breaks by the rules of the text before.

Between two printable ASCII characters a line breaks as in Chrome, by Blink's own table rather than Unicode's rules ([decision 0196](../99-decisions/0196-two-ascii-characters-break-by-chromes-table-measured-in-chrome.md)), across elements too: after `-` and `?`, before `(`, `[`, `{` and `<` after most punctuation, and nowhere else, so `a/b`, `ab!cd`, `x|y` and `$$100` stay whole; a hyphen before a digit breaks only after a letter or a digit (`ab-12`, `2025-11`), never as a minus sign (`x -3`). `word-break: break-all` adds Chrome's breaks between letters, digits and the punctuation beside them.

`line-break: anywhere` breaks between any two characters (grapheme clusters), punctuation and the letters beside spaces included, so its min-content width is its widest character; it also breaks where its text ends and the next element's starts, never inside a `nowrap`.

```css
:lang(ja) { line-break: strict; }
.code { line-break: anywhere; }
```

### OpenType features

Text is shaped by its face's OpenType tables as Chrome shapes it with HarfBuzz ([decision 0145](../99-decisions/0145-text-is-shaped-by-a-pure-go-opentype-layout-reader.md)): GSUB's ligatures and alternates and GPOS's kerning, by pairs and by classes, a space's with the words beside it included; a face without GPOS kerning is kerned by its old `kern` table, Microsoft's or Apple's (Times on macOS), whose pairs are read as they are seen, from left to right, even in text shown right to left. A space that collapses at the end of a block or before a forced break is not shaped with the word it follows.

- Kerning (`kern`), the common and contextual ligatures (`liga`, `clig`, `calt`) and the face's required forms are on unless turned off; `font-variant-ligatures` (`dlig`, `hlig` and the rest; `none` turns them all off), `font-variant-numeric` (`lnum`, `onum`, `pnum`, `tnum`, `frac`, `afrc`, `ordn`, `zero`), `font-variant-east-asian`, `font-variant-alternates: historical-forms` (`hist`) and `font-kerning` ask for others, a non-zero `letter-spacing` turns the optional ligatures off, an `@font-face`'s `font-feature-settings` comes after them, and an element's `font-feature-settings` last, as in Chrome: `font-feature-settings: "ss01", "liga" 0`.
- `font-variant-caps` takes the face's own capitals where it has them (`smcp`, `c2sc`, `pcap`, `c2pc`, `unic`, `titl`; petite capitals drawn by small ones where the face has only those, a unicase's capitals by `smcp` and `c2sc`), else synthesises them as Chrome does, the letters it makes small uppercased at 70% of the size; `font-synthesis` without `small-caps` stops only the synthesis, as in Chrome.
- `font-variant-emoji` says how the signs that may be emoji (☺, ❤, ©, a digit) are drawn where no selector behind one says so: `emoji` as pictures, by the first font of the list that has pictures, else the machine's; `text` by a font of outlines where one has the sign; `unicode` as Unicode says of each; as Chrome.
- A feature the face lacks does nothing.
- The Mac's older faces (Times, Helvetica, Palatino) have no GSUB: their ligatures and figures come from Apple's `morx` table, which takes GSUB's place where a face has both, and the same properties turn its features on and off. It is read of the machine's own faces, by name or by `local()`, and not of a font a page fetches, as in Chrome. [What is missing](10-missing.md) says which of it is not read yet.
- A variable font is shaped at its instance ([decision 0186](../99-decisions/0186-a-variable-fonts-layout-is-shaped-at-its-instance.md)): its glyphs' advances, its kerning and its marks' anchors moved by GDEF's deltas, and the features its GSUB and GPOS feature variations put in place for the instance's axes (`rvrn` and any other), as HarfBuzz shapes it.
- `font-variant-position` takes the face's superiors or inferiors (`sups`, `subs`) after `font-feature-settings`, as Chrome, and leaves the characters the face has none for as they are.
- Arabic and the other scripts whose letters join are shaped as Chrome's HarfBuzz shapes them ([decision 0157](../99-decisions/0157-arabic-is-joined-and-marks-attached-by-harfbuzzs-stages-and-masks.md)): each letter in the form its neighbours give it (`isol`, `init`, `medi`, `fina`), then `rlig`'s lam-alef and `calt`, marks sorted, placed on their bases, ligatures' components and other marks (`mark`, `mkmk`) and letters attached cursively (`curs`); a face made before OpenType, with none of the joined forms' features, joins its letters with the presentation forms and ligatures its cmap maps, as HarfBuzz's fallback does ([decision 0225](../99-decisions/0225-letter-spacing-leaves-cursive-scripts-unspaced-and-old-arabic-faces-join.md)); text right to left is shaped in the order it is read and drawn from its end.
- Devanagari, Bengali and the other Indic scripts, Khmer, Myanmar, and the scripts of the Universal Shaping Engine (Balinese, Javanese, Tibetan, Sinhala…) are shaped by HarfBuzz's syllabic shapers ([decision 0164](../99-decisions/0164-indic-khmer-myanmar-and-use-scripts-are-shaped-by-harfbuzzs-syllabic-shapers.md)): pre-base matras drawn before their consonants, reph, half, below and post-base forms and conjuncts by the face's features, a ZWJ asking for a half form and a ZWNJ breaking one, a dotted circle under a vowel sign with no base.
- Thai and Lao, Hangul and Hebrew have HarfBuzz's own shapers ([decision 0171](../99-decisions/0171-thai-hangul-and-hebrew-are-shaped-as-harfbuzz-and-a-run-between-the-text-round-it.md)): sara am decomposed, and an old Thai face's marks moved by the glyphs it keeps in the Private Use Area; jamo composed into the syllables a face has, the rest shaped by `ljmo`, `vjmo` and `tjmo`; a Hebrew letter and its point drawn as their presentation form by a face that cannot place points.
- Thai, Lao, Khmer and Burmese are written with no spaces between their words. Lines break between them, as in Chrome, in a program that imports the lists of these words, `import _ "github.com/lantervale/ember/ui/words"` ([decision 0325](../99-decisions/0325-lines-break-between-words-by-chromes-lists-imported-where-wanted.md)). It adds about 550 KB to the program, which then ships the notices beside them, the `LICENSE` files of `ui/words`. Without it such a text breaks at its spaces, at a `<wbr>` or at a zero-width space.
- Mongolian, N'Ko, Adlam and the other joining scripts HarfBuzz gives the Universal Shaping Engine are joined there, and a word an element cuts is shaped with the paragraph's text round it, so its letters keep their joined forms on either side of the element.
- Text runs on across the edges of inline elements as Chrome's does ([decision 0183](../99-decisions/0183-text-is-shaped-as-one-across-elements-of-one-font-and-spacing.md)): where the elements share their font, `letter-spacing` and `word-spacing`, and the edge between them has no margin, border or padding on its side and keeps the baseline, their text is shaped as one, so `A<span>V</span>` is kerned and `of<span>fi</span>ce` keeps its ligature, drawn by the element its first character is in (the span is then empty, a caret in it at the ligature's end); a colour, a decoration or a background changes nothing, a different `lang`, `text-rendering` or `-webkit-font-smoothing` shapes them apart.
- Text right to left runs on alike ([decision 0197](../99-decisions/0197-text-right-to-left-and-sideways-is-shaped-as-one-and-a-reshaped-end-keeps-its-joins.md)), so `ل<span>ا</span>` is one lam-alef, the first element's, and a Hebrew pair is kerned across an edge, in a right-to-left paragraph or inside a left-to-right one; so does text in sideways lines (`text-orientation: sideways`, `writing-mode: sideways-rl`), while vertical lines whose characters may stand shape each element's text apart, as Chrome's.
- Spaces are shaped with their words, so a ligature or a contextual alternate reaches across one.
- Where a line breaks, its ends are shaped again as Chrome's ([decision 0190](../99-decisions/0190-line-ends-are-shaped-again-and-carets-share-a-ligature.md)): the word that starts a line without the text before it, the end of a line broken inside a word (`word-break: break-all`, `overflow-wrap`) without the rest of the word, so `AV` broken between its letters loses its kerning; the text cut off stays its context, so an Arabic letter keeps its joined form; a line ending at a space keeps its shaping.
- No line breaks between the letters of a ligature, nor at a space a ligature draws on a line it starts.
- A caret inside a ligature stands where Chrome's does, the ligature's advance shared evenly among its characters, and a kerned pair's kerning is its first character's.
- A character followed by a variation selector takes the glyph the face's cmap gives the pair.
- A face without GPOS has its marks placed by their combining classes, and a character a face lacks is drawn from those it decomposes to.
- Left out: Apple's `kerx` table, which only the machine's faces have ([what's missing](10-missing.md)).

### Logical properties

A logical property is a physical one, chosen by the element's `writing-mode` and `direction`, and takes its place in the cascade: the last declared wins, logical or not.

- In horizontal lines `margin-`, `padding-` and `border-` with `block-start`, `block-end`, `inline-start`, `inline-end` (a border's also with `-width`, `-style`, `-color`) are top, bottom, left and right (the inline ones right and left under `direction: rtl`), and `border-inline` and `border-block`, with their `-width`, `-style`, `-color`, the left and right sides and the top and bottom ones; `inset-block-start` and the three others are `top`, `bottom`, `left`, `right`; `inline-size` and `block-size`, with their `min-` and `max-`, are `width` and `height`, `overflow-inline` and `overflow-block` are `overflow-x` and `overflow-y`, as `overscroll-behavior-inline` and `-block` are its `-x` and `-y`; `scroll-padding-` and `scroll-margin-` with a side's logical name are those of `margin-`, with `scroll-padding-inline`, `-block` and `scroll-margin-inline`, `-block` for two sides; `border-start-start-radius` and the three others are the corners from the top left (from the top right under rtl).
- `margin-inline`, `margin-block`, `padding-inline`, `padding-block`, `inset-inline` and `inset-block` take one value for both sides or two, start then end.
- In vertical lines (below) each is turned with the lines: the block sides are the right and left in `vertical-rl` and `sideways-rl`, the left and right in `vertical-lr` and `sideways-lr`, the inline sides the top and bottom (the bottom and top in `sideways-lr`, swapped again under rtl), and `inline-size`, `overflow-inline` and their kin are the height's and `overflow-y`. ui's sheet gives `p`, the headings, the lists, `blockquote`, `figure`, `hr`, `pre`, `fieldset` and `legend` Chrome's logical margins and paddings, so they turn too.

### Writing modes

`writing-mode` lays a box's lines down it ([decision 0176](../99-decisions/0176-vertical-writing-modes-are-laid-out-turned-into-their-own-frame.md)): `vertical-rl` and `sideways-rl` stack them from its right, `vertical-lr` from its left, their glyphs turned a quarter clockwise, and `sideways-lr` stacks them from its left running up, turned anticlockwise; `horizontal-tb` is the default, and the SVG names `lr`, `lr-tb`, `rl`, `rl-tb`, `tb` and `tb-rl` are read as Chrome reads them.

- Everything a box holds turns with it: blocks stack across, margins collapse, floats, flex rows and grid columns run along the lines, tables, columns, positioned boxes, `position-area`, `anchor()` and scrollers (a `vertical-rl` one starts at its right, `doc.Scroll(n)` below zero once scrolled left) land where Chrome puts them.
- A box of another writing mode than its parent's is an orthogonal flow: its lines are as long as its container's definite height, else the viewport's, and in a block it is as wide as its lines take; an inline element of another writing mode is an inline-block, and the root's writing mode turns the viewport: the root takes `body`'s writing mode and `direction`, as Chrome's, and a viewport that scrolls (`ui.ScrollingViewport()`) scrolls a `vertical-rl` page from its right edge leftwards, `doc.Scroll(doc.HTML())` below zero, a `vertical-lr` one from its left; Home, End, Space and the page keys (but on macOS, where Page Down pages down as Chrome there) move along its blocks, and `ScrollToStart` puts an element's block start at the viewport's ([decision 0221](../99-decisions/0221-a-vertical-root-scrolls-its-viewport-along-its-blocks.md)).
- An absolutely positioned box whose containing block is outside a box of another writing mode (a box of `vertical-rl` in a page of horizontal lines) is placed in that block's writing mode, its static place aligned as its parent's lines and blocks run ([decision 0204](../99-decisions/0204-a-positioned-box-is-laid-out-in-its-containing-blocks-frame.md)).
- A picture (an `img`, an `svg`, a `canvas`, an `iframe`) takes its natural size in its own writing mode, wherever it is placed: a picture of `horizontal-tb` on a vertical line, or one positioned out of a vertical box, stands as it was drawn ([decision 0212](../99-decisions/0212-a-picture-takes-its-natural-size-in-its-own-writing-mode.md)); positioned, its `min-` and `max-` sizes carry through its ratio as an inline picture's, and an `aspect-ratio` alone keeps its natural inline size and sets its block size.
- `text-orientation` stands the characters of vertical lines: `mixed` (the default) stands those Unicode's vertical orientation (UAX #50) doesn't turn, the CJK scripts, fullwidth forms, emoji, ©, §, ± and their kin, and turns the rest, `upright` stands every one, `sideways` turns every one ([decision 0180](../99-decisions/0180-characters-stand-by-uax-50-in-their-faces-vertical-metrics.md)).
- A character standing is drawn in its face's glyph for vertical lines where the face has one (`vert`: the CJK brackets turned, the ideographic comma and full stop moved to the top right), and takes the advance its face's `vmtx` gives it down the line, its baseline where `VORG` or its top side bearing puts it; a face without vertical metrics gives it its ascent and descent.
- The face is the one that draws the character: a later family of the list or the fallback gives its own metrics, as in Chrome ([decision 0210](../99-decisions/0210-marks-of-vertical-lines-are-measured-in-their-flow-and-a-fallback-stands-by-its-own-metrics.md)).
- The inline boxes of a vertical line whose text may stand (`mixed`, `upright`) align on the central baseline, the middle of each one's ascent and descent, an inline-block without lines on the middle of its margin box, an inline table on its first row's baseline, the bottom of its lowest cell's content box (the left in `vertical-rl`) when no cell of the row stands on a baseline, as Chrome's; `sideways` lines keep the alphabetic one.
- `text-combine-upright: all` sets an inline element's text across one em of its line, pressed into it when wider, as a date's digits in Japanese.

```css
.novel { writing-mode: vertical-rl; height: 30em; }
.date { text-combine-upright: all; }
```

### Right to left

`direction: rtl`, or the `dir` attribute (`ltr`, `rtl`, `auto` read from the text, a `bdi` as `auto`), turns what starts an element's inline axis to its right, as in Chrome ([decision 0128](../99-decisions/0128-right-to-left-is-a-mirror-of-the-layout-and-bidi-orders-each-line.md)): lines start on the right (`text-align: start` and `end` follow it, `justify` ends there too; `text-indent` takes room on the right), a block narrower than its container stands on its right, the logical properties name the other side, a list item's marker stands on its right, a flex row's main start and a column's cross start are on the right, a grid's, a table's and a multi-column container's columns run from the right, a collapsed table border is resolved from the start side of each cell, an absolutely positioned box's static place is on the right, and a scroller's vertical bar stands on its left.

- A box too wide for its container and a line too long for its box overflow the left, and a scroller starts at its right end: `doc.Scroll(n)` is then zero there and below zero once scrolled left, as Chrome's `scrollLeft` ([decision 0146](../99-decisions/0146-a-right-to-left-scroller-scrolls-from-zero-to-below-it.md)).
- `text-overflow: ellipsis` cuts a line at its left, a select holds its arrow on its left, and a field's text and caret stand from its right.
- Logical properties in `@keyframes` and `transition-property` move the side the element's direction gives them. ui's sheet gives `dir` its direction and a `bdo` and the block elements their `unicode-bidi`, as Chrome's.

Each line is ordered by the Unicode Bidirectional Algorithm: Hebrew and Arabic letters are shown right to left among others, numbers and brackets take their place as UAX #9 says, every character with a mirrored glyph (brackets, `<`, `≤`, `«`…) drawn as it, and an inline element's `unicode-bidi` (`embed`, `isolate`, `bidi-override`, `isolate-override`, `plaintext`) opens and closes its part of the text as the bidi controls would; a block of `unicode-bidi: plaintext` takes its direction from its text, each paragraph its own, so a line after a forced break may start on the other side. An inline element's margin, border and padding stay on the side its own direction gives them. Text is not shaped: Arabic shows each letter in its own form.

```css
.chat { direction: rtl; }
.chat .name { unicode-bidi: isolate; }
```

## What ui refuses

What ui refuses on purpose is below; what it does not do yet is in [What is missing](10-missing.md).

| Refused | Use |
|---|---|
| `text-decoration: wavy`, `blink` | solid, double, dotted or dashed |
| `word-wrap`, `grid-gap`, `grid-row-gap`, `grid-column-gap` | `overflow-wrap`, `gap`, `row-gap`, `column-gap`; under `ui.BrowserSheets()` they are read as those, as Chrome does |
| `zoom` | `transform: scale()` |
| `clip-path: url()` | a basic shape: `polygon()` or `path()` for an SVG `clipPath`'s outline |
| `filter: url()`, `backdrop-filter: url()` to another file | a `filter` element in an `svg` element of the page, named `url(#id)` |
| `mix-blend-mode: plus-darker`, as Chrome refuses it | the other blend modes |
| `initial-letter-align`, as Chrome refuses it | the drop cap aligned on its capitals, as `initial-letter` sets it |
| at-rules but `@import`, `@namespace`, `@font-face`, `@media`, `@container`, `@scope`, `@keyframes`, `@starting-style`, `@counter-style` and `@position-try` | not supported |

## Anchor positioning

An absolutely or fixed positioned box can be placed against another element, its anchor, as in Chrome ([decision 0173](../99-decisions/0173-anchors-are-read-from-the-last-layout-and-laid-out-again-until-they-settle.md)).

- `anchor-name: --menu-button` names an element; `position-anchor: --menu-button` makes it a box's default anchor.
- `anchor(<side>)` in `top`, `right`, `bottom` or `left` is that side of the anchor (`top`, `bottom`, `left`, `right`, `start`, `end`, `self-start`, `self-end`, `inside`, `outside`, `center` or a percentage), measured as the inset is, and `anchor-size(width)` in a size, a margin or an inset is its size (`width`, `height`, `block`, `inline`, `self-block`, `self-inline`, or the property's own axis without one).
- Both work inside `calc()` and take a name first (`anchor(--hint bottom)`) and a fallback after a comma for when the anchor is missing; without one the property is `auto`.

```css
.button { anchor-name: --save; }
.tip { position: absolute; position-anchor: --save; top: anchor(bottom); left: anchor(center);
  width: anchor-size(width); position-try-fallbacks: flip-block; }
.menu { position: fixed; position-anchor: --save; position-area: bottom span-right; }
```

`position-area` places the box in a cell of the 3×3 grid the anchor's edges cut the containing block into, one or two keywords (`top`, `bottom`, `left`, `right`, `center`, `span-left`, `span-all`, `start`, `block-end`, `x-start`, `self-inline-end`…): the cell is the box's containing block, its auto insets and margins 0, and it aligns towards the anchor, centred in the anchor's own track and on the anchor across all three (`justify-self` and `align-self` say otherwise; one inset auto aligns it to the other). `anchor-center` centres a box on its anchor, as wide as the containing block allows on both sides of it. An overflowing box is kept in its containing block.

When the box's margin box overflows the inset-modified containing block, `position-try-fallbacks` tries the next option, in order, and the box takes the first that fits, else its own style: `flip-block`, `flip-inline` and `flip-start` (and `flip-x`, `flip-y`) mirror its insets, margins, sizes, alignment and the sides its `anchor()`s read; `--name` takes the declarations of an `@position-try --name { … }` rule (insets, margins, sizes, self-alignment, `position-anchor` and `position-area`, without `!important`) over its own, flips after it; a `position-area` value takes that area. `position-try-order: most-width` or `most-height` (and `most-inline-size`, `most-block-size`) tries the options with the most room first; `position-try` is the shorthand.

The anchor of a name is the last element of that name laid out before the box: under its containing block, not under the box itself, and not positioned in the same containing block after it. `anchor-scope` (`all` or names) keeps names to an element's subtree. A box follows an anchor a scroller moves, trying its fallbacks again, and `position-visibility` (`anchor-visible`, the default, `no-overflow`, `always`) hides it while its anchor is scrolled or clipped out of sight, or while it overflows. An anchored box can anchor another.

### Popovers

An element with the `popover` attribute is hidden until shown: `doc.ShowPopover(n, source)`, `doc.HidePopover(n)`, `doc.TogglePopover(n, source)`, or a click on a button whose `popovertarget` is its id (`popovertargetaction`: `toggle`, `show` or `hide`). A form's submit button only sends the form: give it `ui.Type("button")` to show a popover.

- Shown, it matches `:popover-open`, joins the top layer over the page and modal dialogs shown before it, and is `position: fixed`, centred, with Chrome's border, padding and colours.
- `popover` or `popover="auto"` is light-dismissed: a press outside it (and outside the button that showed it) or Escape hides it (in a page for browsers, `ui.BrowserSheets()` with `ui.ScrollingViewport()`, as the press comes up, where it went down outside too, and not by a button that names it), and showing another auto popover hides those it isn't nested in (shown from inside them); `hint` hides the other hints only, and `manual` stays until hidden.
- Each show and hide is a `Toggled`.
- The element that showed a popover is its implicit anchor: `position-area` (or `position-anchor: auto` with `anchor()`) places a menu under its button.

```go
open := html.Button(ui.Attr("popovertarget", "menu"), ui.Text("Options"))
menu := html.Div(ui.ID("menu"), ui.Attr("popover", ""), css.Style("position-area: bottom span-right"), items)
```

## Animations

Decision [0114](../99-decisions/0114-animations-run-on-transitions-clock-over-the-cascade.md).

```css
@keyframes in { from { opacity: 0; transform: translateY(8px) } }
@keyframes spin { to { transform: rotate(360deg) } }
.card { animation: in 250ms ease-out both; }
.spinner::before { content: ""; animation: spin 1s linear infinite; }
```

In Go, `style.Keyframes` names the frames, `style.Animation` runs them, and the sheet holds them:

```go
pulse := style.Keyframes("pulse",
	style.Frame(0, style.Opacity(1)),
	style.Frame(0.5, style.Opacity(0.4)),
	style.Frame(1, style.Opacity(1)),
)
low := style.Rule(selector.Class("low"), style.Animation(
	style.AnimationPart{
		Keyframes:  pulse,
		Duration:   0.8,
		Iterations: float32(math.Inf(1)),
	},
))
sheet := style.Sheet("hud", low).WithKeyframes(pulse)
```

An animation whose frames no sheet of the Document holds runs nothing, with a warning, but in a page's own sheets.

An `@keyframes` rule (`@-webkit-keyframes` under `ui.BrowserSheets()`) names keyframes at `from`, `to` and percentages, a list of them sharing a block; the last rule of a name wins, one inside an `@media` while its query holds.

- An element runs it once its name is in `animation-name`, with every longhand and the `animation` shorthand: `animation-duration`, `-timing-function` (any easing `transition` takes, `steps()` included, and a keyframe's own for the interval it begins), `-delay` (a negative one starts partway), `-iteration-count` (a number or `infinite`), `-direction`, `-fill-mode` and `-play-state`.
- A later name wins a property over an earlier one, unless `animation-composition` (not part of the shorthand; a keyframe may set its own) has it `add` its values to what is under it, the element's own or an earlier animation's, or `accumulate` them: lengths, numbers and colours sum either way; `transform`, `box-shadow` and `filter` lists are put after the one under with `add`, and summed function by function with `accumulate` when the two lists hold the same functions ([decision 0131](../99-decisions/0131-discrete-values-and-composition-move-as-chromes.md)).

Each property runs on the keyframes that set it; a missing 0% or 100% is the element's own value.

- A keyframe is computed on its element as Chrome does, so `var()`, `em` and `currentColor` in it are the element's, and follow it when its style changes. An `em`, `ch` or `lh` in it is of the font as the element shows it at that moment, also when an animation moves the font; a missing first or last keyframe is the element's value without its animations.
- Each property interpolates as in Chrome, by its type ([decision 0122](../99-decisions/0122-each-longhand-declares-how-it-animates-in-the-properties-table.md)): lengths and percentages by computed value, a mix of the two as `calc()` (`width`, `height`, their `min-` and `max-`, `top`, `right`, `bottom`, `left`, margins, paddings, `flex-basis`, the gaps, `text-indent`, `vertical-align`, `column-width`, `text-decoration-thickness`), numbers (`flex-grow`, `flex-shrink`, `font-size`, `letter-spacing`, `line-height` with one of its kind), integers rounded halves up (`z-index`, `order`, `column-count`, `orphans`, `widows`), `font-weight` in quarters, widths snapped to device pixels as every border width is (`border-*-width`, `outline-width`, `outline-offset`, `column-rule-width`: whole points on a display of one pixel a point, halves on one of two), `border-spacing` kept down to a 64th of a device pixel, as Chrome 159 keeps it ([decision 0279](../99-decisions/0279-chrome-159s-computed-values-are-followed-where-they-follow-the-spec.md)), pairs (`border-*-radius`, `transform-origin`), `translate`, `rotate` and `scale` as their own types (lengths, an angle, factors; `none` as `0px`, `0deg` and `1`; added or accumulated they sum, the angles too, and a scale multiplies), `transform` lists function by function as far as they start alike, the shorter padded with identity functions, and as matrices from the first that differ (decision 0219), positions and sizes, an offset from the end edge as `calc(100% - x)` (`background-position` and `background-size` item by item, their lists repeated to a common length, `mask-position`, `mask-size`, `object-position`), shadows (`box-shadow`, `text-shadow`, the shorter list padded with transparent ones), `aspect-ratio` by its logarithm, grid tracks of the same shape (`grid-template-columns`, `-rows`, their line names flipping halfway, a `subgrid` flipping), two basic shapes alike of `clip-path`, `filter` lists function by function, `border-image-slice` and `-width`, and every colour.
- A keyword (`auto`, `normal`, `none`, `cover`) only interpolates with itself, but in a size (`width`, `height`, their min and max, `flex-basis`) under `interpolate-size: allow-keywords` (inherited, as on `:root`) a size keyword interpolates with a length as `calc-size()` of it, and a `calc-size()` interpolates with a length or one of its basis whatever `interpolate-size` says, so an accordion's `height` moves from `0` to `auto` and back (`interpolate-size` itself never moves); against anything else the property flips halfway through the interval, as every other property does, and `visibility` shows all along while one end is visible.
- `display` animates too: it flips halfway, but from or to `none` the other value shows all along, so the element keeps its box through the interval.
- Colours, `opacity`, `transform`, `translate`, `rotate`, `scale`, `box-shadow`, `clip-path` and `filter` only repaint; the rest restyle the element, and lay it out again where layout reads them, an `em` of the element following its moving `font-size`.
- Beside a transition of the same property the animation shows, as in Chrome. What it changes as it begins, goes on, ends or is taken away starts no transition: the property goes to the element's own value at once. A transition that ran before it goes on under it, and shows again after.
- An `!important` declaration of the element wins over its animations, and one in a keyframe is dropped with a warning, as Chrome ignores it; the animation and transition properties don't animate, with a warning.
- Custom properties animate in keyframes, and transition when `transition-property` names them (`all` leaves them out, as in Chrome): a registered one (`@property`) interpolates as its type, item by item in a list of as many, `currentColor` as the colour the element shows, its animations and transitions counted, a `<transform-list>` function by function when both lists have the same, the shorter filled with functions that change nothing, and under `animation-composition` adds up as that type does, a value its syntax refuses or that reads itself adding to nothing; the rest, and every unregistered one, flip halfway, a transition of them running only under `transition-behavior: allow-discrete`.
- What reads them with `var()` follows.

A transition runs on any of those properties `transition-property` names, a shorthand standing for its longhands, between two values that interpolate; between two that don't, the new one shows at once, as in Chrome, unless the entry has `transition-behavior: allow-discrete` (also a word of the `transition` shorthand): then it flips halfway, and `display` keeps the box all along, so `transition: opacity 0.3s, display 0.3s allow-discrete` fades an element out before it goes to `none`. A name no property has is kept and moves nothing, as in Chrome; a sheet that is not read as a browser's warns of it, as it is most often misspelt.

- An element that showed no box (its first style, or one out of `display: none`) transitions nothing, unless an `@starting-style` rule matches it: its transitions then start from the style those rules give it, which fades an element in as it appears.
- An element taken out of the page and put in again, there or elsewhere, transitions nothing either, nor does what it holds: it has no style while it is out, as in Chrome. `n.Append` and `n.InsertBefore` take it out first, so moving it counts.
- A child's own transition of a value it inherits runs to its parent's end value, whatever the parent's transition shows meanwhile.
- `TestInterpolationMatchesChrome` moves fifty properties by keyframes and by transitions and compares them with Chrome's at four times.

An animation starts when its name enters the element's list and keeps its time while the other longhands change; it stops when the name leaves, when the element or one above it is `display: none` or taken out, and starts over when the name comes back.

- It runs on the World's real time, as transitions do, so `RunFrames` steps it the same in a test and a capture, in a paused game too.
- Each one tells what it did as World events, `ui.AnimationStarted`, `AnimationIterated`, `AnimationEnded` and `AnimationCanceled`, and to the element's callbacks `ui.OnAnimationStart`, `OnAnimationIteration`, `OnAnimationEnd`, `OnAnimationCancel`, which don't bubble.
- A Document with `ui.ReducedMotion()`, or given the system's [preferences](#the-users-preferences) where the user asked to reduce motion, answers `prefers-reduced-motion: reduce`, where a page stops its motion itself, as in a browser.
- `TestAnimationsMatchChrome` compares ten animations with Chrome's paused at five times.

## Pseudo-elements

A pseudo-element ends its selector, after any compound: `.card:hover::before`, `nav ul li:nth-child(2)::before`, `ol > li::marker`. It counts as a type selector in the specificity. `:before`, `:after` are read as the two-colon forms, as Chrome reads them ([decision 0089](../99-decisions/0089-a-generated-box-is-a-node-of-its-element.md)).

`::before` and `::after` make a box inside their element, before its first child and after its last, once their `content` is something other than `none` or `normal`. The box takes any property an element takes: a display, a position, a float, a place in a flex or a grid, backgrounds, transforms, transitions, animations. It inherits from its element. It is no element: no selector matches it, `ByID`, `Children()` and automation never see it, its text is not selected or translated, and a click on it is a click on its element. The elements Chrome gives none have none (`img`, `br`, text fields, `textarea`, `select`, `canvas`), and neither have `table` and a table's row groups and rows, which ui lays out whole. It is sized as the Document's elements are: by its border box, or by its content under `ui.BrowserSheets()`.

![A journal's contents: chapters numbered I and II, their parts 1.1 to 2.2, a page count after the first title, an orange bar down the right side, a note with a plus for its marker and a quotation in guillemets](generated.png "ember · generated")

```css
#contents { position: relative; counter-reset: chapter; }
#contents::before { content: ""; position: absolute; top: 0; right: 0; width: 6px; height: 100%; background-color: #e0a040; }
#contents h4 { counter-increment: chapter; }
#contents h4::before { content: counter(chapter, upper-roman) ". "; }
#contents h4[data-pages]::after { content: " · " attr(data-pages) " pages"; }
#contents ul li::marker { content: "+ "; }
```

In Go, the parts of `content` are a list, each counter a name and a number, and `quotes` its marks two by two:

```go
style.Rule(selector.Tag("h4"), style.CounterIncrement(style.Count("chapter", 1)))
style.Rule(selector.Tag("h4").Before(), style.Content(style.ContentOf(
	style.CounterText("chapter", style.ListUpperRoman),
	style.Text(". "),
)))
```

```
go run ./examples/92-ui-kit -element generated
```

| `content` | |
|---|---|
| `"text"` | a string; several values side by side are joined |
| `attr(name)` | the element's attribute, empty without it; it follows the attribute |
| `url(picture.png)` | the picture at its own size, an inline box |
| `counter(name)`, `counter(name, style)` | the counter's value, in a list style (`decimal` by default; `none` is no counter style, so it is refused, where Chrome takes it) |
| `counters(name, "separator")`, `counters(name, "separator", style)` | every counter of that name from the outermost in, joined |
| `open-quote`, `close-quote`, `no-open-quote`, `no-close-quote` | a quotation mark of `quotes` at the depth, and one level deeper or back |
| `<values> / "alternative text"` | the values; the alternative text is read and not used |
| `none`, `normal` | no box |

On an element itself, `content: url(picture.png)` alone replaces the element by the picture, sized as an `img` (its children are not shown), as Chrome does; any other `content` there is read and does nothing. A form control, a frame and a canvas keep their own look.

A checkbox and a radio take `::before` and `::after`, laid out in their box from its top and past it as in Chrome. So do a range, a progress bar and a meter, among their parts as Chrome lays them out ([decision 0184](../99-decisions/0184-a-controls-generated-content-is-laid-out-round-a-box-of-its-parts.md)): a progress's or a meter's on lines above and below its bar, overflowing its box, its last line giving it its baseline; a range's at the start and the end of a row, the track between them, the range keeping its baseline at its bottom. Text fields take none, as in Chrome.

### Lists and counter styles

`list-style-type` is `none`, `disc`, `circle`, `square`, a string (`"→ "`, written as it is), a counter style's name or `symbols()`; `list-style-image: url(dot.png)` shows the picture at its own size in place of the type, its bottom on the first line's baseline and its right edge 7 points before the item's content, unless `::marker`'s `content` says otherwise.

- A gradient there is a square half the font's ascent wide, as Chrome sizes a picture of no size of its own.
- `list-style-position: inside` makes the marker the first inline box of the item's first line, as Chrome lays it: its text as wide as it is written, a picture with 7 points after it, a bullet with the font's size after it; an item that starts with a block, or holds nothing, has the marker on a line of its own, and a marker in a bigger font grows its line.
- In a right-to-left item the marker stands at the right, inside as outside: its text written as that direction orders it (`1. ` drawn as ` .1`), a bullet or a picture inside at the right end of its room.
- A picture fetched off the frame (`ui.FetchImages`) has a bullet stand in for it until it lands, then the item laid out again.
- The `list-style` shorthand takes a position, a type and a picture, in any order.

A counter style writes a number for markers and for `counter()` and `counters()`.

- Every style CSS Counter Styles predefines is there: `decimal`, `decimal-leading-zero`, `lower-roman`, `upper-roman`, `lower-alpha` and `lower-latin`, `upper-alpha` and `upper-latin`, `lower-greek`, `armenian` and its two cases, `georgian`, `hebrew`, the digits of `arabic-indic`, `bengali`, `cambodian`, `khmer`, `devanagari`, `gujarati`, `gurmukhi`, `kannada`, `lao`, `malayalam`, `mongolian`, `myanmar`, `oriya`, `persian`, `tamil`, `telugu`, `thai` and `tibetan`, `cjk-decimal`, `cjk-earthly-branch`, `cjk-heavenly-stem`, `hiragana`, `hiragana-iroha`, `katakana`, `katakana-iroha`, the bullets, and the complex ones written by their algorithm (decision [0154](../99-decisions/0154-complex-counter-styles-inside-markers-and-scroll-state-follow-chromes-algorithms.md)): `japanese-informal` and `japanese-formal` from -9999 to 9999 as the spec writes them, `simp-chinese-informal`, `simp-chinese-formal`, `trad-chinese-informal`, `trad-chinese-formal`, `cjk-ideographic`, `korean-hangul-formal`, `korean-hanja-informal` and `korean-hanja-formal` for any number, in groups of four digits (万, 億…) as Chrome writes them, and `ethiopic-numeric`.
- A name nothing defines writes as `decimal`.
- `symbols(cyclic "*" "†")` is a style of its own made in place, for `list-style-type` and `counter()`: a system (`symbolic` when none is given, `cyclic`, `numeric`, `alphabetic` or `fixed`) and strings, no prefix and a space after; a picture as a symbol is refused, as Chrome refuses it.
- A list item's marker is the style's prefix, the number written, then its suffix (`". "` for decimal); `counter()` writes the number alone.

`@counter-style name { … }` defines one, or redefines a predefined one but `decimal`, `disc`, `circle`, `square` and the disclosure triangles, which are dropped with a warning, as in Chrome:

| Descriptor | |
|---|---|
| `system` | `cyclic`, `numeric`, `alphabetic`, `symbolic` (the default), `additive`, `fixed [first]`, or `extends name`, every descriptor not given taken from that style |
| `symbols` | strings or names; `alphabetic` and `numeric` take two at least. No pictures |
| `additive-symbols` | `weight symbol` pairs, the weights going down |
| `prefix`, `suffix` | around a marker's number (`""` and `". "`) |
| `negative` | the sign before and after a number below 0 (`"-"`) |
| `range` | `auto`, or pairs of bounds, `infinite` for none; out of it the fallback writes the number |
| `pad` | `3 "0"`: as many symbols before a shorter number |
| `fallback` | the style a number it can't write goes to (`decimal`) |
| `speak-as` | read, and nothing is spoken |

```css
@counter-style paren { system: extends lower-alpha; prefix: "("; suffix: ") "; }
@counter-style tally { system: additive; additive-symbols: 5 "V", 1 "I"; suffix: ": "; }
ol.steps { list-style: paren; }
ul.todo { list-style: url(box.png); }
```

### Counters

`counter-reset: name [value]` makes a counter on an element (0 by default), for its siblings after it and their descendants, unless its parent has one of that name: then it nests in it for the element's own descendants alone, as Chrome and CSS Lists' inheritance of counters have it ([decision 0191](../99-decisions/0191-markers-are-numbered-apart-from-the-list-item-counter.md)), `counter-increment: name [value]` adds to the nearest one (1 by default) and `counter-set: name [value]` sets it; each takes several, or `none`. A counter of the same name made deeper nests inside the outer one, which `counters()` writes whole. A counter used where none was made is made there, at 0. `counter-reset: reversed(name)` is refused, as Chrome 157 refuses it; a reversed `ol` counts down all the same.

```css
body { counter-reset: chapter; }
h2 { counter-increment: chapter; counter-reset: section; }
h2::before { content: "Chapter " counter(chapter, upper-roman) ": "; }
h3 { counter-increment: section; }
h3::before { content: counter(chapter) "." counter(section) " "; }
ol.toc { counter-reset: item; list-style: none; }
ol.toc li { counter-increment: item; }
ol.toc li::before { content: counters(item, ".") " "; }
```

A list numbers its items with the same counters: `ol`, `ul` and `menu` reset `list-item`, each list item adds one (takes one off in a `reversed` list), and `counter(list-item)` reads it. A sheet may set or reset `list-item` as any other counter; a list or an item whose own `counter-reset`, `counter-increment` or `counter-set` names it gets nothing implicit. Markers are numbered apart, as Chrome numbers them ([decision 0191](../99-decisions/0191-markers-are-numbered-apart-from-the-list-item-counter.md)): from `start`, a `reversed` list's from its number of items, an item's `value` numbering its marker alone, and an item's own `counter-set` or `counter-increment` of `list-item` read for its marker too. So a reversed `ol` with no `start` counts `counter(list-item)` down from 0 beside markers counting down to 1, as Chrome does when it first counts.

### Quotes

`quotes` (inherited) lists pairs of strings, an opening and a closing mark for each depth, the last pair serving any deeper; `auto` (the default) is `“ ” ‘ ’`, and `none` writes no mark. `q` has its marks from the user-agent sheet, `q::before { content: open-quote }` and `q::after { content: close-quote }`, so a sheet restyles or removes them as any generated box.

### `::marker`

`::marker` styles a list item's marker, and `::before::marker` and `::after::marker` those of a generated box that is a list item: `color`, the font properties, `letter-spacing`, `word-spacing`, `text-transform`, `text-shadow`, `quotes` (for an `open-quote` or a `close-quote` in its content), and `content`, a string, a counter or an `attr()` that replaces the bullet or the number.

- Its `line-height` pushes the item's first line down to hold the marker's top, its bottom left to overflow, as Chrome places an outside marker.
- `white-space` and `overflow-wrap` are read and, as in Chrome, change nothing: a marker keeps its spaces and stays on one line.
- Its `cursor` shows over it, a bullet's or a picture's over its box on the line (a bullet and a point either side, the marker's line high), as Chrome's; with no `color` of its own it follows its item's colour transition.
- Any other property is refused with a warning, as Chrome ignores it.

### `::first-line` and `::first-letter`

`::first-line` styles what a block container (a block, a list item, an inline block, a table cell or caption) shows on its first line: `color`, the font properties and `line-height`, `letter-spacing`, `word-spacing`, `text-transform`, `text-decoration`, `text-shadow`, `-webkit-font-smoothing` and the backgrounds, drawn behind the line's text.

- The line is broken in those styles, so a larger font puts fewer words on it.
- The inline elements on the line inherit from it, so `span { font-size: 0.75em }` there is three quarters of the first line's size, and a block's first child block, when nothing comes before it, has its first line styled too.
- A `box-shadow` is drawn round the line's box, under its background, and `visibility: hidden` hides the line, its background and what is on it, but an element there that is `visibility: visible`; `opacity` and `vertical-align` are read and, as in Chrome, change nothing.
- A block sized to its content (a float, `width: min-content`, an inline block) is measured as Chrome measures it, every line in the first line's styles ([decision 0188](../99-decisions/0188-a-styled-first-line-measures-its-whole-block.md)), and the margins, borders and padding in `em` of the inline elements on the first line are of its font.

`::first-letter` is a box round the first letter of a block's first line, with the punctuation before and after it (`"W` of `"Well,"`), wherever that letter is: in an inline element, in `::before`'s text, in the first child block. It takes what `::first-line` takes, and margins, padding, borders, their radii and `float`: a floated letter is a drop cap, the lines going round it. It inherits from the element its letter is in. Under `white-space: pre` or `pre-wrap` the spaces before the letter go into its box, at its size; a translated text gives the letter of what the translation says; and a press or a drag on the letter places the caret in its text, as on the rest of it. A picture, a control, an inline block, a `br` or a block without text (an empty `div`, an `hr`) before any text leaves the block none, as in Chrome.

`initial-letter` on a `::first-letter` makes the drop cap as Chrome does, without sizing it by hand: `initial-letter: 3` sizes the letter so its capitals reach from the cap height of the first line to the baseline of the third, floats it at the start of the line, its box as wide as the letter's ink and as tall as its capitals, and the lines beside it go round. A second value is the line its baseline sits on: `3 2` raises it a line above the first, which moves down to make room, `2 raise` is `2 1`, and `drop`, the default, is the size rounded down, as Chrome 158: `2.5` sinks two lines and rises half a line above the first. Its padding, borders and margins go round that box. It inherits `text-indent`, which moves it once with the line and once more in its own box.

In vertical text the drop cap is the horizontal one turned, in every writing mode: its capitals reach across the lines from the side the blocks start on, and its box runs down the line as far as its ink, a letter turned with the line by its width, one standing upright (an ideograph, or any letter under `text-orientation: upright`) by its height in its room ([decision 0223](../99-decisions/0223-a-vertical-drop-cap-is-the-horizontal-one-turned-and-an-element-is-never-one.md)). As in Chrome, `initial-letter` on an element, the first span or picture of a block included, is read and changes nothing: make the drop cap from the block's `::first-letter`. `initial-letter-align` is refused, as Chrome refuses it.

```css
article p:first-of-type::first-letter { float: left; font-size: 3.2em; line-height: 1; margin: 2px 6px 0 0; }
article p:first-of-type::first-line { font-weight: 700; letter-spacing: 1px; }
```

### Every pseudo-element

Every pseudo-element Chrome reads is here (`TestChromeReadsThePseudoElementsOfTheTable` asks Chrome). One that matches nothing is read, so its rule is valid and says nothing, and styles nothing: ui has no such part.

| Pseudo-element | In ui |
|---|---|
| `::before`, `::after` | a generated box, every property |
| `::marker` | the list item's marker (above) |
| `::first-line`, `::first-letter` (and `:first-line`, `:first-letter`) | a block's first line and letter (above) |
| `::placeholder` | an empty field's placeholder: `color`, `opacity` |
| `::selection` | selected text, in a page and in a field: `background-color`, `color`, `text-shadow`, `text-decoration` and `-webkit-text-stroke` (the selected glyphs filled in its `color`: its `-webkit-text-fill-color` is read and, as in Chrome, unused); `::selection:window-inactive` while the window is inactive ([Selecting text](#selecting-text)) |
| `::backdrop` | behind a modal dialog or a popover shown: `background-color`, `opacity`; a popover's is clear by default and takes no pointer |
| `::file-selector-button` | matches nothing: ui has no file input |
| `::details-content` | matches nothing: a details' content has no box of its own |
| `::part()`, `::slotted()` | matches nothing: no shadow trees |
| `::highlight()`, `::spelling-error`, `::grammar-error`, `::target-text`, `::search-text` | matches nothing: no highlights, no spelling, no find in page |
| `::cue`, `::cue()` | matches nothing: no video captions |
| `::view-transition`, `::view-transition-group()`, `::view-transition-image-pair()`, `::view-transition-old()`, `::view-transition-new()`, `::view-transition-group-children()` | matches nothing: no view transitions |
| `::scroll-marker`, `::scroll-marker-group`, `::scroll-button()`, `::column` | matches nothing: no scroll markers or buttons, a column is no box |
| `::checkmark`, `::picker()`, `::picker-icon` | matches nothing: a select is drawn whole |
| `::permission-icon` | matches nothing: no permission element |
| `::-webkit-scrollbar`, `::-webkit-scrollbar-track`, `::-webkit-scrollbar-track-piece`, `::-webkit-scrollbar-thumb`, `::-webkit-scrollbar-button`, `::-webkit-scrollbar-corner`, `::-webkit-resizer` | a scroll container's styled bars and resizer (above, beside `overflow`) |
| `::-webkit-slider-container`, `::-webkit-slider-runnable-track`, `::-webkit-slider-thumb`, `::-webkit-progress-inner-element`, `::-webkit-progress-bar`, `::-webkit-progress-value`, `::-webkit-meter-inner-element`, `::-webkit-meter-bar`, `::-webkit-meter-optimum-value`, `::-webkit-meter-suboptimum-value`, `::-webkit-meter-even-less-good-value` | the parts of a range, a progress and a meter ([below](#controls-drawn-from-their-css)) |
| any other vendor's (`::-webkit-inner-spin-button`, `::-moz-focus-inner`…) | refused; under `ui.BrowserSheets()` as the [vendor tables](#vendor-prefixes) say |
| any other name | refused: unknown, as Chrome drops the rule |

A pseudo-element's rule that sets a property it does not take keeps its other declarations and warns of that one. Nothing may follow a pseudo-element that styles something: `::before:hover` and `li::marker::before` are refused as Chrome refuses them; `::before::marker` and `::after::marker` are read as Chrome reads them, and so is `::selection:window-inactive`, the one pseudo-class after a pseudo-element; `:window-inactive` elsewhere matches nothing, as in Chrome. What Chrome lets follow `::part()`, `::slotted()`, `::file-selector-button` and `::details-content` (`::file-selector-button:hover`) is read, and matches nothing as they do.

## Selecting text

![A letter on a dark panel, selected in orange from the middle of its first paragraph to the middle of its second](selection.png "ember · selection")

```css
#letter { user-select: text; }
#letter ::selection { background-color: #e0a040; color: #1d2129; }
#letter code { user-select: all; }
#letter .seal { user-select: none; }
```

```
go run ./examples/92-ui-kit -element selection
```

`user-select` says whether a selection takes an element's text ([decision 0090](../99-decisions/0090-a-screens-text-takes-no-selection-until-its-sheet-says-so.md)). It takes Chrome's values: `text`, `none`, `all` (the element whole or not at all: a press on it selects it, a drag into it takes all of it) and `auto`. It is inherited, as in Chrome: an element with no rule takes its parent's, and `auto` set on an element is `text`. ember's sheet has `html { user-select: none }`, so nothing of a game screen is selected by accident, kit's components included; `user-select: text` on the element whose text the player may copy turns it on from there down. Under `ui.BrowserSheets()` the root is `auto`, as a browser's page.

What is selected is copied as Chrome's `Selection.toString()` writes it: the text as drawn, its white space collapsed and its `text-transform` applied, a line break for a `br` and round each block and table row, two after a `p`, a tab between a row's cells; nothing of `user-select: none`, `display: none` or `visibility: hidden` text, of generated content, of a picture or of a field.

- The clipboard gets that text, its no-break spaces as plain ones, and beside it on macOS and Windows the selection's HTML, `doc.SelectionHTML()`: the selected elements and their attributes as the DOM's `Range.cloneContents` writes them, inside the inline elements round the selection, so a paste into an app that reads HTML keeps the bold, the links and the lists ([decision 0162](../99-decisions/0162-a-copy-puts-the-selections-markup-beside-its-text.md)).
- The first letter a `::first-letter` shows is selected and copied with the rest of its text, a tab of text that keeps it in its own room up to its tab stop.

The selection is drawn behind the text, on each line from its first selected character to its last, as high as the line box and no less than the glyphs, and a space wider where it goes on past the line's end, as Chrome draws a selected line break; an empty line it goes past, a `br` alone on its line or one of preformatted text, is marked a space wide from its start.

- A picture wholly inside it is tinted.
- `::selection` sets its `background-color` and the text's `color`, `text-shadow` (the selected text's shadows in place of its own) and `text-decoration` (drawn on the selected text over its own); it is inherited from the parent's `::selection`, so one rule on a container styles what it holds.
- A rule that sets only one of the two colours leaves the other as CSS has it: no background, or the text's own colour.
- With no rule the background is Chrome's on macOS, `#b3d7fe` over white, and the text keeps its colour; a Document given the system's [preferences](#the-users-preferences) takes the colours the system selects in instead.
- A field's own selection takes `::selection`'s `background-color` and `color` too; it is drawn in a stretch per run of the characters it holds, apart where its text runs in both directions, a space wider past a `textarea`'s line break, and the field's caret is hidden while characters are selected, as in Chrome.

While the window the Document shows in is not the focused one (`win.Focused()`, which a test sets with `win.SetFocused`), a selection with no `::selection` colours is greyed as Chrome greys it on macOS, `#dcdcdc` over white (or in the system's own inactive colour), and `::selection:window-inactive` rules hold: the cascade is answered again when the window gains or loses the focus ([decision 0140](../99-decisions/0140-a-documents-window-focus-is-a-state-the-cascade-answers.md)). A double click takes the word under the pointer across the inline elements that cut it, `wo<b>rd</b>` whole, and on Windows the spaces after it too, as Chrome there (the text of fields keeps to the word); a drag past an edge of a scroller scrolls it that way, sideways too.

## Media queries

Decision [0086](../99-decisions/0086-media-queries-are-answered-for-the-documents-viewport.md).

```css
.side { width: 240px; }
@media (max-width: 600px) { .side { width: auto; } }
```

An `@media` rule applies, its `@property` and `@function` rules too, while its query holds for the Document's viewport: the size the Document is laid out in, in its own pixels, so a window 1000 points wide under a `Zoom` of 2 is 500 wide. The rules follow a resize: one that crosses a query's boundary restyles the elements the rules it turns on or off can match, as a sheet added does (the whole Document where such a rule reaches beyond its keys: a selector without an id, a class or a tag, an `@container` or `@scope` rule), and one that crosses none restyles nothing.

| Media queries | |
|---|---|
| `all`, `screen` | hold; `print` and any other type never do |
| `width`, `height`, `aspect-ratio`, `resolution`, each with `min-` and `max-` | the viewport and the window's pixel ratio; lengths in `px`, `em` and `rem` (16px), the other absolute units too, the viewport's (`vw`, `vh`, `vmin`, `vmax`, and their `s`, `l` and `d` forms), the initial font's (`ex`, `ch`, `cap`, `ic`, `lh` and their root ones, measured in the Document's initial family at 16px), and a `calc()`, `min()`, `max()` or `clamp()` of them, as `(max-width: calc(1120px - 1px))` or `(min-width: calc(50vh + 100px))`; ranges as `(width >= 600px)` and `(400px <= width < 900px)` |
| `orientation` | `portrait` when the viewport is as high as wide or higher |
| `device-width`, `device-height`, `device-aspect-ratio` | the screen the window is on, as `win.ScreenSize()` has it; where none is known, the viewport of the outermost Document |
| `hover`, `pointer` | `hover` and `fine`: a mouse; `none` and `coarse` while the pointer last used is a finger on a touchscreen, until the mouse moves (a trackpad's fingers are the mouse's) |
| `any-hover`, `any-pointer` | `hover` and `fine`, and `coarse` too after a finger on a touchscreen; `none` and `coarse` alone on a Document with `ui.TouchOnly()` |
| `prefers-color-scheme` | `light`; [the program's or the system's](#the-users-preferences) |
| `prefers-reduced-motion` | `no-preference`; [the program's or the system's](#the-users-preferences) |
| `prefers-contrast` | `no-preference`; [the program's or the system's](#the-users-preferences): `ui.PrefersContrast(ui.ContrastMore)` (`ContrastLess`, `ContrastCustom`, `doc.SetContrast`) |
| `forced-colors` | `none`; [the program's or the system's](#the-users-preferences), `active` with `ui.ForcedColors()` (`doc.SetForcedColors`): the query only, ui forces no colour |
| `color`, `monochrome`, `grid` | 8, 0, 0 |
| `and`, `,`, `not`, `only`, `or` between conditions in parentheses, `@media` inside `@media` | as in Chrome |

A feature ui doesn't know makes its query false, as in Chrome, with a warning; the other queries of the list still count. Every answer is Chrome's for the same viewport and the same medium (`TestChromeAnswersMediaQueriesTheSame`, `TestChromeAnswersTheMachinesQueriesTheSame`).

### The user's preferences

Decision [0121](../99-decisions/0121-a-document-answers-media-features-from-the-preferences-it-is-given.md).

A Document answers light and no preference, the same on every machine, until the program says otherwise. Given the system's [preferences](../03-windows/README.md#the-systems-appearance-and-languages), it answers as the user set their system, and restyles where a rule asks when they change it:

```go
prefs := platform.NewPreferences()
doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	css.Stylesheet(files, "ui/menu.css"),
	ui.Preferences(prefs),
)
win.Add(doc)
w := ember.New().AddEntities(win, prefs)
```

```css
@media (prefers-color-scheme: dark) { :root { --page: #1e1f24; --ink: #e8e8ea; } }
@media (prefers-reduced-motion: reduce) { .card { animation: none; } }
```

It answers `prefers-contrast` and `forced-colors` as the system too ([decision 0155](../99-decisions/0155-the-system-says-its-contrast-forced-colours-and-selection-colours-read-only.md)): more contrast where the user asked macOS, GNOME or the browser for it, and on Windows active forced colours under a contrast theme, with more, less or custom contrast by how far its text stands from its background. A selection no `::selection` rule colours is drawn in the colours the system selects in where it says them, blended with white as Chrome blends macOS's, and in its text colour where it gives one (Windows, KDE).

The program's own answer wins: `ui.ColorScheme(platform.AppearanceDark)` (`doc.SetColorScheme`, `platform.AppearanceUnknown` to follow the system again) for a game with a theme switch of its own, `ui.ReducedMotion()` (`doc.SetReducedMotion`), `ui.PrefersContrast(c)` for a game's high-contrast option (`doc.SetContrast`) and `ui.ForcedColors()` (`doc.SetForcedColors`). `doc.ColorScheme()`, `doc.ReducedMotion()`, `doc.Contrast()` and `doc.ForcedColors()` read the answer; a Document in an iframe answers as its host unless it has its own. A test sets the system with `prefs.SyncAppearance`, `prefs.SyncMotion`, `prefs.SyncContrast`, `prefs.SyncForcedColors` and `prefs.SyncHighlight`.

No system says whether it has a mouse, so `ui.TouchOnly()` is the program's alone ([decision 0139](../99-decisions/0139-colours-in-any-space-are-worked-out-in-srgb-as-the-cascade-reads-them.md)), for a device with a touchscreen and no mouse (`any-hover: none`), with `doc.SetTouchOnly` and its getter, and an iframe's Document answering as its host where it says nothing.

### Colour schemes

Decision [0126](../99-decisions/0126-an-element-is-drawn-in-the-scheme-its-color-scheme-allows.md).

`color-scheme` (`normal`, `light`, `dark`, `light dark`, names of the page's own, `only`) says which schemes an element can be drawn in, and its children inherit it. An element is drawn in the scheme the Document prefers where it names both, in the one it names otherwise, and light under `normal`, so a page that names no scheme stays light whatever the system says:

```css
:root { color-scheme: light dark; }
.card { background: light-dark(#ffffff, #1e1e2e); border: 1px solid light-dark(#d0d0d0, #3a3a4a); color: CanvasText; }
```

In that scheme the system colours (`Canvas`, `CanvasText`, `Field`, `FieldText`, `ButtonFace`, `ButtonText`, `ButtonBorder`, `LinkText`, `GrayText`, `Highlight`, `Mark`, `AccentColor`… and the old names that stand for them) take Chrome's values, on Windows those Windows is installed with (`ButtonFace`, `LinkText`, `GrayText`, `Highlight`, `SelectedItem`… differ there), and `light-dark(a, b)` its first colour or its second, in any property that takes colours: gradients, shadows and a variable's value where it is used included.

- Both are resolved where they are declared, as Chrome does, so a child of another scheme inherits the colour its parent shows.
- When the scheme an element follows flips, its colours are styled again and run their transitions.
- The root's text is `CanvasText`, and a dark root with no background has the canvas Chrome's dark `Canvas` (`#121212`) where a light one leaves the window's colour showing.
- The user agent sheet draws its controls, links, marks, dialogs and fieldsets in Chrome's dark colours under a dark scheme; under `ui.BrowserSheets()` a control's text is `FieldText` or `ButtonText`, where a game's takes its parent's colour. kit's theme sets its own colours and doesn't change.

## Container queries

Decision [0120](../99-decisions/0120-container-queries-restyle-after-layout-until-their-answers-hold.md).

```css
.panel { container: panel / inline-size; }
.stats { display: flex; flex-direction: column; }
@container panel (width > 420px) { .stats { flex-direction: row; } .stat { width: 30cqw; } }
```

An element with `container-type: inline-size` or `size` is a container: an `@container` rule applies to an element while its condition holds for the nearest container above it, so a component follows the room its panel leaves it, not the window's. `container-name` gives a container names a rule can ask for (`@container panel (…)`), and `container` sets both, the type after a slash. The query is answered for the container's content box, the same frame it is laid out: `Document.Layout` lays the tree out, answers the containers, and styles and lays out again what an answer moved, until none moves. A resize that crosses no container's boundary restyles nothing.

A container's size doesn't come from what it holds, as in Chrome: an `inline-size` container shrinking to fit (an inline block, a float, a flex or grid item, an absolutely placed box) is as wide as its padding and border, within its `min-width`, its text wrapping inside; a `size` container is as high as nothing too, unless its `height` says. Every container holds its floats and its children's margins, as a `flow-root` does. An inline box, a table or a part of one is no size container: a size query never holds there.

| Container queries | |
|---|---|
| `@container [name] condition`, a list of them | a condition asks the nearest container above the element (the element itself for its `::before` and `::after`) with that name whose type answers every size feature it reads: an `inline-size` container answers the width only. A name alone holds wherever an element above has it |
| `width`, `height`, `inline-size`, `block-size`, `aspect-ratio`, `orientation`, each size with `min-` and `max-` | the container's content box; ranges as `(400px <= width < 900px)`; lengths in any unit, a font's as the container's font measures it, `calc()` too |
| `and`, `or`, `not`, `@container` inside `@container` or `@media` | as in Chrome; a container nobody has, or a size not laid out yet, is unknown, false under `not` too |
| `style(--name: value)`, `style(--name)`, and `and`, `or`, `not` inside `style()` | the container's custom property, its text compared; every element is a container for these |
| `style()` on a standard property (`style(display: flex)`) | never holds, as Chrome reads it: the whole condition fails, whatever else it asks, with a warning |
| `@keyframes` inside `@container` | apply whatever the container, as in Chrome, which never asks their condition |
| `scroll-state(stuck: top)`, `scroll-state(scrollable: y)`, `scroll-state(scrolled: bottom)`, `scroll-state(snapped: x)`, alone or joined by `and`, `or`, `not` inside | a `container-type: scroll-state` container's scroll state (with `size` or `inline-size` too): the sides a sticky container is stuck to, the sides a scroll container can still scroll toward and those its last scroll by the user or `ScrollBy` went toward on each axis (`top`… `left`, `block-start`… `inline-end`, `x`, `y`, `block`, `inline`; `none` before any), the axes a snap area is snapped on by its container (`x`, `y`, `block`, `inline`, `both`, `none`), answered after each layout and each scroll |

A malformed condition (`@container none (…)`, a name after the query) drops the rule, as Chrome drops it. `css.MatchedRules(doc, n)` names the `@container` rules a match stands in.

## Nesting and scope

```css
.card {
	padding: 8px;
	&:hover { border-color: #e0a040; }
	> h2 { font-size: 18px; }
	@media (width < 500px) { padding: 4px; }
	color: #ccc;
}
@scope (.panel) to (.slot) {
	:scope { border: 1px solid #335; }
	img { width: 100%; }
}
```

A style rule holds rules as Chrome reads CSS Nesting ([decision 0168](../99-decisions/0168-nested-rules-and-scope-rules-are-read-as-flat-rules-of-the-sheet.md)): a nested selector is relative to its rule, after a descendant combinator or the one it begins with (`> h2`, `+ p`), unless it names `&`, which stands for the rule anywhere in a compound or in a function (`&.on`, `.dark &`, `:not(&)`, `& + &`) and weighs as `:is()` of the rule's list, so `.a, #b { .x { } }` weighs as an id.

- A type selector after `&` (`&span`) drops the rule, as in Chrome; `span&` is the way.
- Declarations after a nested rule stand there in the order, weighing as the rule's own selector where it matches, as Chrome's `CSSNestedDeclarations`.
- `@media`, `@container`, `@starting-style` and `@scope`, and under [browser sheets](#browser-sheets) `@supports` and `@layer` with a block, nest in style rules and in each other, their declarations those of the rule round them; any other at-rule there is dropped with a warning.
- Outside any rule, `&` is `:scope`, the root element.

An `@scope` rule's rules apply from each element its start matches, the root, down to the elements its end (after `to`) matches, which it leaves out with all under them: its selectors are relative to `:where(:scope)`, so `img` there is an `img` under the root weighing as `img` alone, and `:scope` (a class's weight) or `&` (no weight) is the root itself, with which a selector may reach above it (`body :scope .x`). Its start is relative to the rule it stands in (`.card { @scope (.slot) { … } }` roots at `.card .slot`, and an `@scope` in another at an element in that one's scope), its end to its own root. Where two declarations weigh the same, the one whose root is nearer the element wins, before the order: a theme scoped to the nearest panel wins over one scoped to the page. An `@scope` of no start is rooted at the root element, as a sheet of no `style` element.

A style rule holding rules is written back (`Sheet.Rules`, an exported page) as CSSOM writes it: its selectors, then on a line of its own, two spaces in, each run of its declarations and each rule nested in it, a nested rule's selectors relative to it with their `&` (`> .b` as `& > .b`), a nested group rule by its name and prelude as written, a nested rule ui refused left out; `String()` keeps the sheet's text as written. A run-time sheet inserts and deletes a whole top-level rule, with all it holds ([sheets changed while a Document shows](#sheets-changed-while-a-document-shows)). `TestNestedRulesStyleAsChromes`, `TestScopeRulesStyleAsChromes` and `TestScopesAndNestedRulesRestyleAsChromes` compare their styles with Chrome's.

## Where a sheet came from

A `url()` in a sheet is read beside the sheet: `css.Stylesheet(fsys, "ui/tool.css")` reads `url(img/panel.png)` as `ui/img/panel.png` of its files. A sheet fetched from elsewhere and given as text says where it came from, and its `url()` are fetched from there by the Document's `ui.FetchImages`:

```go
ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	ui.FetchImages(web.Images(page)),
	css.CSS(text, ui.From("https://cdn.example/site/css/main.css")), // url(../img/wall.png) is https://cdn.example/site/img/wall.png
)
```

`sheet.From()` reads it back. A `url()` in a style attribute is the page's, resolved by the fetcher. `@font-face` files are read from a `Stylesheet`'s files, and fetched from the sheet's address with [`ui.FetchFonts`](01-document.md#fonts-that-arent-files), and so are the sheets it imports, with `css.FetchSheets` ([below](#imported-sheets)).

## Imported sheets

Decision [0112](../99-decisions/0112-imported-sheets-are-fetched-and-spliced-where-the-import-stands.md).

An `@import` brings another sheet's rules in where it stands, as in a browser. A `Stylesheet` reads the sheets it imports beside it in its file system; any other sheet, or one its files lack, has them fetched by the Document's `css.FetchSheets`, from the importing sheet's address:

```go
doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	ui.BrowserSheets(),
	css.CSS(`@import url(theme.css) layer(theme) (min-width: 600px); body { margin: 0; }`,
		ui.From("https://site.example/css/site.css")), // theme.css is https://site.example/css/theme.css
	css.FetchSheets(web.Sheets("https://site.example/")),
)
```

| | |
|---|---|
| `css.SheetFetcher` | `func(url, sheet string) ([]byte, error)`: the sheet's text for the address its `@import` names, in full when the importing sheet says where it came from (`ui.From`), beside its name otherwise; `sheet` is the importing sheet's address, what a request gives as its referrer |
| `web.Sheets(base)` (package `ui/web`) | a fetcher over HTTP, as `web.Fonts`: a sheet served as a type other than `text/css` (none is taken, as Chrome takes it), over `web.MaxSheetBytes` (8 MB) or slower than `web.Timeout` is an error |
| `doc.SheetsLoading()` | how many imported sheets are on their way |
| `ui.Encoding(label)` (a `SheetOption`) | the encoding a sheet given as text was decoded from, which the sheets it imports fall back to; UTF-8 without it |

- `@import url(x.css)`, `@import "x.css"`, then `layer` or `layer(name)`, `supports(condition)` and a media query list, as CSS has them. `layer()` and `supports()` need `ui.BrowserSheets()`; without it they are warnings and the import goes.
- The imported rules stand where the `@import` is: before the importing sheet's own, in order, so a later rule wins at equal specificity; under the import's media query list, answered for the viewport as it is resized; in its layer, the imported sheet's layers inside it, or named where the import stands when it has none. An import whose `supports()` fails is not fetched.
- An imported sheet's own imports are followed from its address. An import of a sheet it is imported through (`a.css` importing `b.css` importing `a.css`) stops there with a warning, as Chrome stops it.
- An `@import` after any rule but `@charset` and `@layer` statements, or inside a block, is ignored with a warning, as browsers ignore it; after an `@namespace` too.
- A sheet's bytes, a `Stylesheet`'s, an imported one's, are decoded as CSS Syntax decodes them (`css.Decode`): its byte order mark, then its `@charset "…";` (UTF-16 read as UTF-8), then the encoding of the sheet that imports it, then UTF-8, by the Encoding Standard's labels. `ui.Encoding(label)` names the encoding a sheet given as text was decoded from (a linked sheet's, or the page's of a style element), which its imports fall back to. A fetcher that got a charset with a sheet gives it back as UTF-8 behind a byte order mark, which wins ([decision 0230](../99-decisions/0230-a-sheet-is-decoded-as-css-syntax-decodes-bytes.md)).
- A sheet is fetched once per Document, however many imports name it, and stands in each of their places. Until it lands the Document shows without it, then styles again, once a frame for all that landed. Its warnings, its `@font-face` rules and a failed fetch are the Document's, each with the sheet's address, and `css.MatchedRules` names an imported rule by the sheet it came from.
- Without `css.FetchSheets`, an `@import` no file system holds is a warning, and the sheet shows without it.
- `TestImportsCascadeAsChromes` (package `ui/web`) has Chrome and ui follow the same imports from a local server: order, a layer named before the import, media at two widths, `supports()`, a nested import, a cycle, a sheet imported twice, a sheet of the wrong type, one missing, one after a rule.

## Sheets changed while a Document shows

A Document's stylesheets are `*css.Sheet`s, in the order the cascade takes them: those its options gave, and those added since. A tool that edits a screen's look, or a page whose scripts write its styles, changes them there ([decision 0097](../99-decisions/0097-a-documents-sheets-are-changed-through-handles-once-a-frame.md)):

```go
theme := css.AddSheet(doc, `.card { width: 260px; }`)                  // after the others: wins at equal specificity
reset := css.InsertSheet(doc, theme, `* { margin: 0; }`)                // before theme: loses to it
css.InsertRule(theme, len(theme.Rules()), `.card:hover { color: #e0a040; }`)
css.SetMedia(theme, "(min-width: 600px)")
reset.Remove()
```

| | |
|---|---|
| `css.AddSheet(doc, text, opts…)` | a sheet after the Document's others, read as `css.CSS` reads one: `ui.From(address)`, `css.InMedia(query)` |
| `css.InsertSheet(doc, before, text, opts…)` | the same before the sheet `before`, which then wins where both say the same; after them all for nil |
| `css.PrepareSheet(text, opts…)`, `css.AddPrepared(doc, p)`, `css.InsertPrepared(doc, before, p)`, `css.CSSPrepared(p)` | a sheet read ahead, on any goroutine, where its text arrives (`ui.AsBrowser()` reads it as a Document under `ui.BrowserSheets()` does), and taken at the frame as AddSheet, InsertSheet and `css.CSS` take a text, parsing nothing there; a Document whose setting differs reads it again. A text read lately by any Document is not parsed again: the parsed sheets are kept, `ui.DefaultKeptSheets` (64 MB) of memory at most, a sheet taking many times its text, or what `css.KeepParsedSheets(bytes)` says (0 keeps none), the least recently read leaving first (decision [0288](../99-decisions/0288-a-stylesheet-is-parsed-once-where-its-text-arrives.md)) |
| `doc.StyleSheets()` | the Document's sheets in cascade order, those of `css.Stylesheet`, `css.CSS` and `kit.Theme()` first |
| `css.Replace(sheet, text)`, `css.Text(sheet)` | another text for the sheet, read as the first was; its text |
| `sheet.Remove()` | out of the Document, which looks as it did without it |
| `css.MediaText(sheet)`, `css.SetMedia(sheet, query)` | the media query list its rules apply under, as a `style` element's `media`; `""` for always |
| `sheet.Disabled()`, `sheet.SetDisabled(off)` | its rules left out of the cascade, its place kept |
| `sheet.Rules()` | its top-level rules as CSS: each style rule, one holding rules with its declarations and each rule on a line of their own as CSSOM writes it, each at-rule with what it holds as written |
| `css.InsertRule(sheet, i, text)`, `sheet.DeleteRule(i)` | one rule put before rule `i`, or taken out. Only the new rule is read. A rule ui reads part of is taken, what it drops a warning; the error is for a text that is no one rule, `ui.ErrNoRule` for an `i` out of range |

- However many sheets change between two frames, and however often, the Document works its cascade out once, at the next frame, and lays out only what the new styles move. A thousand rules inserted one by one cost about 5 ms to read.
- A run-time sheet is read as the Document's others: under `ui.BrowserSheets()` as a browser's, its `@media` answered for the viewport as it is resized, its `@layer` names shared with the other sheets, its warnings in `doc.Warnings()`. An `@font-face` in it is read as in `css.CSS`, one inserted as a rule too, and its face goes with the sheet removed or disabled, or the rule deleted, each file read or fetched once however often its face comes back; its `@import` rules are followed as `css.CSS`'s.
- `css.MatchedRules` and `css.ComputedStyle` read the sheets as they stand, without waiting for the frame. A rule of a run-time sheet is named by its sheet (`style`, with its `From`), and one inserted alone stands at line 1 of its own text.
- Each step of `TestSheetsChangedWhileADocumentShowsLayOutAsChromes` lays out as Chrome given the same sheets: a rule added later wins or loses by order, specificity and importance, and a removed sheet leaves the look before it.

## Browser sheets

Decision [0085](../99-decisions/0085-browser-sheets-are-an-option-of-a-document.md).

A sheet written for browsers holds what a game's sheet never does: prefixes of four engines, `@supports`, `@layer`, widths that are the content's. ui refuses each with a warning, since in a game's sheet each is a mistake. `ui.BrowserSheets()` is the Document option for showing such a page (`doc.BrowserSheets()` reads it back): every sheet and style attribute of the Document is read as Chrome reads it. Off, nothing below applies and every warning stays.

| With `ui.BrowserSheets()` | |
|---|---|
| `@supports` | answered: a declaration is supported when ui reads it without a warning, `selector()` when ui reads the selector, one and not a list; `not`, `and`, `or` as in CSS. The rules of a condition that fails go without a word |
| `@layer` | real cascade layers: statements, blocks, nested and dotted names, anonymous layers; a later layer wins, unlayered rules win over every layer, and `!important` turns the order round. `@property` and `@function` rules of one name follow the same order. Layers are the Document's, shared by its sheets in order |
| `user-select` | `auto` on the root, so the page's text is selected and copied as in a browser ([Selecting text](#selecting-text)) |
| `box-sizing` | `content-box` unless the sheet says otherwise, as in a browser's own sheet. Sized by their border as in Chrome: `button`, `select`, `table`, `progress`, `meter`, and `input` of type checkbox, radio, button, submit, reset, search and color (`TestChromeSizesTheSameBoxesByTheirBorder`) |
| `text-align` of a control | `start` on `input`, `select` and `textarea`, `center` on an `input` of type button, submit and reset, whatever their parent's, as in Chrome (`TestChromeAlignsTheTextOfControlsAsABrowsersSheetDoes`); without the option a control takes its parent's |
| `letter-spacing`, `word-spacing`, `text-transform`, `text-shadow` of a control | `normal` and `none` on `button`, `input`, `select` and `textarea`, whatever their parent's, as in Chrome (`TestChromeSpacesTheTextOfControlsAsABrowsersSheetDoes`); without the option a control takes its parent's |
| `font`, `line-height` and `white-space` of a control | Chrome's small control font on `button`, `input`, `select` and `textarea`, `13.333333px Arial` (a `textarea`'s `monospace`) at a `normal` line height; a text field takes its parent's `white-space`, a button input and a `select` `pre`, a listbox `select` (`multiple` or a `size` above 1) and an `option` `nowrap` (`TestChromeFontsTheControlsAsABrowsersSheetDoes`); without the option a control takes its parent's font and keeps its text on one line. Arial is drawn by the machine's own once `ui.SystemFonts()` is on, else by Go |
| an element ui has none of in a selector (`applet`, `final`, a custom element) | matches the elements of that name, which a page builds with `ui.Element` and a game may too, none when there are none, as in Chrome; no warning ([decision 0278](../99-decisions/0278-an-element-of-a-tag-ui-has-none-for-carries-its-name.md)) |
| the `base`, `head`, `link`, `meta`, `script`, `style`, `template` and `title` of a web page (`dom.NewElementNS`, in HTML's namespace) | in the tree and never drawn, with no style and no box; an app's own `ui.Element("title")` is drawn. Selectors match them and count them (`:nth-child`, `+`, `:empty`, `:has()`), and a program that asks for the style of one is told what its rules say |
| an element of another namespace (`dom.NewElementNS`), as an `a` or a `title` of SVG | a sheet names it as HTML's: `a { }` asks for both, in any case, and so does `linearGradient { }`. The look HTML gives its own does not reach it. `[name]` and `attr(name)` ask for an attribute of no namespace, `[*\|name]` for one of any, `[prefix\|name]` for one of the namespace that the sheet's `@namespace` declares for the prefix ([below](#namespaces)) |
| vendor prefixes | read as the plain name where Chrome does, dropped without a word where Chrome drops them: the tables below |

Chrome's legacy gradients are read as the plain ones it draws: `-webkit-linear-gradient()` gives where it starts, not where it goes, so `top` is `to bottom`, and its angle turns the other way (`30deg` is `60deg`); `-webkit-radial-gradient(<position>, <shape> <size>, …)` is `radial-gradient(<shape> <size> at <position>, …)`, `contain` and `cover` being `closest-side` and `farthest-corner`. A corner or a centre in a linear one keeps its warning, as Chrome draws it corner to corner of the box (`TestChromeDrawsTheLegacyGradientsAsTheirPlainOnes`).

A prefixed name read as a plain one keeps its place in the cascade, so `-webkit-transform: rotate(3deg); transform: none` ends as `none` and the other order as the rotation. A warning about one names it as it was written.

### Namespaces

`@namespace svg url(http://www.w3.org/2000/svg);` declares a prefix for a namespace, and without a prefix the default, for the selectors of that sheet alone. It stands before any rule but `@import`, `@namespace` and `@layer` statements, and is dropped with a warning elsewhere.

| Selector | Asks for |
|---|---|
| `svg\|a`, `svg\|*`, `[svg\|name]` | the namespace the prefix is declared for; a prefix that is not declared drops the rule |
| `*\|a`, `*\|*`, `[*\|name]` | any |
| `\|a`, `\|*`, `[\|name]` | none |
| `a`, `*`, `.item` | the default, and any where the sheet declares none; `[name]` is of none all the same |

As in Chrome:

- The default says of an element without a type too, so `.item` asks for it, but not of what `:is()`, `:where()`, `:not()`, `:has()` or `of` are given, unless that names a type: `*|*:is(.item)` asks for any.
- A written `&` is under the default as any element without a type, and the one a nested rule goes without is not: under a default of HTML, `svg|svg { svg|a { } }` matches and `svg|svg { & svg|a { } }` does not.
- `@supports selector()` is false for a selector with a prefix that is not declared, in an `:is()` too.

`css.ParseSelectors` reads a selector out of any sheet: it takes `*|a` and `|a`, and no prefix.

What ui can't do stays a warning with the option too: a property or value Chrome reads and ui doesn't (`columns`, `-webkit-line-clamp`, `display: -webkit-box`, `-webkit-fill-available`, a `-webkit-gradient()`), `@font-face` in a sheet given as text without `ui.FetchFonts`, `@import` without `css.FetchSheets`. A declaration ui refuses whose value holds another engine's word (`transition: opacity 1s, -moz-transform 1s`) goes whole without a word.

### Vendor prefixes

One table for each vendor, as `css/vendors.go` has them. `-webkit-`'s lists are Chrome's own: a test asks the Chrome the suite runs which plain property each `-webkit-` name sets (`TestChromeReadsWebkitPropertiesAsTheTable`), and another that it knows no name of the other four.

#### `-webkit-`

| | |
|---|---|
| properties read as the plain one of the same name (73) | `-webkit-align-content` `-webkit-align-items` `-webkit-align-self` `-webkit-animation` `-webkit-animation-delay` `-webkit-animation-direction` `-webkit-animation-duration` `-webkit-animation-fill-mode` `-webkit-animation-iteration-count` `-webkit-animation-name` `-webkit-animation-play-state` `-webkit-animation-timing-function` `-webkit-app-region` `-webkit-appearance` `-webkit-backface-visibility` `-webkit-background-clip` `-webkit-background-origin` `-webkit-background-size` `-webkit-border-bottom-left-radius` `-webkit-border-bottom-right-radius` `-webkit-border-radius` `-webkit-border-top-left-radius` `-webkit-border-top-right-radius` `-webkit-box-shadow` `-webkit-box-sizing` `-webkit-clip-path` `-webkit-column-count` `-webkit-column-gap` `-webkit-column-rule` `-webkit-column-rule-color` `-webkit-column-rule-style` `-webkit-column-rule-width` `-webkit-column-span` `-webkit-column-width` `-webkit-columns` `-webkit-filter` `-webkit-flex` `-webkit-flex-basis` `-webkit-flex-direction` `-webkit-flex-flow` `-webkit-flex-grow` `-webkit-flex-shrink` `-webkit-flex-wrap` `-webkit-font-feature-settings` `-webkit-hyphenate-character` `-webkit-justify-content` `-webkit-mask-clip` `-webkit-mask-image` `-webkit-mask-origin` `-webkit-mask-repeat` `-webkit-mask-size` `-webkit-opacity` `-webkit-order` `-webkit-perspective` `-webkit-perspective-origin` `-webkit-print-color-adjust` `-webkit-shape-image-threshold` `-webkit-shape-margin` `-webkit-shape-outside` `-webkit-text-emphasis` `-webkit-text-emphasis-color` `-webkit-text-emphasis-position` `-webkit-text-emphasis-style` `-webkit-text-size-adjust` `-webkit-transform` `-webkit-transform-origin` `-webkit-transform-style` `-webkit-transition` `-webkit-transition-delay` `-webkit-transition-duration` `-webkit-transition-property` `-webkit-transition-timing-function` `-webkit-user-select` |
| properties read as a plain one of another name (30) | `-webkit-border-after` as `border-block-end`, `-webkit-border-after-color` as `border-block-end-color`, `-webkit-border-after-style` as `border-block-end-style`, `-webkit-border-after-width` as `border-block-end-width`, `-webkit-border-before` as `border-block-start`, `-webkit-border-before-color` as `border-block-start-color`, `-webkit-border-before-style` as `border-block-start-style`, `-webkit-border-before-width` as `border-block-start-width`, `-webkit-border-end` as `border-inline-end`, `-webkit-border-end-color` as `border-inline-end-color`, `-webkit-border-end-style` as `border-inline-end-style`, `-webkit-border-end-width` as `border-inline-end-width`, `-webkit-border-start` as `border-inline-start`, `-webkit-border-start-color` as `border-inline-start-color`, `-webkit-border-start-style` as `border-inline-start-style`, `-webkit-border-start-width` as `border-inline-start-width`, `-webkit-logical-height` as `block-size`, `-webkit-logical-width` as `inline-size`, `-webkit-margin-after` as `margin-block-end`, `-webkit-margin-before` as `margin-block-start`, `-webkit-margin-end` as `margin-inline-end`, `-webkit-margin-start` as `margin-inline-start`, `-webkit-max-logical-height` as `max-block-size`, `-webkit-max-logical-width` as `max-inline-size`, `-webkit-min-logical-height` as `min-block-size`, `-webkit-min-logical-width` as `min-inline-size`, `-webkit-padding-after` as `padding-block-end`, `-webkit-padding-before` as `padding-block-start`, `-webkit-padding-end` as `padding-inline-end`, `-webkit-padding-start` as `padding-inline-start` |
| properties left as written (44), so each keeps its warning unless ui reads it | `-webkit-border-horizontal-spacing` `-webkit-border-vertical-spacing` `-webkit-box-reflect` `-webkit-line-break` `-webkit-locale` `-webkit-rtl-ordering` `-webkit-ruby-position` `-webkit-tap-highlight-color` `-webkit-text-combine` `-webkit-text-decorations-in-effect` `-webkit-text-orientation` `-webkit-text-security` `-webkit-user-drag` `-webkit-user-modify` `-webkit-writing-mode`: Chrome's own, with no plain property; `-webkit-box-align` `-webkit-box-direction` `-webkit-box-flex` `-webkit-box-ordinal-group` `-webkit-box-orient` `-webkit-box-pack` `-webkit-font-smoothing` `-webkit-line-clamp` `-webkit-mask-box-image` `-webkit-mask-box-image-outset` `-webkit-mask-box-image-repeat` `-webkit-mask-box-image-slice` `-webkit-mask-box-image-source` `-webkit-mask-box-image-width` `-webkit-mask-position-x` `-webkit-mask-position-y` `-webkit-text-fill-color` `-webkit-text-stroke` `-webkit-text-stroke-color` `-webkit-text-stroke-width`: a property of ui under this very name; `-webkit-border-image`: fills the middle without the fill word, where border-image leaves it empty; `-webkit-perspective-origin-x` `-webkit-perspective-origin-y` `-webkit-transform-origin-x` `-webkit-transform-origin-y` `-webkit-transform-origin-z`: one axis of the plain property, which has no such longhand; `-webkit-column-break-after` `-webkit-column-break-before` `-webkit-column-break-inside`: takes always, which the break-* property it sets refuses |
| Chrome's own properties read as the plain one (4) | `-webkit-box-decoration-break` as `box-decoration-break`, a name Chrome writes back apart, the later of the two winning; `-webkit-mask` as `mask`, a shorthand of Chrome's own longhands, which take three-value positions and refuse no-clip; `-webkit-mask-composite` as `mask-composite`, takes the compositing operators (copy, destination-in…), which mask-composite keeps as written; `-webkit-mask-position` as `mask-position`, a shorthand of -webkit-mask-position-x and -y, which take three-value positions |
| any other property | goes without a word, as Chrome drops it |
| values read as the plain one | `-webkit-calc` as `calc`, `-webkit-fill-available` as `stretch`, `-webkit-fit-content` as `fit-content`, `-webkit-flex` as `flex`, `-webkit-grab` as `grab`, `-webkit-grabbing` as `grabbing`, `-webkit-inline-flex` as `inline-flex`, `-webkit-max-content` as `max-content`, `-webkit-min-content` as `min-content`, and the properties above in `transition` |
| any other value | keeps its warning, the declaration dropped |
| pseudo-elements read as the plain one | `::-webkit-input-placeholder` as `::placeholder` |
| any other pseudo-element | matches nothing: its selector alone goes, without a word |
| pseudo-classes read as the plain one | `:-webkit-any-link` as `:any-link` |
| pseudo-classes nothing in ui is ever in | `:-webkit-autofill` `:-webkit-drag` `:-webkit-full-page-media` `:-webkit-full-screen` `:-webkit-full-screen-ancestor`: read, and match nothing |
| pseudo-classes Chrome reads and ui can't | `:-webkit-any`: the rule keeps its warning |
| any other pseudo-class | its whole rule goes without a word, as Chrome drops it |
| at-rules read as the plain one | `@-webkit-keyframes` as `@keyframes` |
| any other at-rule | goes without a word, as Chrome drops it |
| media features read as the plain one, a bare number as dppx | `-webkit-device-pixel-ratio` as `resolution`, `-webkit-max-device-pixel-ratio` as `max-resolution`, `-webkit-min-device-pixel-ratio` as `min-resolution` |
| media features Chrome answers and ui can't | `-webkit-transform-3d`: the query is false, with a warning |
| any other media feature | its query is false without a word, as in Chrome |

#### `-moz-`

| | |
|---|---|
| any property | goes without a word, as Chrome drops it |
| a value ui refuses that holds one of its words or functions | its declaration goes without a word, as Chrome drops it |
| any pseudo-element or pseudo-class | its whole rule goes without a word, as Chrome drops it |
| any at-rule | goes without a word, as Chrome drops it |
| any media feature | its query is false without a word, as in Chrome |

#### `-ms-`

| | |
|---|---|
| any property | goes without a word, as Chrome drops it |
| a value ui refuses that holds one of its words or functions | its declaration goes without a word, as Chrome drops it |
| any pseudo-element or pseudo-class | its whole rule goes without a word, as Chrome drops it |
| any at-rule | goes without a word, as Chrome drops it |
| any media feature | its query is false without a word, as in Chrome |

#### `-o-`

| | |
|---|---|
| any property | goes without a word, as Chrome drops it |
| a value ui refuses that holds one of its words or functions | its declaration goes without a word, as Chrome drops it |
| any pseudo-element or pseudo-class | its whole rule goes without a word, as Chrome drops it |
| any at-rule | goes without a word, as Chrome drops it |
| any media feature | its query is false without a word, as in Chrome |

#### `-khtml-`

| | |
|---|---|
| any property | goes without a word, as Chrome drops it |
| a value ui refuses that holds one of its words or functions | its declaration goes without a word, as Chrome drops it |
| any pseudo-element or pseudo-class | its whole rule goes without a word, as Chrome drops it |
| any at-rule | goes without a word, as Chrome drops it |
| any media feature | its query is false without a word, as in Chrome |

```
go run ./examples/92-ui-kit -element styled
```
