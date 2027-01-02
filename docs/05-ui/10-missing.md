# What is missing

What ui does not do yet, where a page written for a browser would expect it. Each row is a known gap, not a choice: what ui refuses on purpose is in [What ui refuses](03-css.md#what-ui-refuses). A row leaves this page when its test against Chrome passes.

Every table reads the same way: **Missing** is what a browser does, **Today** what ui does instead.

| Section | Gaps |
|---|---|
| [Text](#text) | 67 |
| [Controls, scrollbars and generated content](#controls-scrollbars-and-generated-content) | 26 |
| [Layout](#layout) | 61 |
| [Backgrounds and borders](#backgrounds-and-borders) | 21 |
| [Styles](#styles) | 118 |
| [Windows](#windows) | 7 |
| [Frames](#frames) | 7 |
| [Pictures](#pictures) | 19 |
| [SVG pictures](#svg-pictures) | 16 |
| [Not checked](#not-checked) | parts built and tested in ember, not yet against Chrome |

## Text

Fonts and fallback faces in text, line breaking, shaping, decorations and selecting.

### Selecting and copying

| Missing | Today |
|---|---|
| the default selection colour on Windows and Linux, focused or not | the system's colours under `ui.Preferences` (Windows' `Highlight` and `HighlightText`, KDE's selection colours), blended with white as Chrome on macOS blends its own: the machines here run Chrome on macOS only, which can't say what the others draw; GNOME's accent colour is not read, an inactive window's selection there is Chrome's macOS grey, and without `ui.Preferences` macOS's blue everywhere ([decision 0155](../99-decisions/0155-the-system-says-its-contrast-forced-colours-and-selection-colours-read-only.md)) |
| the spaces after a word on Windows, in a field's double click, Control+Shift+Right and a drag by words | the word alone, where Chrome on Windows takes the spaces after it as a page's double click does |
| selecting by touch as Chrome on a touchscreen | a long press selects the word and the page's selection shows handles, at Chrome's timings, driven by simulated touches alone and not compared: no touchscreen here, and headless Chrome turns DevTools' touches, held as long as one likes, into a click. A field shows no handles, a double tap selects nothing, and a drag of a long press's word or the handles' look are ui's own ([decision 0222](../99-decisions/0222-a-press-inside-the-selection-drags-its-text-and-a-long-press-selects-a-word.md)) |
| a drag of selected text between Documents, or to and from other programs, and its drop caret | dragged within a Document alone, its ghost ui's own picture of the text; the field it would fall in shows no caret before the drop, and a move within one field undoes in two steps where Chrome's undoes in one. On macOS, a first move short of a drag in the press's first 0.15 s selects from the press, which Chrome does or has the caret follow the pointer as its frames fall: not compared |
| a rich copy on a Linux desktop | the plain text alone: GLFW owns the X11 `CLIPBOARD` selection and the Wayland data source and offers text targets only, and a `text/html` one needs ember to own the selection itself (answering `TARGETS` and `text/html`, with `INCR` for a long one, on X11; a `wl_data_source` set with the serial of GLFW's seat on Wayland) ([decision 0224](../99-decisions/0224-a-rich-copy-writes-chromes-markup.md)) |
| the rest of Chrome's rich copy | a link's or a picture's address as written, where Chrome resolves it against the page's; a `font-size` from a keyword (`small`) written in px, where Chrome writes the keyword; a percentage but a `font-size`'s or `line-height`'s, and a shorthand but those of sides (`font`, `background`, `border`…), written as declared, where Chrome writes the computed value and folds the longhands again; `-webkit-text-fill-color`, `-webkit-text-stroke-color` and `caret-color` other than the text's colour left out; the web's copy not compared with a browser's, no test running js/wasm ([decision 0224](../99-decisions/0224-a-rich-copy-writes-chromes-markup.md)) |
| a selection over a tab that starts a line of kept white space, horizontal or vertical ([decision 0210](../99-decisions/0210-marks-of-vertical-lines-are-measured-in-their-flow-and-a-fallback-stands-by-its-own-metrics.md)) | the tab's room unmarked, the line's part and an empty line's mark before it starting where its text starts, where Chrome marks from the line's start |
| a double click on ideographs | takes one ideograph, where Chrome takes the word ICU's dictionary finds (一丁) |

### Line breaking and spacing

| Missing | Today |
|---|---|
| a double click on a word of Thai, Lao, Khmer or Burmese | takes what lies between two spaces, where Chrome takes the word, though lines break between these words with `ui/words` imported ([Text](03-css.md)) |
| `word-break: auto-phrase` | not read: Chinese and Japanese break as under `normal`, where Chrome keeps the words of a Japanese phrase together |
| the last word of a wrapped line, aligned at its start, in an inline element with a background, a border or an underline | keeps its kerning with the space the line breaks at, as other text of such a line does, where Chrome takes it off: a part of a pixel in Times |
| `text-justify: inter-character` | laid out as `auto`: room at spaces and beside ideographs, none between Latin letters or in Hangul |
| `text-align: justify` in a right-to-left paragraph that mixes Latin and ideographs, or holds circled numbers | its places for room are counted from the line's start, where Chrome counts them from its end: a line that ends on a letter shares its room out a little otherwise |
| a no-break space at the start or the end of a justified line, in a right-to-left paragraph of Latin words | the one at the right edge stays as it is and the others grow, where Chrome shares the room out another way |
| a justified line that `break-spaces` ends with two spaces or an ideographic space after an ideograph | the ideograph takes room after it, where Chrome gives it none; before a single space both give it some |
| a tab kept in a justified line (`pre-wrap`) | as wide as its stop makes it, where Chrome spreads the room over it too |
| `text-align: justify` and `text-align-last: justify` on the line `line-clamp` ends | aligned from its start, or justified with the "…" in it; Chrome justifies the line as if it had no "…" |
| `hyphenate-limit-chars` and `hyphenate-limit-lines` | computed, animated and read back; they hold no break back |
| `white-space-trim` | computed, and set by `white-space`; no white space is trimmed by it |
| `text-transform: full-width` at the edges of a line, `full-size-kana` in some faces and `math-auto` under MathML | the space left after collapsing a run turns ideographic, but one at a line's start or end stays where Chrome drops it; reftests full-size-kana-005 to 007 and 009, fullwidth-003 and math-auto-003 still differ from Chrome |
| `word-break: break-all` after a letter carrying two combining marks | a break after the marked letter, where Chrome keeps it with the next ([decision 0178](../99-decisions/0178-spaces-break-spaces-keeps-are-units-of-a-line-and-break-all-reads-letters-as-ideographs.md)) |
| `hyphens: auto` | read, and words break at their soft hyphens alone, as `manual`: Chrome on macOS hyphenates through the system's dictionaries, which no pattern file ui could embed reproduces ([decision 0177](../99-decisions/0177-lines-are-chosen-again-after-the-greedy-ones-and-calc-size-is-a-keyword-scaled.md)) |
| a space after a tab under `white-space: break-spaces` that ends past the line by less than a layout unit | goes to the next line, where Chrome keeps it at the end of its own |
| `text-wrap: pretty` in a block whose lines go round floats | broken greedily, as `auto`, where Chrome scores them too |
| `text-spacing-trim` and `text-autospace` in an open select's list | spaced as the select's text, not compared: Chrome on macOS shows it as a native menu no screenshot takes ([decision 0211](../99-decisions/0211-a-faces-chws-spaces-its-pairs-and-vertical-text-trims-by-vhal.md)) |
| a closing bracket a line would overflow by, in an element of its own or before the text of another element | drawn whole and the line broken before its word, where Chrome 158 trims it to fit and breaks after it (measured in Chrome 158 alone; 158 also trims one at the content's end, which ui does, [decision 0187](../99-decisions/0187-han-punctuation-is-trimmed-by-halt-and-autospace-is-room-after-a-character.md)) |
| a face with `chws` and a pair of punctuation in two faces or two sizes | spaced by Chrome's rules and `halt`, where Chrome shapes each face's run apart; no machine face here has `chws` (Hiragino, PingFang UI), so the face's own spacing is compared in a stand-in alone ([decision 0211](../99-decisions/0211-a-faces-chws-spaces-its-pairs-and-vertical-text-trims-by-vhal.md)) |
| `line-break: loose` in Chinese, Japanese and Korean, round prefixes and postfixes beyond those measured | `＄` `￥` `€` and `％` `°` `℃` `‰` `′` `″` `￠` break as Chrome breaks them; ICU's other full-width prefixes and postfixes (`￡`, `￦`…) break as under `normal` |
| a `word-spacing` or `letter-spacing` so far below zero that a run of text ends left of its start | the run's box is empty at its start, as Chrome's, but what follows on the line starts where the run's glyphs end, left of it, where Chrome starts it at the run's start; a block sized by such text can differ from Chrome's by a glyph |
| a line that fits only broken inside a ligature of an element's text that doesn't start it (`o<span>ffi</span>` or `بلا<span>لا</span>` under `word-break: break-all` or `overflow-wrap: anywhere`) | the ligature kept whole and the line overflowing, where Chrome breaks inside it and reshapes the line's end ([decision 0197](../99-decisions/0197-text-right-to-left-and-sideways-is-shaped-as-one-and-a-reshaped-end-keeps-its-joins.md)) |
| a ligature that draws a space (a face with `liga` across one) | a shrink-to-fit box measures it whole at a line's end where Chrome measures its characters' shares; a line may break at the space before it where Chrome takes a later break; a chain of such ligatures is shaped with five characters on either side and may pair them otherwise |

### Decorations, strokes and drop caps

| Missing | Today |
|---|---|
| `background-blend-mode`, `text-justify` and `text-underline-position` of a `::first-line` or a `::first-letter` | computed, as `getComputedStyle` reads them; the line or the letter not drawn by them, nor compared with Chrome's |
| emphasis marks (`text-emphasis`, `text-emphasis-style`, `text-emphasis-color`, `text-emphasis-position`) | computed and read back; no mark is drawn over or under the text |
| a `text-shadow` on stroked text whose fill is transparent | the shadow of the glyphs filled, where Chrome's is the shadow of their stroke |
| a stroke's mitre at a sharp corner between two short curves of a glyph | the curves are stroked as straight pieces, and the mitre can reach a little further than Chrome's |
| a drop cap in a centred or right aligned paragraph | at the start of the line, where Chrome aligns it with its first line, and the lines beside it go round it there |
| a float after text in the first line beside a drop cap, to the cap's side | after the cap, where Chrome puts it at the start of the line and the cap beside it |
| a drop cap sunk deeper than its size (`initial-letter: 2 3`) that has a `margin-top` or a `padding-bottom` | its end moves with them, and so may the number of lines beside it, where Chrome 158 counts as many lines as it is sunk |
| a first word too long for the room beside a drop cap | under the cap, where Chrome 158 sets it some pixels lower, by the cap's margins twice, or across a cap whose sink is not its size |
| a fractional `initial-letter` beside a Chrome older than 158 | sunk by its size rounded down, as Chrome 158, where 157 and older round it up: the comparison of fractional sizes is skipped below 158 ([decision 0165](../99-decisions/0165-a-filter-element-runs-on-the-gpu-over-an-elements-picture-and-a-drop-cap-is-a-trimmed-float.md)) |
| an inline element holding a drop cap (`<p><em>Once</em> upon…` with `p::first-letter { initial-letter: 3 }`) | its box, as `getBoundingClientRect` reads it, the union of its lines alone, where Chrome's takes the drop cap in; drawn alike ([decision 0223](../99-decisions/0223-a-vertical-drop-cap-is-the-horizontal-one-turned-and-an-element-is-never-one.md)) |
| `text-underline-position` and `from-font` on a variable font | the default instance's post and OS/2 values, not the instance's MVAR deltas ([decision 0189](../99-decisions/0189-an-underline-is-placed-by-its-decorating-box-as-chrome-places-it.md)) |
| the characters whose ink `text-decoration-skip-ink: auto` leaves whole, outside the blocks measured (CJK, symbols, pictographs, Hangul, Linear B) | skipped as a Latin letter's, where Chrome's table may name more ([decision 0182](../99-decisions/0182-skipped-ink-follows-the-glyphs-drawn-and-chromes-table-of-characters.md)) |
| the weight of text in a page for browsers, on Linux and in pure colours on Windows | Linux is not measured and has the engine's own. On Windows Chrome weighs red, green and blue apart, and ember by the lightness of the colour: pure red on black is up to a fifth lighter than Chrome's ([ember#2192](https://github.com/lantervale/ember/issues/2192)) |
| text on a display of one pixel to the point | a glyph's darkened edge shows on its left and top and, as rounding has it, not always on its right and bottom: the last half pixel of its quad has its centre on the quad's edge. Drawn every time (each quad a texel longer right and below), 27 of the 44 pixel pages with text measured further from Chrome at that scale and 2 nearer, none changed at two pixels a point, so it stays; `-webkit-font-smoothing: antialiased` has no such edge |

### Fonts and fallback faces

| Missing | Today |
|---|---|
| `font-size-adjust` | computed, animated and read back; text keeps the size `font-size` gives, not scaled to the face's x-height or the metric named |
| fonts a script loads (Typekit…) | ui runs no script: a sheet a browser's script adds gives its `@font-face` rules as any other, but a `FontFace` a script makes itself is not known, and the next family of the list is used |
| some installed fonts | `ui.SystemFonts()` skips a file it cannot read; nothing waits for the scan in the public API |
| PingFang as a fallback on macOS | passed over: its outlines are Apple's `hvgl`, which no reader but CoreText's draws; Chinese outside `serif` falls back to Hiragino Sans GB where Chrome draws PingFang, its lines up to 6 points apart in a paragraph ([decision 0227](../99-decisions/0227-what-no-face-has-falls-back-to-the-machines-faces-as-chrome-asks-the-platform.md)) |
| the face of punctuation and marks amid another script's fallback | each character's face chosen once by script and language: CJK punctuation without a language falls to Hiragino Sans before macOS 26.6, where Chrome's run of Han takes its punctuation into PingFang SC, and from 26.6 to PingFang SC with the kana, as the platform's cascade does, Hiragino Sans GB standing for it with lines of its own height (the Japanese without a language is not compared with Chrome there); a character of no script (an Arabic comma, a combining mark) takes the first face already chosen that has it, and a mark is drawn in its base's face, as Chrome shapes a run, though layout measures it in its own |
| a fallback face's weight between regular and bold, or in italic | the regular face up to 599, the bold from 600 (Hiragino W3 and W6, Apple SD Gothic Neo Regular and Bold), upright: Chrome on macOS draws 500 in Hiragino W4 or Apple SD Gothic Neo Medium, and slants an italic |
| the platform fallback on Linux without the fontconfig library | a fixed order, as with no desktop installed: for Chinese, Japanese, Korean, Arabic, Hebrew, Thai and Devanagari the fonts distributions ship, for the rest DejaVu Sans and then the font that bears the script's name. With the library it is Chrome's order |
| `serif`, `sans-serif` and `monospace` in a language with fonts of its own | the same families in every language (`ui.GenericFamilies`), where Chrome on Windows takes others by the page's `lang`: Segoe UI for `sans-serif` in Arabic, Nirmala UI in Hindi, Courier New for `monospace` in Russian and Greek. The font of a letter that those lack does follow the language, as Chrome's |
| Korean in `serif` | its lines a point taller than Chrome's where `serif` is ember's Go, whose ascent stands above AppleMyungjo's, where Chrome's is Times, whose ascent does not; `ui.GenericFamilies` with Times draws it as Chrome |
| a space Go and Go Mono lack that Chrome draws in a face of the system (U+3000, U+1680) | a missing glyph's room, where Chrome takes the system face's, and its line grows to that face's height |
| a space between two Hangul syllables in Noto Sans KR | the face's own space, as `hb-shape` draws it, where Chrome's is 56 units of 1000 wider (the face's proportional space for Korean, which it takes even under `lang="en"`) |

### Shaping scripts

| Missing | Today |
|---|---|
| text in one face running across an inline element's edge (`display:<span>block</span>`) | shaped apart on each side, the glyphs after the edge a fraction of a pixel off where Chrome, shaping the run whole, puts them: modal-dialog-display-contents differs from its reference by that alone |
| `stch` (Syriac's abbreviation mark, Arabic's subtending signs stretched over the digits after them) | the face's stch substitutions applied, its pieces not repeated to the width of what follows, where HarfBuzz repeats them |
| Arabic in a Windows-1256 face (old faces whose glyphs are in that code page's order) | drawn letter by letter, where HarfBuzz joins it by its tables for that code page; a face of presentation forms joins as Chrome's ([decision 0225](../99-decisions/0225-letter-spacing-leaves-cursive-scripts-unspaced-and-old-arabic-faces-join.md)) |
| a mark a face without GPOS places by its combining class | placed by its glyph's box from `xMin`, where HarfBuzz takes the left side bearing of `hmtx`: the same in a face whose two agree, as faces' do |
| the alternative text of a missing picture in vertical writing | written across, where Chrome writes it down the line; the picture's box has the size of that |
| an emoji followed by VS15 or VS16 | VS16 draws the emoji set's picture and VS15 the face's glyph ([decision 0171](../99-decisions/0171-thai-hangul-and-hebrew-are-shaped-as-harfbuzz-and-a-run-between-the-text-round-it.md)); not compared, as Chrome takes its emoji from the system's colour font |
| a sign that is an emoji by itself (⌚, ⚡) before VS15, and one under `font-variant-emoji: text` where a font of pictures that the page names stands before one of outlines | a picture, where Chrome draws the outline |
| ☝, ⛹, ✌ and ✍ with nothing behind them and no `font-variant-emoji` | an outline, where Chrome on macOS draws the emoji |
| a face of the Mac's with Apple's `kerx` table, or with a `kern` that is a state machine | shaped by its `morx` in place of GSUB, as in Chrome, and not kerned by these: Helvetica Light and the Indic MN faces have neither their pairs nor, in Malayalam MN and Tamil MN, the places of a few signs, and Skia and Apple Chancery are set without kerning. An upright run of a vertical line is shaped without its `morx`, where Chrome takes it in a face without GSUB. The old `kern` is read in Microsoft's version and in Apple's |
| a pre-base matra after a letter of another element | takes `init` as at a word's start |
| the end edge of an inline element after a space or an element out of the flow, in a full line; an empty inline element with a border after a space, before a word that does not fit | the first stays on its line, where Chrome's goes to the next with the word; the second stays too, where Chrome's goes with the word (ember#1903) |
| `letter-spacing` on the Arabic comma, tatweel and the other characters of no script whose script extensions are a cursive script's, in a run of another script (`ab،cd`), or on a digit or full stop that starts an element after Arabic text further than its word | spaced, where Chrome shapes them in a run of their own script and leaves them unspaced ([decision 0225](../99-decisions/0225-letter-spacing-leaves-cursive-scripts-unspaced-and-old-arabic-faces-join.md)) |
| a line whose ends, shaped again ([decision 0190](../99-decisions/0190-line-ends-are-shaped-again-and-carets-share-a-ligature.md)), fit differently | broken where the text shaped whole fits, then its ends reshaped, where Chrome fits the line again with them |
| an emoji standing in a vertical line that an emoji picture or the system's colour font draws | not checked against Chrome: it takes the first face's ascent and descent, a face's that draws it its own ([decision 0210](../99-decisions/0210-marks-of-vertical-lines-are-measured-in-their-flow-and-a-fallback-stands-by-its-own-metrics.md)) |

## Controls, scrollbars and generated content

Selects, fields, meters, scrollbars, lists and counters.

### Selects and text fields

| Missing | Today |
|---|---|
| the natural width of an `input` and a `textarea` on Linux | as Chrome on macOS gives it, 152 and 161 points in 14 px Go (162 under `ui.OverlayScrollbars()`), where Chrome on Linux makes them 181 and 186 |
| the pickers of `input` types `color`, `date`, `datetime-local`, `month`, `time` and `week`, and a `file` input's chooser | a plain one-line text field, as an unknown type is |
| text shown while an input method composes it (Japanese, Chinese, Korean, an accent made with a dead key), on Windows, Linux and the browser | a field shows it, underlined as Chrome's, on macOS, which tells it; the others do not yet, so only the finished text arrives ([ember#914](https://github.com/lantervale/ember/issues/914)) |
| a field's value and `Edited` while text is composed | the value without that text, and one `Edited` once it ends, where Chrome's value holds it and `input` fires at each change ([decision 0311](../99-decisions/0311-text-being-composed-is-the-inputs-until-it-ends.md)) |
| a space typed while finding a select's option, and typing in an open select's list | the space passed over (it opens a dropdown, turns a listbox's option on or off), the open list's highlight moved as a closed select's choice; not compared: Chrome on macOS shows the list as a native menu, and its rule for a space amid type-ahead was not measured ([decision 0206](../99-decisions/0206-a-selects-type-ahead-and-a-listboxs-autoscroll-follow-chromes.md)) |
| the caret, the selection and a press in an `input` or a `textarea` whose `writing-mode` is vertical | placed as in horizontal lines, away from the text drawn down the field |
| an empty listbox's rows | as tall as ui's line of the font and a point, a point more than Chrome's for Arial at 13.33px |
| a control's 13.33px Arial under `ui.BrowserSheets()` (a bare `select` dropdown's or a text field's height, a bold select's text) | drawn and measured in Go, ember shipping no Arial and `ui.SystemFonts()` not waited for: Go's normal line is 16 points where Chrome's Arial's is 15, so a bare dropdown or a text field is a point taller than Chrome's, and Go Bold's "Wand" 36.3 points wide where Arial Bold's is 35.8; the listbox geometry test sets its dropdowns' height and names its bold option "Staff" to step round it |
| an open select's `optgroup` labels and indented options | drawn bold and behind four spaces in ui's own list; not compared: Chrome on macOS shows the list as a native menu no screenshot takes |
| `word-spacing`, `letter-spacing` and `-webkit-font-smoothing` in an open select's list | drawn and measured with them, as the select's own text; not compared: Chrome on macOS shows the list as a native menu no screenshot takes |
| a page's textarea in its default face (`ui.BrowserSheets()`), `monospace` | its rows and columns measured in Go Mono, where Chrome's monospace face makes it a few points apart (182×38 against 183×34 on macOS) |

### Parts, meters and scrollbars

| Missing | Today |
|---|---|
| a part's `:focus`, `:focus-visible` and `:focus-within`, an author's `!important` `width` on a progress's value, a thumb hovered where it overhangs its range's box | the rule dropped with a warning, the value's width its fraction, and the thumb hovered only within the range's box, where Chrome reads the pseudo-classes and matches nothing, takes the width, and hovers the thumb wherever it is drawn |
| a progress or a meter of its own look given a border or a background | keeps ui's own bar, where Chrome drops its native one and draws the parts of its sheet |
| a progress, or a meter of `appearance: none`, of `display: inline`, `list-item`, `table-cell` or `table-row`, and either with a margin, a border or a padding as an `inline-flex` or an `inline-grid` | keeps the size of its bar and stands on its line by the edge of its box, where Chrome lays out the bar inside it: no width in a line or a row, a line for the marker, and its lower edges below the line |
| a meter of its own look whose parts a sheet styles | ui's flat bar in the parts' `background-color`s, where Chrome draws its rounded native bar in them |
| `currentcolor` in `scrollbar-color` | that colour transparent, where Chrome takes the element's `color` |
| `scrollbar-gutter: stable` on the root | the page keeps no gutter and `vw` counts it in, where Chrome keeps one and leaves it out of `vw` |
| a scrollbar button without `display: block` | no button, as Chrome on macOS, where Chrome on Linux and Windows shows a back button at the start and a forward one at the end |
| `scrollbar-color`'s bars at rest, their track, and Chrome's classic system bars | ui draws its overlay thumbs in the first colour whether or not the box scrolls, and no track, where Chrome on macOS shows its overlay bars only while the box scrolls, its track on hover, and Chrome on Linux and Windows (whose overlay bars the comparisons turn on) its classic bars in a gutter |
| a block `::before` or `::after` in a checkbox or a radio | centred in the box with its other content, where Chrome starts it at the top |
| `::checkmark` of a checkbox or a radio, `::scroll-marker` and `::scroll-marker-group` of a scroll container | not styled: `getComputedStyle(el, "::checkmark")` reads nothing, where Chrome styles and animates the mark, and lays out a marker for each scroll target |

### Lists and counters

| Missing | Today |
|---|---|
| `counter(name, none)` and `counters(name, "", none)` | refused with a warning, as the standard and WPT have it; Chrome takes them and writes nothing for the number |
| `counter(list-item)` in a reversed `ol` with no `start`, or on an item with a `value`, once Chrome counts again | as Chrome first counts: from 1 down, the value numbering the marker alone; Chrome counting again (its comparison harness naming each `::before`, a `@counter-style` in use, at times a font landing) resets the counter to one over the number of items and an item's value as a counter of the item's own, so a page shows either |
| a list item holding only blocks without a line, an empty `p` say | no outside marker and no line, where Chrome gives the item the marker's line, as it does an empty item, and puts room under it |
| a list item's inside marker at its min-content width | kept on one line with what follows it, where Chrome breaks after the marker's trailing space (a shrunk flex item of a list) |
| a `::marker`'s `direction`, `unicode-bidi`, `text-combine-upright`, `hyphens`, `line-break`, `word-break` and `tab-size` | computed, as `getComputedStyle` reads them; the marker's text is not laid out by them, nor compared with Chrome's |
| a counter style's text in a font of its own, and its glyphs a face lacks | the complex predefined styles write their CJK, Korean and Ethiopic characters through the face's fallbacks, which ui has none of unless `ui.SystemFonts()` finds them |

## Layout

Columns, line clamps, flex, grid, vertical writing modes and line boxes.

### Columns and line clamps

| Missing | Today |
|---|---|
| a positioned box beside the lines of a flex or grid item or a table cell columns cut, their lines not lining up | cut only where none of them has a line across the column's end, where Chrome cuts each where its own content allows |
| in columns, a box whose content goes on past its own height | what follows it starts after it, as in Chrome, but it has no part in the columns past its end, where Chrome gives it one of no height |
| a positioned box whose `top` puts it below a column break forced in its containing block | starts in the column the break starts, where Chrome counts the room the break leaves |
| in columns, a block of no height holding a float they cut, and a float holding lines beside other lines | the block stays in the float's first column, where Chrome gives it a part in each; the float's lines and those beside it stay together, where Chrome cuts each by its own |
| a `br` ending the last line a `-webkit-line-clamp` or `line-clamp` shows | no wider than before, where Chrome's is as wide as the ellipsis drawn in its place |
| a clamped line, or one cut by `text-overflow: ellipsis`, in a block whose lines hold boxes and no text | no ellipsis, where Chrome draws one |
| `line-clamp: auto` whose height holds no line | shows the first, where Chrome shows none and is no taller than its padding |
| `line-clamp: auto` whose last line fits but the padding below it in its block doesn't | the blocks after the clamp laid out whole, where Chrome's keep the clamp it first tried, one line lower |
| `-webkit-line-clamp` and `line-clamp` on one element | `line-clamp` wins whatever their order, where Chrome reads them as one property, the last declared winning |
| a float of a line a `line-clamp` shows, reaching below its last line | drawn whole, where Chrome cuts it at the end of that line |
| `line-clamp` or `-webkit-line-clamp` on a scroller itself | it scrolls to its last line shown alone, where Chrome counts the lines it hides too, which a page reads to tell that a text is cut |
| a float among the words of a line, in columns | cut with them where the columns balance, where Chrome makes the columns as tall as if it could not be cut |
| `box-decoration-break: clone` in columns | cut as for `slice`, where Chrome gives each part its own border and padding |
| a box of a set height whose top padding ends just where the column does | goes whole to the next column, where Chrome leaves the padding |
| the bottom padding of a table with a `min-height`, or last in a grid, where the column ends just above it | takes the table to the next column, where Chrome sends the padding alone |
| `column-height` and `column-wrap` (CSS Multi-column 2): columns of a set height, and the columns that do not fit going on in a new row of them | read, computed, interpolated and set by `columns`, but no column is cut by a height nor wrapped |

### Flex, grid and subgrid

| Missing | Today |
|---|---|
| vertical text in a flex container: `min-height: max-content` over `height: min-content` with no height set round it, `height: fit-content` in a row that stretches its items, an item of a height in percent | its lines break, or the box is as wide, otherwise than in Chrome: in a stretched row one line too wide where the longest word is longer than the row is high |
| the width of a flex column as wide as its vertical items, and of a grid whose two vertical items share too low a height | worked out after the height is shared, and once, where Chrome takes the column's before and sizes the grid's columns again after its rows |
| a grid or a flex column of a height in percent that holds vertical text, and vertical text after a word in a grid's item | the width of the items does not go by that height; the text after a word comes out 18 points longer than in Chrome |
| a wrapping flex column with a `max-height` in percent: in a grid whose rows have no height, or itself `inline-flex`, `width: max-content` and a side padding in percent | a few points off Chrome's tracks, and 10 points too narrow |
| a table with a cell of `width: 50%` in an `inline-flex` row | wider than in Chrome |
| a grid with `position: absolute` and a `max-height` lower than its rows | its rows share out that height, where in Chrome they keep their own and overflow it |
| an item over several rows or columns, one of them of less than `1fr` | the tracks a few points off Chrome's in some grids: 22 of 12,000 drawn at random still differ, these and the grids of the row above most of them |
| a grid item with an `aspect-ratio`, in a grid as wide as its content (a float, `position: absolute`, `max-content`), in a flexible row or column, or with a `max-height` or a `height: 50%` | the track does not always follow the other side of the item, where Chrome sizes the columns again by the height of the rows: 1,645 of 9,000 such grids drawn at random still differ |
| a block with an `aspect-ratio` whose content is higher, in a flex item or another box measured for its content | the box round it is as high as the ratio, and the content hangs out of it, where Chrome's box holds it |
| a picture of `height: 100%` in a grid item of `height: 100%` in an auto row | the item's row grows with the picture its own stretched height resolves, 3px past Chrome's row for a square picture (and its bottom margin's worth more with one), where Chrome keeps the row it sized (WPT css/css-grid/grid-items/replaced-element-015.html, which matches its reference all the same) |
| a subgrid of columns alone aligned on its baseline in its grid's row | stands where Chrome's does, but the row is a point taller than Chrome's, which keeps the row a point short of the subgrid's bottom |
| baseline alignment across a column right to left, or of a `vertical-rl` item in a horizontal grid | made up from the item's left border edge, a `vertical-rl` item's baseline measured as a `vertical-lr` one's: not checked against Chrome |
| a subgrid's own `repeat(auto-fill, …)` of names beside a grid's names on its lines | the grid's names stay on its lines, where Chrome drops some of them |
| the height of a subgrid's item sizing the grid's columns, in a subgrid of columns alone whose rows are not of fixed sizes | measured against the subgrid's rows of its last layout, on no row the first time: a percentage height or an aspect ratio there counts for nothing; on rows of fixed sizes it is as Chrome's |
| a nested subgrid of another direction or writing mode in a subgrid of columns or rows alone, its items on the outer subgrid's own tracks | their lines on those tracks are counted in the inner subgrid's frame |
| a container laid out in lanes (CSS Grid 3: `grid-lanes-direction`, `grid-lanes-pack`, `fit-tolerance`) | the properties read, computed and `fit-tolerance` interpolated, but no container is laid out in lanes |
| rules in the gaps of grids and flex containers (CSS Gaps: `row-rule`, `rule`, `column-rule` there, their lists and `repeat()`, `rule-break`, `rule-visibility-items`, `rule-overlap`, the rules' insets) | read, computed and interpolated as Chrome's, but only a multi-column container's column rules are drawn, by their first width, style and colour |

### Vertical writing modes

| Missing | Today |
|---|---|
| trimmed text (`text-box`) round a drop cap in `vertical-rl` | mostly 6 points off Chrome's place |
| a vertical float or inline-block among words, beside a `span` that holds a block, in a parent with a `max-height` alone | its lines break at the window's height, where Chrome's break at the `max-height` |
| a `max-height` in percent smaller than the longest word of vertical text | the box is as low as the word, where Chrome's is as low as the share |
| horizontal text placed in a vertical container of `min-height: max-content` | stands lower than in Chrome |
| `position: sticky` in a scroll container of vertical writing mode other than the viewport | not checked against Chrome (in a vertical root's viewport it is) |
| the content of a scroll container of vertical writing mode and `direction: rtl` with a horizontal bar | placed against its padding box's bottom, the bar's room in it, where Chrome places it at the scrollport's top |
| the viewport's bars and corner under a root of vertical writing mode, as Chrome draws them | not compared in pixels: headless Chrome hides a window's own bars in a picture |
| a size container query on a box of vertical lines: `width`, `height`, `inline-size` and `block-size` | read as in horizontal lines, the inline size the width |
| the rules between columns of a multi-column box of vertical lines | drawn as if its columns stood side by side |

### Line boxes and boxes of text

| Missing | Today |
|---|---|
| a line beside a float wider than its block: of an empty `span` with a padding, or of text that does not wrap with a float of no height on the other side | the span goes under the float with the `br` after it, and the text stands beside, where Chrome leaves the span beside and sets the text below |
| the line of a `br` between two floats from outside its paragraph, one of them wider than the room left | set under them, where Chrome leaves it beside |
| the box Chrome puts round what a `details` shows after its `summary` (`::details-content`) | none: in a flex `details` each child is an item, where Chrome has one for them all; an inline `summary`, or a `::after` past bare text, shares a line with it, where Chrome starts another |
| `alignment-baseline`, `dominant-baseline`, `baseline-source` and `baseline-shift` | computed, animated and read back; an inline box lines up by `vertical-align` alone |
| `text-indent`'s `hanging` and `each-line` | computed, moved and read back; the first line alone is indented, by the length as given |
| lines beside a float with a `shape-outside` | go round the float's margin box, where Chrome wraps them round its shape, grown by `shape-margin`, or round its picture's pixels above `shape-image-threshold` |
| a `br` with nothing but white space and floats after it | has no box (`Box()` is empty), where Chrome gives it one on its line |
| a line of `sans-serif`, `serif` or `monospace` text in the Chrome suites | drawn with Go and Go Mono, where Chrome on macOS draws the machine's Helvetica, Times and Courier, its ascent widened by 15%: a baseline a point below Chrome's at 16, 20 or 24 px, alike at 12 and 32; a line of a face both draw matches Chrome's to the layout unit (decision 0217) |
| a line of the machine's Courier on macOS (`ui.SystemFonts()`) | as tall as Chrome makes it on a page of it alone; on a page holding other faces Chrome's is a device pixel taller or shorter at some sizes |
| an inline box of text in `monospace` at `12px/1` | its content area a point taller and higher than Chrome's (15 points from 6, where Chrome's is 14 from 7) |
| an `img` whose picture is broken, as tall as its attributes' proportions make it (`width: 100%; height: auto`) | stands on its line by its bottom, where Chrome's stands by the line of its icon and alt text inside it: its line is 3 points taller than Chrome's; one with alt text stands by its bottom too, where Chrome's stands on that text's line |
| a `summary`'s marker in a font without ▸ | measured with ui's fallback face for the triangle, where Chrome on macOS takes 1.06em whatever the font: about 3 points narrower at 16px |

### Ruby

| Missing | Today |
|---|---|
| `display: block ruby`, and a ruby blockified as a float, out of the flow or a flex or grid item | laid out as a block of its content, its annotations among its lines, where Chrome lays its bases and annotations out as an inline ruby's inside a block |
| an annotation wider than its base beside text (`ruby-overhang`) | its column as wide as it, where Chrome lets it overhang the text on either side by up to half its font size |
| an annotation on a block's first line, or after a line whose leading would hold it | the line grows by what the annotation stands above it ([decision 0282](../99-decisions/0282-a-ruby-is-a-line-of-columns-each-an-annotation-on-its-base.md)), where Chrome lets it reach into the margin above the block and into the line before's leading |
| an `rb`'s box | as wide as its text, where Chrome stretches it across its column |
| a line narrower than a ruby's base | the ruby stays whole and runs past it, where Chrome breaks the line inside the base and its annotation |
| an annotation under a base with nothing in it but boxes (`ruby-position: under`), alone on its line | the line grows by what the annotation stands under it, where Chrome's does not |
| the annotations of a ruby whose bases differ in height | each stands on its own base, where Chrome sets all of them on the highest |
| an annotation on a base set by `text-combine-upright: all` | by the em box of its text, up to 3 px from Chrome's in Go at 40 px |
| `ruby-overhang` | not a property ui knows |
| `ruby-align` in a right-to-left ruby | the room `space-around` and `center` leave at a base's ends is on both sides, where Chrome puts it all on the left |
| a right-to-left ruby whose base ends on punctuation | the punctuation goes to the left of the base, where Chrome orders it with the annotation's text and leaves it on the right |
| `text-align: justify` and `text-align-last` round a ruby | a column is one unit of its line, none of its space shared out, where Chrome spreads its bases |
| `display: ruby-base`, `ruby-base-container`, `ruby-text-container` | invalid, as in Chrome; an `rb` and an `rtc` are the content they hold |
| an element of `display: ruby-text` outside any ruby | laid out as a block, where Chrome's is inline |
| a float in a ruby's annotation (`css-ruby/ruby-float-handling-001`) | laid out as an annotation's content, as in Chrome, which fails the test too |

### Old pages

| Missing | Today |
|---|---|
| the presentational attributes but those [read](03-css.md): `link`, `vlink` and `alink` on `body` | read, and they do nothing |

### Containment and sizes

| Missing | Today |
|---|---|
| `transform-style` | not read. In Chrome `preserve-3d` makes an element the containing block of its fixed and absolute boxes, and has it stack on its own |
| `will-change` on a table row or on an inline element | a row holds no fixed or absolute box, and an inline element none either; an inline element that names `opacity` or `filter` does not stack on its own, where Chrome's does |
| a fixed or absolute box in a transformed table row or row group, or in an inline element with a `filter`, and an absolute one in a positioned table row | placed by the next element up that holds it, where Chrome places it by the row or the inline element |
| `contain: layout` and `style`, and the layout and style containment `strict`, `content` and `content-visibility` bring | read and computed; style containment keeps the counters a subtree increments or sets inside it (a size container's too), the rest applied to nothing: no formatting context, containing block or stacking context of their own, quotes not kept in |
| the stacking context and the containing block for positioned boxes that `contain: paint` makes | its clip alone, to the padding box |
| `content-visibility: auto` | read, and skips nothing: every box is laid out and drawn, none size-contained for being far from the viewport |
| `overflow-clip-margin` on a box with rounded corners | the widened clip is a rectangle, where Chrome rounds it by the box's radii |
| `aspect-ratio: auto` with a ratio on a replaced box of no natural ratio (an `iframe`) | the ratio left out, where Chrome uses it |

## Backgrounds and borders

| Missing | Today |
|---|---|
| `box-decoration-break: clone` on a box cut by columns | sliced: its borders, padding, corners and shadow are on its first and last parts alone, where Chrome gives each part its own. An inline element over several lines has them on each |
| `background-clip: text` on the root or `body` painting the canvas | the canvas is painted whole, not clipped to the text |
| `-webkit-text-stroke` | refused |
| a scaled picture's tile seams, the gaps of `background-repeat: space` | each tile keeps its own edge, where Chrome blends across: about a pixel row; a gap of a fraction of a pixel is a whole pixel or none, where Chrome blends it |
| a `border-image-slice` of `100%` without `fill` | the picture drawn whole over the border box, where Chrome draws its corners alone |
| a transition hint in a repeating gradient whose two stops fall on either side of the period's cut (the first stop placed past the line's start, the hint by the last stop) | left out: the blend is even there, where Chrome bends it |
| `image(light-dark(…))` given to `mask-border-source`, alone or inside a `cross-fade()`, in the dark scheme | the light side's colour; alone, it is written back as the dark side's, and in a `cross-fade()` a gradient beside it takes the dark side's |
| `currentcolor` in a gradient, a `cross-fade()` or an `image()` that a child takes by `inherit` | the parent's colour, drawn and written in the child's `getComputedStyle` text, where Chrome gives the child its own colour |
| a gradient as `mask-border-source` | its first word taken for the picture's address, joined to the sheet's; read back as written |
| a gradient in a `cross-fade()` anywhere but a background | left out of the picture composed on the CPU (a border image, a mask, `content`, a list marker), with a warning; a background draws it on the GPU |
| a gradient in an `image-set()` in `content`, `mask-border-source` | read back as written, and no picture shown |
| a background `cross-fade()`'s sum where two half shares meet | a level low (254 for 255): each picture is drawn into the GPU's 8-bit group before the sum, where Chrome rounds the sum whole |
| a `cross-fade()` of pictures of shapes of unlike sizes, composed | each is drawn at the composite's size and summed, its edges a few levels off a single picture drawn with both, where Chrome's one pass matches it |
| the `filter()` image function anywhere but a background (`mask-image`, `border-image`, `content`, a list marker, inside a `cross-fade()` or an `image-set()`), and a `url()` among its filters | refused, as Chrome refuses it everywhere |
| a `blur()` or a `drop-shadow()` in a `filter()` background that repeats | goes over from one copy of the picture to the next, where the specification cuts it at each copy; the filters of colour alone are exact |
| `image()`'s `ltr` and `rtl` tags | read and written back, the picture never mirrored for `rtl` |
| `image()` with several pictures, `image("a.svg", "a.png", "a.gif")`, the first that loads shown | refused: one picture, with a colour or not |
| the round dots of a dotted side over three device pixels wide; the squares of one one or three pixels wide | the dots a shade darker at their smoothed edge than Chrome's; the squares laid out as measured on sides two pixels wide, unchecked at the other widths |
| `background-position-x: x-start` and `x-end`, `background-position-y: y-start` and `y-end` | taken as left and right, top and bottom, whatever the writing mode and direction, and read back as percentages, where Chrome keeps the keywords |
| `corner-shape` and the `corner` shorthands drawing a corner as its superellipse (a bevel, a scoop, a notch, a squircle) | read, computed and interpolated as Chrome's, every rounded corner drawn round |
| `border-shape` drawing the border between its outer and its inner shape, and hit testing by them | read, computed and interpolated as Chrome's, the border drawn and hit by the box |
| a gradient, or a picture spaced out by `background-repeat: space`, tiled more than 4,096 times over its box | stops at the 4,096th copy, where Chrome tiles the box whole; a picture repeated edge to edge past that many is drawn once, repeating, and fills the box |

## Styles

The cascade, animations, fonts, values, filters, clips and masks, forms, anchors, scrolling, custom properties and queries.

### Sheets and the cascade

| Missing | Today |
|---|---|
| a page that shows its own scripts or styles (`style { display: block }`), or its `title` | not drawn, where Chrome shows their code: `getComputedStyle` says `block`, and there is no box |
| an `@import` inserted with `InsertRule` after other rules | followed, where Chrome refuses the insertion |
| the charset a sheet is served with, through `web.Sheets` | not read: the sheet is decoded by its byte order mark, its `@charset` and the importing sheet's encoding alone ([decision 0230](../99-decisions/0230-a-sheet-is-decoded-as-css-syntax-decodes-bytes.md)) |
| the rules nested in a style rule as objects of their own (a style rule's `cssRules`, `CSSNestedDeclarations`), an `@scope`'s | read and applied, but `Sheet.Rules`, `InsertRule` and `DeleteRule` reach the top-level rules only, each with all it holds |
| an `@scope` of no start, in a `style` element's sheet | rooted at the root element, where Chrome roots it at the `style` element's parent; ui's sheets have no element |
| an `@scope` of no start nested in a style rule (`.a { @scope to (.b) { … } }`) | rooted at the root element, where Chrome roots it at the style rule's elements |
| `:scope` in an `:is()`, `:not()` or `:where()` inside a `:has()` | the element the `:has()` is on, where Chrome reads the `@scope`'s root or the root element |
| a rule nested in a rule of pseudo-elements (`.a::before { &:hover { … } }`) | matches nothing, as `:is()` of a pseudo-element; its declarations after a nested rule apply, as in Chrome |
| `<meta name="color-scheme">` | not read: ui reads no page's `head`; a program reading a page puts `:where(:root) { color-scheme: … }` in a sheet of its own ([decision 0126](../99-decisions/0126-an-element-is-drawn-in-the-scheme-its-color-scheme-allows.md)) |
| shadow trees (`attachShadow()`, `<template shadowrootmode>`, `<slot>`) and an element moved into one (`moveBefore()`) | none: a page's elements are one tree, so light's `attachShadow()` throws and a declarative shadow root stays a `template`; an element moved under a host is laid out as the host's child, where Chrome lays out only what a slot takes |

### Animations and transitions

| Missing | Today |
|---|---|
| an animated `border-image-width` from a length to a percentage | flips, where Chrome makes a `calc()` |
| the translation of an interpolated transform's matrix to Chrome's digits (`matrix(1, 0, -4.45, 1, -377.91, 85)`) | worked in single precision, so its fifth digit may differ (`-377.9`) once the computed number is written with six |
| an animated `background-image`, `mask-image` or `border-image-source` between two pictures | flips halfway, where Chrome cross-fades them |
| `overlay`, in a transition or anywhere | not read |
| `@starting-style` of an element whose ancestor leaves `display: none` | not read: only the element's own leaving |
| an element's own transition of a property it inherits, while a transition above its parent moves it | follows the moving value, where Chrome runs it on to the end value |
| `animation-composition: add` or `accumulate` on a property other than lengths, numbers, colours, `transform`, `box-shadow`, `filter` and `font-weight` (positions, sizes, grid tracks…) | replaces, where Chrome adds; two basic shapes of one kind and border-image slices, widths and outsets add as Chrome's |
| `animation-composition: add` or `accumulate` on the colours of a list (`box-shadow`, `filter`, the gap rules) that have one same opacity below 1, what is under them too | mixes them with it, where Chrome keeps the opacity and adds the channels, as ember does for a colour alone |
| two animations of one longhand, the first leaving the range of a list's values (`box-shadow`, `filter`, the gap rules) or giving an integer (`z-index`, `order`) | each value is brought into range, or rounded, before the second takes it, where Chrome does so once, at the end |
| an `animation-name` that is no plain word (`"two words"`), read back | computed as a string, where Chrome writes a word with escapes (`two\ words`); it runs the same keyframes |
| `animation-timeline`, `animation-range`, animations of `::placeholder`, the animation objects of a page's script | not read |
| animations of `::marker`, `::first-line` and `::first-letter` | their `animation-*` properties computed, as `getComputedStyle` reads them, but no animation runs on a pseudo-element: what it would move keeps its value |
| `path()` transitioning to another `path()` with the same commands | flips half way; Chrome moves each point |

### Fonts

| Missing | Today |
|---|---|
| what is left of `@font-face` and variable fonts | A variable font's `MVAR` (its metrics stay the default instance's), `font-named-instance`, the `opsz` axis `font-optical-sizing: auto` sets (the property is computed and read back, but draws nothing), and `ital`/`slnt` from `font-style` are not read (an `oblique` angle is computed, animated and read back, but any angle other than 0 draws as `italic`), nor variations of `CFF2` outlines or of the machine's fonts (`ui.SystemFonts()`); a page's text in its block period is checked against ember's own clock, Chrome's timing of it only at its end (which font a late file leaves); `CFF2` outlines are not read, nor a WOFF or WOFF2 packing a collection. Done already: fetched with `ui.FetchFonts` ([decision 0099](../99-decisions/0099-a-pages-fonts-are-fetched-and-woff2-is-read-in-pure-go.md)), its widths, size, metrics and kerning read ([decision 0143](../99-decisions/0143-a-faces-look-and-the-faces-a-family-has-follow-its-sheets.md)), variable fonts drawn at their instance and `font-display` timed ([decision 0148](../99-decisions/0148-variable-fonts-are-read-in-pure-go-and-font-display-is-timed-on-the-documents-clock.md)). |
| a text shadow of a colour glyph | the glyph's picture cast in its own colours, where Chrome casts its shape in the shadow's colour ([decision 0172](../99-decisions/0172-colour-fonts-are-drawn-in-pure-go-as-pictures-of-their-glyphs.md)) |
| `COLR` variations, a palette `palette-mix()` mixes | a variable colour font's paints are drawn at its default instance; a `palette-mix()` is computed and read back, and `font-palette` moves through one in transitions and animations, but the mixed palette is drawn as the normal one |
| made-up faces | a bold or italic is made up from an `@font-face` family's face as Chrome does, but not from ember's faces nor the machine's (`ui.SystemFonts()`), which draw their closest face as it is; `font-synthesis-position` is read and does nothing (`small-caps` left out draws the letters as they are, [decision 0148](../99-decisions/0148-variable-fonts-are-read-in-pure-go-and-font-display-is-timed-on-the-documents-clock.md)) |
| `font-stretch` | chooses among a family's `@font-face` faces; the machine's families are not chosen among by width, and no face is stretched |
| a font that Linux lacks | the one of its widths stands in for Arial, Helvetica, Times New Roman, Times, Courier New and Courier (Liberation, or Arimo, Tinos and Cousine); another name is passed over, where Chrome also takes what the fontconfig library has under that name |
| the advances of a font of pictures alone, as Noto Color Emoji | the font's own, where Chrome on Linux takes those of its pictures: 0.2 % wider, and a line a point lower at some sizes |
| a bitmap colour font's advances on Windows | its outlines' advances, as Chrome on macOS and Linux takes them, where Chrome on Windows gives a font with `sbix` or `CBDT` strikes whole-pixel advances (its "ABC abc" at 30px: 147 points, not 146.72); ui lays out alike everywhere |
| `ex` in a bold or italic the engine makes from another face | the x-height of the face it is made from, where Chrome measures the thickened `x` |

### The system's preferences and looks

| Missing | Today |
|---|---|
| Windows' and a Linux desktop's preferences told as they change | asked again only when one of the program's windows gains the focus, so a change made while it keeps the focus (a hotkey, a script) waits for the next: ember speaks no D-Bus to hear the portal's `SettingChanged` and does not listen to `WM_SETTINGCHANGE`; a desktop with neither a portal, GNOME's settings, KDE's nor GTK's files says nothing ([decision 0155](../99-decisions/0155-the-system-says-its-contrast-forced-colours-and-selection-colours-read-only.md)) |
| the system's own system colours | Chrome's on macOS and Linux, and on Windows those it is installed with ([decision 0329](../99-decisions/0329-the-system-colours-on-windows-are-windows-own.md)). Chrome reads them from the system, so it follows an owner who changed theirs, and has others on Linux for `Highlight`, `SelectedItem` and their texts. A focused listbox's selected rows follow `SelectedItem`; a disabled one is black on #dcdcdc, where Chrome on Windows and Linux has white on #c8c8c8 |
| a hovered accent on Linux | shaded as Chrome on macOS and Windows shades it, where Chrome on Linux draws a hovered range or checkbox in its accent at rest (pressed, it shades it as the others) |
| a bold listbox's group label on Windows | a line of the font's height, as Chrome on macOS and Linux, where Chrome on Windows sets it 20 points high for 17; ui lays out alike everywhere |
| a fetched face's vertical lines on Windows | as long as Chrome on macOS and Linux runs them, where Chrome 156 on Windows runs the last lines of the vertical selection test's face further, so 242 of its 1,428 presses past ui's line ends land inside Chrome's |
| a select's line at `line-height: normal` on Linux | its font's normal line, as Chrome on macOS makes it, where Chrome on Linux makes a select's a point shorter than the font's other lines (Go Regular at 16px: 17 points, not 18); ui lays out alike everywhere |
| an initial letter's box on Linux and Windows | as wide as its letter's ink, as Chrome on macOS makes it, where Chrome on Linux and Windows rounds the ink out to whole pixels, up to a pixel wider on each side; ui lays out alike everywhere |
| a dark control's hover and press, a dark select's chevron, meter's dark fills, an iframe whose scheme isn't its host's | a hovered or pressed button keeps its dark face, the chevron stays dark, a meter fills in its light colours, and an iframe's canvas is never made opaque, where Chrome draws its own dark ones and backs an iframe of the other scheme |
| a touch-only device from the system | the program's answer alone (`ui.TouchOnly`): no system is read for it ([decision 0139](../99-decisions/0139-colours-in-any-space-are-worked-out-in-srgb-as-the-cascade-reads-them.md)) |
| `forced-colors: active` | answers the query, where Chrome also forces the system's colours on the page |

### Values and colours

| Missing | Today |
|---|---|
| a computed angle or length read through Typed OM at its full precision (`offset-rotate: 3.14rad` → 179.9087476710785) | read from the computed text, six significant digits (179.909) |
| a computed value before `getComputedStyle` resolves it (`transform: translate(50%, 50%)`, an inset `auto` under `position-area`, a one-value `background-size`) | not given: ui hands a page the resolved value only, so light's `computedStyleMap()` reads a matrix, pixels and two values, where Chrome's reads the computed value |
| `ex`, `ch` and the font's other units in a media query's length | measured in ui's initial font (Go, 16px), where Chrome measures in its default font (Times on macOS): a bound between the two is answered otherwise |
| the media feature `resizable` | unknown: neither it nor its `not` holds, where the draft of the windowing controls has it say whether the window can be resized |
| a corner or a centre in `-webkit-linear-gradient()`, `-webkit-gradient()`, the prefixed repeating gradients | keep their warning under `ui.BrowserSheets()`: Chrome reads them and ui cannot |
| a colour out of sRGB (`color(display-p3 1 0 0)`, a far `lab()`) | clipped to sRGB, as Chrome draws it on an sRGB display; ui draws no wider gamut |
| a `line-height` adding a percentage to a `sign()` of one (`calc(20px * sign(50% - 49px) + 150%)`) | the sum, the percentage outside `sign()` of the font size, where Chrome computes `0px` |
| `currentcolor` in a `cross-fade()`, or in an `image()` anywhere but a background, while the element's `color` fades | drawn in the colour before the fade until it ends, where Chrome follows it at each frame: the picture is composed once, by its address |
| `currentColor` in `color-mix()` or a relative colour, inherited | worked out on the element that declares it, where Chrome keeps the function and works it out again on each child that inherits it |
| `min()` and `max()` of percentages alone (`min(1%, 2%, 3%)`) read back by a page | worked out by light to one value before ui is asked, where Chrome keeps the function until the percentage is resolved, writes `min(1%)` as `calc(1%)` and `-0%` as `0%` |
| a `stroke-width`, `stroke-dasharray` or `stroke-dashoffset` that adds a length to a percentage (`calc(1px + 50%)`) | read back as Chrome's; an `svg` is drawn by the percentage alone |

### Filters, blending and opacity

| Missing | Today |
|---|---|
| in a `filter` element named by `url(#id)` on an element: `feTile`, the `k1` term of `feComposite`'s arithmetic, and the primitives the svg package does not draw | a clear result, `k1` left out ([0165](../99-decisions/0165-a-filter-element-runs-on-the-gpu-over-an-elements-picture-and-a-drop-cap-is-a-trimmed-float.md)) |
| a `filter` element named by `url(#id)` whose region reaches past a tenth of the element's box round it | drawn, but the element is culled by its box grown by a tenth, as the default region: scrolled almost out of view, what lies past that is not drawn |
| a `url(#id)` filter's steps in linear light | each picture between them is 8 bits a channel, so the darks band a little where Chrome's stay smooth |
| `mix-blend-mode: plus-lighter` over a backdrop seen through | added in encoded colours and drawn over the backdrop as the colour and alpha that make the sum: exact on an opaque backdrop, near it where the backdrop is translucent |
| a backdrop filter inside an isolated group that is no backdrop root (`isolation: isolate`, a `z-index` holding a mixed element) | reads the group only, where Chrome reads on to the backdrop root ([decision 0130](../99-decisions/0130-a-mixed-element-reads-its-group-so-far-as-a-picture.md)) |
| a mixed element or a backdrop filter reaching the page | mixes with the Document's canvas, not with what the game drew under the Document |
| `opacity` below 1 on an ancestor of an element drawn as a picture, itself not one | each of its pictures and boxes faded apart, where Chrome fades the ancestor as one |
| a filtered inline element holding absolute boxes | drawn unfiltered over it, placed by the nearest positioned block ([decision 0118](../99-decisions/0118-a-filtered-element-is-a-picture-drawn-through-wgsl-effects.md)) |
| a blur reaching past the window | what lies past the window's edge is not blurred in |

### Clips, masks and transforms

| Missing | Today |
|---|---|
| a `clip-path` inside another's (one on an element held by one) | the inner shape cuts, the outer one only by its bounds ([decision 0119](../99-decisions/0119-a-clip-path-is-a-mask-the-gpu-cuts-by-and-an-outline-the-pointer-is-tested-against.md)) |
| `clip-path` on an inline element over several lines | placed in the box round all its lines; not compared with Chrome |
| a `polygon()` with `round` (`clip-path`, `shape-outside`, `offset-path`) | its corners drawn sharp, where Chrome rounds them by that length; it computes and moves as Chrome's |
| a gradient of one colour stop | refused with a warning, where Chrome draws the one colour |
| a transition hint in another unit than its stops, in a gradient whose colours mix by a method or in a modern syntax (`in oklab, red, 30px, blue`) | drawn as if it were not there: the stops are mixed before the box is known, and the hint's place on the line needs it; legacy colours in sRGB, mixed in the paint, bend right in every unit |
| an element with a `mask-border` | drawn unmasked, where Chrome masks it by the picture cut in nine; its longhands compute and animate, and `-webkit-mask-box-image` masks |
| a pointer in the corner a rounded border cuts off | hits the box, where Chrome lets it through to what is under it |
| a box with an `offset-path` | stays where layout puts it, where Chrome moves it along its path by `offset-distance`, turned by `offset-rotate`; the five `offset-*` longhands compute, animate and read back as Chrome's |
| a 3D transform: `transform`'s 3D functions, `perspective`, `perspective-origin`, a 3D `translate`, `rotate` or `scale` | kept, computed, interpolated and read back as Chrome's, drawn flattened: no depth and no perspective ([decision 0267](../99-decisions/0267-3d-transform-values-are-kept-and-drawn-flattened.md)) |
| `backface-visibility: hidden` | computed, never drawn: a box turned away is drawn as its front, where Chrome hides it; 3D transforms are drawn flattened ([decision 0267](../99-decisions/0267-3d-transform-values-are-kept-and-drawn-flattened.md)) |
| `transform-style` | not a property ui knows: absent from `style` and from `CSS.supports`, where Chrome computes `flat` or `preserve-3d`; 3D transforms are drawn flattened either way |
| `clip-path: url(#id)` naming an SVG `clipPath` of `clipPathUnits="objectBoundingBox"`, a `transform` in or on the `clipPath`, children other than `path`, `rect`, `circle`, `ellipse` and `polygon` (`text`, `use`, a `g`'s own transform), or a `clipPath` a script changes after the clipped element was styled | the first clips nothing, transforms are ignored, the other children are left out, and a change is seen only when the clipped element is styled again; a `clipPath` of user-space units clips by its paths, rects, circles, ellipses and polygons as Chrome's |
| a point within about 0.4 pixel past a turned box's corner, its pixel square just short of it | misses it, where Chrome hits it: its edges are hit as Chrome's ([decision 0219](../99-decisions/0219-a-transform-holds-fixed-boxes-and-a-point-hits-through-it-as-its-pixel-square.md)) |
| the seams between tiles of a repeated picture, and a gradient tiled by `background-size`'s hard stops and tile edges, under a rotation or a skew | drawn each tile alone, stepped from pixel to pixel where Chrome draws one tile picture repeated and filtered across its seams; a turned or skewed picture's, border's and border-image's own edges are anti-aliased as Chrome's ([decision 0220](../99-decisions/0220-a-turned-pictures-and-borders-edges-are-covered-by-their-distance.md)), a dashed or dotted side's and a border-image's inner edges, without `fill`, still stepped |
| a square clip inside a rounded one, both under a rotation or a skew (an `overflow: hidden` box with a `border-radius` holding a scroller, under `rotate`) | cuts as the rect round it on the screen, where Chrome cuts it turned |
| a mask inside an element's `clip-path` | the mask cuts, the clip-path only by its bounds ([decision 0133](../99-decisions/0133-a-masked-element-is-a-picture-cut-by-the-picture-of-its-mask.md)) |
| `mask-image: url(#id)`, an SVG `mask` element | drawn as a picture that is not there: nothing of the element shows |
| a gradient as `-webkit-mask-box-image`'s source | refused with a warning: only a picture's `url()` is cut in nine |
| a masked element under a rotation or a skew | hit in its border box, where Chrome reaches about half a pixel further |
| a masked element on a surface other than `twod.Canvas` | drawn unmasked, but for the one-colour icon |

### Forms

| Missing | Today |
|---|---|
| `autofocus` in a page framed in another page | gives no focus, where a browser gives it if both are of the same origin: a Document does not know of origins |
| `autofocus` given by a script to an element already in the page | gives the focus if the page gave none yet, where a browser reads it only as the element comes in |
| the focus on an element that is no control, given a `tabindex` or an `href`, with a `disabled` attribute | it takes none, though a click still reaches it; in Chrome the attribute means nothing there and it takes both |
| a `pattern` of a property of strings (`\p{RGI_Emoji}`), an emoji or case-mapping property (`\p{Emoji}`, `\p{Cased}`), a script's short name (`\p{sc=Grek}`) or `Script_Extensions`, or a group name used twice | constrains nothing, where Chrome reads it ([decision 0159](../99-decisions/0159-a-pattern-is-read-as-javascript-and-a-form-is-submitted-by-its-button.md)) |
| a typed email's `Value` | the address as typed, where Chrome's value holds its domain in punycode |
| a form's submission | Chrome's validation bubble is not shown, and nothing is sent: `action`, `method`, `formaction`, `target` are the program's to read |
| `interactivity: inert` | computed and inherited, as `getComputedStyle` reads it, but the subtree stays focusable, clickable and found by a search, where Chrome makes it inert as the `inert` attribute does |
| the images of a `cursor` (`url()`, `image-set()`, `light-dark()` of those, with their hot spots) | read and kept, and the list's keyword is the cursor shown, where Chrome shows the first image it can load |

### Anchors and popovers

| Missing | Today |
|---|---|
| `container-type: anchored` | refused with a warning |
| `@position-try` inside `@media`, `@container` or `@supports` | applies whatever the condition says |
| `anchor()`'s `start` and `end`, and `position-area`'s logical keywords, in a box of another writing mode or direction than its containing block | read the positioned box's own writing mode and direction, where Chrome reads its containing block's |
| `position-visibility: anchor-valid` | read and computed, and hides nothing |
| a transition of `overlay` on a dialog | computed none, or auto in the top layer, as Chrome; a closing modal dialog leaves the top layer at once, where Chrome keeps it there while the transition runs, as ember does a popover |
| an anchored box placed in a grid area of its containing block | its anchors are measured from the containing block's padding box, not the grid area |
| a box anchored to a scrolled anchor | laid out again on the frame the scroll moves its anchor: right, but a layout where Chrome moves it by the scroll |
| `interestfor`, popover `beforetoggle` that a callback cancels, `showPopover()` and `hidePopover()` as DOM events | not read: no interest invokers, and `Toggled` is told after the change |
| a `position-try-fallbacks` holding a `position-area`, while a transition or an animation moves it | read back as declared, where Chrome writes the value it moves through |

### Scrolling

| Missing | Today |
|---|---|
| a trackpad's or a smooth wheel's scroll on X11 | counted as a mouse's notches, as GLFW reads X11's core buttons only, where Chrome reads XInput2's smooth scrolling ([decision 0175](../99-decisions/0175-relative-snaps-keep-their-unsnapped-axes-and-a-held-track-pages-on.md)) |
| a high-resolution wheel's turn on Windows, of parts of a notch | moved at once by its points as a trackpad's, where Chrome glides it as a part of a notch; a precision touchpad's that Windows sends as a whole notch glides as a notch |
| a container snapping on both axes whose areas are as big as its snapport or bigger | an area bigger than the snapport lets the scroll rest anywhere it covers it, and one as big is aligned as any, where Chrome dodges the areas that intrude on it and sometimes stays put where none meets the scroll ([decision 0175](../99-decisions/0175-relative-snaps-keep-their-unsnapped-axes-and-a-held-track-pages-on.md)) |
| the arrows and Space with nothing focused on a Document without `ScrollingViewport()` | left to the game, where Chrome scrolls ([decision 0169](../99-decisions/0169-the-users-scrolls-glide-on-chromes-curves-and-two-axis-snaps-land-where-both-areas-show.md)) |
| `overscroll-behavior` on a touch's scroll, `overscroll-behavior: none`'s bounce | ui scrolls by no touch and bounces nothing: `contain` and `none` stop the chain alike |
| `scroll-state(scrollable: …)` asked of the root, for the viewport's scroll | answers none: ui answers it for scroll containers only |
| a snap area under a `transform` that columns cut | snapped to with each of its parts turned on itself, as CSS Fragmentation has it, where Chrome snaps to it turned as if no column cut it |
| the snap events `scrollsnapchanging` and `scrollsnapchange` (CSS Scroll Snap 2) | not fired, and `onscrollsnapchanging` not an attribute of an element |
| an atomic inline in a scroller, moved out of reach or of no size | holds the scrollable overflow open by what it shows alone, where Chrome counts it where the flow put it, its end margin and the scroller's end padding past it, as ui does for a block |

### Custom properties, functions and queries

| Missing | Today |
|---|---|
| a `style()` query compared with a custom property whose value differs only in its white space (`--d: 1px  2px`) | equal, where Chrome compares the text as written |
| a registered `<transform-list>` interpolated between lists of other functions, a `<length-percentage>` or `<transform-function>` holding `min()` or another function over a percentage | flips halfway, and the value is unset, where Chrome interpolates the matrices and keeps the function |
| a registered `<color>` in a space other than sRGB (`oklch(…)`), `<image>` and `<url>` values | computed as `rgb()`, and written as given, where Chrome keeps the colour's space and makes the url absolute |
| the white space of a custom property's value, unregistered or of syntax `*` (`--a:  a   b`) | one space where the value had several, where Chrome keeps it as written |
| two animations of one registered custom property, the second taking the first's value past its range or between two integers | takes it kept to the range, and rounded, where Chrome takes it whole |
| a custom function's typed result or parameter holding a unit of the font, called in `font-size` (`font-size: --f(2em)`) | computed against the parent's font, no cycle looked for; unchecked against Chrome |
| `@container` inside `@function` | dropped with a warning |
| `inherit(--name)`, the function | not substituted, as in Chrome 158, which has not got it either |
| `all` in `@position-try`, and one whose variable holds more than a keyword (`all: var(--w)` of `7px`) | dropped with a warning, and `unset`; Chrome takes the first, and gives each property the text of the second |
| `revert-rule` as the `result` of a custom function | kept as written in a custom property |
| `ident()` (`ident("my" var(--part))`), and an identifier it builds naming the custom property of a `var()` | not substituted: a custom property keeps the function as written, the `var()` and `attr()` inside it worked out, and another property's declaration holding it is dropped, so an earlier one applies, where Chrome builds one identifier and makes a value it cannot take invalid at computed-value time |
| container queries nested more than eight containers deep, each answer moving the next | answered as far as the eighth in one layout, the rest the next frame |

## Windows

| Missing | Today |
|---|---|
| a header merged with the title bar on Windows and Linux | `platform.OwnTitleBar()` keeps the system's title bar there, and `app-region: drag` does nothing |
| `env(titlebar-area-*)` in an `iframe`, and the overlay's `geometrychange` | undefined in a framed Document; a change restyles, with no event |
| `env(viewport-segment-*)` and its indices, `env(preferred-text-scale)`, `safe-area-max-inset-*` | not defined: a fallback is taken, none with indices |
| the pointer's events for a pen or a finger, `pointerId`, `pointerover`/`out`, and `preventDefault` on a press | the mouse's buttons only, and a press always goes on to focus, click and select |
| a key's repeats told apart, and `keyup` | `OnKey` hears repeats as presses in a text field, and no release |
| the title tooltip's own delay and look per system | Chrome's on Windows and Linux everywhere (half a second, 10 and 15 points from the pointer); macOS's native tip shows later |
| a `role="menu"` shown without an opener closing on a choice | stays open: its item's callback removes `open` |

## Frames

| Missing | Today |
|---|---|
| a press on the page while a framed select's list is open | closes the list and goes on to the page, where Chrome's list, a window of the system's, takes the press on macOS ([decision 0166](../99-decisions/0166-a-page-replays-round-its-covered-live-parts-and-a-framed-list-shows-over-the-window.md)) |
| a framed select's list where the outermost Document is not a window's (drawn by a canvas element or a 2D entity) | kept inside that Document's canvas, not the window |
| a selection running from a page into its frame, and select all over both | each Document selects its own text, one at a time |
| a live part (a frame, a canvas, a caret) in an `opacity`'s, a filter's or a mask's picture | its stacking context is drawn again each frame, the page replayed round it; in a picture of the whole page (a blend mode on the root) the page is painted each frame |
| `scrolling="no"`, `allowtransparency`, `loading`, `sandbox`, `allow`, `name` | not read: what a frame may do is the program's |
| a panic of a framed Document outside its own frame: a call the program makes on it, a fetch it started | the program's own, with or without `ui.Guarded()` |
| a control taken out of its Document (a field, a canvas, an `iframe`) | its node and state stay held by the Document until the Document goes; an `iframe` lets go of what it showed |

## Pictures

| Missing | Today |
|---|---|
| an animated picture out of view under a transform, or in a box paint can't bound (`Box.Loose`), or with `EMBER_UI_CULL=off` | plays on, as paint draws it, where Chrome stands it still when none of it shows; one scrolled out of the viewport or of a scroll container stands still as in Chrome ([decision 0167](../99-decisions/0167-pictures-load-play-and-choose-again-when-a-desktop-chrome-does.md)) |
| an animation out of view for more than one play of a picture played a number of times | counts the plays it missed as one, as Chrome is assumed to; only one played for ever is compared |
| `image-orientation: none` on a picture of another origin than the page's | shown as stored, where Chrome keeps it upright: ui knows no origins |
| `image-orientation: none` on the pictures of a `cross-fade()` | composed upright: the composed picture is one per address, whatever the element says |
| an animated picture shown smaller than it is | decoded whole, every frame, where Chrome decodes a picture at the size it is shown at; a still one is ([decision 0280](../99-decisions/0280-a-picture-is-decoded-at-the-size-it-is-shown-at.md)) |
| a picture drawn smaller than it holds, after it was drawn larger | keeps the pixels of its largest draw: never decoded again smaller |
| a fetched picture, the frames its first decoding takes | clear until its decoding at the size it is shown at lands, off the frame |
| a canvas drawn by a page's script, `getContext("2d")` | no 2D context in ui: a `html.Canvas` draws with Go on a `twod.Canvas`, its object-fit and object-view-box placed as an `img`'s; light answers `getContext()` with null, so the `object-view-box-*-canvas` tests of css-images show their canvas blank |
| the round corners of a picture, a canvas or an iframe inside a box of round corners that clips, itself inside a `clip-path` | left square |
| `overflow: visible` on a picture, a canvas or an iframe | still cut to its content box and its round corners, where Chrome shows what `object-fit` or `object-view-box` puts outside and leaves the corners square |
| `object-view-box` on a `video`, an `object` and an `embed` | no such elements in ui; an `iframe` ignores it, as in Chrome |
| AVIF | no picture, and a warning; `web.Images` does not ask for it: no reader in pure Go ([decision 0138](../99-decisions/0138-animated-pictures-play-as-one-texture-per-address.md)) |
| a `source` of AVIF (`type="image/avif"`) | passed over, where Chrome takes it: the next source, or the `img`'s own pictures |
| `loading="lazy"` on a slow network | asked for within Chrome's margins on a fast one, 1250 points along the page and 625 across, where Chrome widens them on 3G and slower |
| `loading="lazy"` in an `iframe` | near its own Document's viewport, where Chrome measures it against the page's; an `iframe`'s own `loading` is not read |
| the order Chrome asks for pictures in | by `fetchpriority` alone, six at a time; Chrome also lets a few low ones through while the page is laid out, raises those in view and starts what its parser found first, so that only a high picture going before the rest is compared |
| the shapes inside an `svg` element | styled by the Document's rules, and drawn as one picture ([svg](02-elements/85-svg.md#shapes)). A `tspan` is not found by the pointer, its `text` is, and the `cursor` of a shape does not show; a transition or an animation of a shape stands at its end at once, an endless one at the end of its first round; what a `use` shows is styled as Chrome's copy, but an animation in it is not run: the shape is drawn without what that sets; `transform-origin` and a `transform` by a percentage are not read on a shape; a `style` inside is of that picture alone ([ember#2073](https://github.com/lantervale/ember/issues/2073)) |
| an `svg` element with neither a size nor a `viewBox` as a flex item | keeps its 300 points where Chrome shrinks it |
| an `svg` element whose markup changes every frame | each state is one more picture the Document keeps |
| a `transition` or an animation of `fill`, `stroke` and the other colours an `svg` hands to its shapes | the end at once: each step would be one more picture the Document keeps |
| the font of a `text` in an `svg` | its size, weight and slant are the element's; its face is one of ember's own two, for a `font-family` with "mono" in it and for any other |

## SVG pictures

| Missing | Today |
|---|---|
| `foreignObject`, animation, `vector-effect` other than `non-scaling-stroke` | not drawn, and named in a warning |
| `feConvolveMatrix` and the lighting primitives in a small picture (an icon of 48 pixels) | several levels from Chrome's on average, both working on whole pixels; a convolution's `edgeMode` where its region's edge falls between pixels reads the partly covered pixels there, a fainter edge than Chrome's |
| `kernelUnitLength` of `feConvolveMatrix` and the lighting primitives | ignored: their kernels are over the pixels the picture shows at |
| an `feConvolveMatrix` of more than 256 weights | draws nothing |
| a filter over more than 4 million pixels (2048 a side) | not run: the element is drawn unfiltered |
| a `mask` of another file, a conic gradient or another CSS image, a `clip-path` of another file, `clip-path` on the shapes inside a `clipPath` | the first two named in a warning and not applied, the last ignored |
| masks of more than one layer, `mask-size`, `mask-position`, `mask-composite`; `space` and `round` of `mask-repeat` | the first layer alone, the image the size of its box at its corner, named in a warning; repeated as `repeat` |
| a gradient mask's colours between stops of different alpha, under `mask-mode: luminance` | mixed with alpha not premultiplied, where CSS mixes them premultiplied |
| the letters of `text` | Go's faces, the monospace one for a family naming one, whatever font the file asks for (Chrome's sans-serif differs by a few levels on average); no `textLength`, `dominant-baseline`, vertical text, ligatures or shaping of complex scripts; `text-decoration` at the Go face's own place and thickness, thinner than Chrome's |
| text after a `textPath` in the same `text` | set from the path's end point |
| a JPEG, PNG or WebP of a `data:` address in an `image` or an `feImage`, turned by its EXIF orientation | drawn as its pixels are stored: the `svg` package imports nothing of ui, which reads the orientation ([ember#473](https://github.com/lantervale/ember/issues/473)) |
| an `image` or an `feImage` of a file | not fetched, and named in a warning: only `data:` addresses are drawn |
| an SVG `image` sized by its own `width` and `height` with no `viewBox`, under a `preserveAspectRatio` other than the default | fitted from its own size as if it had a view box of it |
| hairline strokes, dashes along curves | differ a little from Chrome's, which measures a curve by a few straight steps: a dash may end up to a hundredth of the curve further on. One measured by `pathLength` ends where it says |
| `currentColor` in an `img` or a `url()`, `image-rendering: pixelated` | black, as in Chrome, where only an `svg` element takes the page's colour; ignored |
| an SVG as a twod texture | by hand: `svg.LoadPicture`, `Rasterise`, `twod.NewTexture` |

## Not checked

Things built and tested, with a part no test against Chrome covers yet.

- `background-size: cover` and `contain` under a Document `Zoom`.
- Selecting with the pointer and the keys: Chrome cannot be driven headless, so the places a press and Shift with a key reach are tested in ember alone, a double click's word against the one Chrome's `Selection.modify` reaches; the copied text, the rectangles and the picture are compared with Chrome's.
- A selection in an inactive window: headless Chrome's page is neither focused nor not, its `::selection:window-inactive` holding in one run and not in the next, so the grey and the rules are tested in ember alone, with Chrome asked only which selectors it reads.
- The Linux and Windows thresholds of the `selection-marks` and `field-selection` pages: measured on macOS only.
- `user-select: auto` set inside `user-select: all`, read as `text`.
- `app-region`: headless Chrome has no window to drag, so drag regions are tested in ember alone; the computed values are compared with Chrome's.
- Pointer and key callbacks, `doc.Blur()`, the title tooltip and `env(titlebar-area-*)` with a title bar: headless Chrome is not driven by input and has no window controls overlay, so they are tested in ember alone; `env()` without an overlay is compared with Chrome.
- `:user-valid` and `:user-invalid`: no player changes a field in headless Chrome, so a change is tested in ember alone; Chrome is asked that nothing matches them before, and what they match once a script submits the forms. Enter's implicit submission is tested in ember alone.
- The picture `sizes="auto"` chooses: Chrome chooses it once the page is laid out, and takes a denser one already in its cache, so what it shows changes from run to run; the box is compared with Chrome's, the choice is tested in ember alone.
- Choosing a picture again as the viewport or the pixels a point change, the one shown kept until the one chosen lands: headless Chrome is neither resized nor moved to another screen, so it is tested in ember alone.
- A selection inside a transformed box other than a translation, and under a Document `Zoom`.
- A float low in a column, at narrow widths.
- A percentage `top` on a relative child inside columns.
- The largest raster of an SVG (8192 pixels a side) against the device's own limit.
- The Linux and Windows thresholds of the pixel pages added since `word-spacing`: those of `iframe`, `table-model`, `background-boxes`, `word-spacing`, `vertical-align` and `font-smoothing` are what the runners measured once, their text drawn differently there.
