# Document

A Document is one screen of UI: a tree of elements, the stylesheets that style it, and where its pictures and fonts come from. Add it to a window: it lays out at the window's size and draws over the 2D world every frame. A window shows one Document, or several stacked (a screen and a dialog of its own, for instance).

![The settings panel, one Document in its window](settings.png "ember · settings")

```go
doc := kit.NewDocument(
	css.Stylesheet(files, "game.css"),
)
doc.Body().Append(panel)
win.Add(doc)
```

`kit.NewDocument(options…)` is `ui.NewDocument` with the look a program of the kit starts from, and the program's own options after it:

```go
doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	kit.Theme(),
	css.Stylesheet(files, "game.css"),
)
```

A program that wants another look, or none, writes the second form and gives what it wants.

## Options

`ui.NewDocument` takes options, and so does `kit.NewDocument`, after the look it gives. Each is off, or empty, unless you pass it.

### Styles and pictures

| Option | What it adds |
|---|---|
| `kit.Theme()` | ember's look: the kit's stylesheet and pictures |
| `ui.Defaults(sets…)` | what elements look like before any sheet: `html.Defaults()`, `kit.Base()` and `html.Controls()`, in this order. A Document has only the sets it is given: without `html.Defaults()` every element is a line of text. One given no `ui.Defaults` has a warning, `ui.Defaults()` says that is meant; `html.Controls()` without `html.Defaults()` before it panics |
| `ui.Styles(sheets…)` | the program's own look written in Go: each a `style.Sheet`, after the sheets before it. Its rules beat every set of `ui.Defaults`, whatever the weight of their selectors, and stand with the text sheets below in the order given ([which is for what](#defaults-or-styles)) |
| `css.Stylesheet(fsys, name)` | a CSS file, after the sheets before it. Its `@font-face` files are read from `fsys`: TrueType, OpenType, WOFF or WOFF2 |
| `css.CSS(text)` | a sheet written in the code, as a `<style>` element, after the sheets before it. An `@font-face` in it is a warning unless `ui.FetchFonts` fetches its file |
| `css.CSS(text, ui.From(address))` | a sheet fetched from elsewhere: its `url()`s are fetched from its address ([CSS](03-css.md#where-a-sheet-came-from)) |
| `css.CSS(text, css.InMedia(query))` | a sheet whose rules apply only while the query holds, as a `style` element's `media` |
| `ui.FontFace(family, fsys, name)` | a font for the text, under the family name `font-family` and `style.FontFamily` take: TrueType, OpenType, WOFF or WOFF2. It draws every weight and style, a bold or an italic made up from it. An `@font-face` of the same family in a sheet wins over it. A missing file is a warning |
| `ui.Images(fsys)` | where `url()` and an `img`'s `src` find pictures, by name, the last added first. It holds no rules: `ui.Images(crypt.Art)` when a game's art lives apart from its sheets |
| `ui.BrowserSheets()` | every sheet and style attribute is read as a browser reads it ([below](#browser-sheets)) |
| `ui.ExactNames()` | for the page of an XML document: `attr()` in a style looks for an attribute's name as written, on elements of HTML too |
| `ui.Emoji(set)` | colour emoji in text, from `twod.LoadEmoji` |

### A style several elements share

`style.New` is a style you make once and give to as many elements as you want, with what changes in each state:

```go
var (
	grey = style.Hex("#555566")
	gold = style.Hex("#c9a227")
)

var cell = style.New(
	style.Width(style.Px(80)),

	style.When(
		style.Hovered,
		style.BackgroundColor(grey),
	),
	style.When(
		style.Parent(style.Attribute("aria-selected", "true")),
		style.BackgroundColor(gold),
	),
)

selected := kit.Row(
	ui.Attr("aria-selected", "true"),
	html.Div(ui.Text("one"), ui.Styled(cell)),
	html.Div(ui.Text("two"), ui.Styled(cell)),
)
```

Both cells of `selected` are gold, under the pointer too, as the gold is written last. In a row that is not selected, a cell turns grey under the pointer. A `html.Div` holding them would stack them, as a block does; `kit.Row` puts them side by side.

- **The last one written that holds wins**, so write first what always holds, then the states.
- **`style.When` asks about the element itself**: `style.Hovered`, `style.Pressed`, `style.FocusShown`, `style.Focused`, `style.Checked`, `style.Disabled`, `style.First`, `style.Last`, `style.Even`, or `style.Attribute(name, value)`. One `When` in another asks for both.
- **`style.Parent(condition)` asks the same of the element directly above**, and of no other: here the cells turn gold in a selected row. A table inside that row has rows of its own, and its cells ask those.
- **`style.Placeholder(…)` is for the text an empty field shows**, not for the field: its `style.Color` and its `style.Opacity`, which are all it takes. For a state, write it inside: `style.When(style.Focused, style.Placeholder(…))`. A field is given the text and the style where it is made: `kit.TextInput("", ui.Attr("placeholder", "Your name"), ui.Styled(field))`, with `field := style.New(style.Placeholder(style.Color(grey)))`.
- **`ui.BaseStyle(cell)` in place of `ui.Styled(cell)`** gives a control the look it is made with: all the program says wins over it ([decision 0321](../99-decisions/0321-a-control-carries-its-style-and-the-program-wins-over-it.md)).

### Defaults or styles

`ui.Defaults` and `ui.Styles` both take sheets written in Go. They differ by what beats what:

| | `ui.Defaults(sets…)` | `ui.Styles(sheets…)` |
|---|---|---|
| For | what elements look like before the program says anything | the program's own look |
| Against ember's look | the heavier selector wins | the program's rule wins, whatever its selector |
| Against `css.CSS` and `css.Stylesheet` | they win | at the same weight, the one given later wins |

```go
buttons := style.Sheet("buttons",
	style.Rule(
		selector.Class("play"),
		style.BackgroundColor(style.RGB(180, 90, 60)),
	),
)

doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	kit.Theme(),
	ui.Styles(buttons),
)
```

A rule moves a property from its old value to its new one with `style.Transition`, a part for each property, its time in seconds:

```go
style.Rule(
	selector.Class("play"),
	style.Transition(style.TransitionPart{
		Property: "background-color",
		Duration: 0.2,
		Easing:   style.Easing{Kind: style.EaseOut},
	}),
)
```

With no `Property` the part is for all of them, and `style.Transition()` moves nothing. A sheet drops a transition whose property ember does not know, with a warning in `doc.Warnings()`.

What the program's rules leave out stays as the sets have it: this button keeps its corners. See [decision 0307](../99-decisions/0307-a-programs-own-look-and-fonts-are-given-in-go.md).

A rule holds only for some windows, or for what the user prefers, with `When` and a condition of `ui/media`:

```go
style.Rule(
	selector.Class("play"),
	style.Width(style.Px(120)),
).When(media.MaxWidth(880))
```

The conditions are `MinWidth`, `MaxWidth`, `MinHeight`, `MaxHeight` (in points), `Dark`, `ReducedMotion`, `ForcedColors`, `CoarsePointer` (a finger) and `CanHover` (a mouse is there), joined by `media.All`, `media.Any` and `media.Not`. A condition adds nothing to a rule's weight, so a rule that must win over another at the same weight comes after it.

### What no file system holds

| Option | What it fetches or finds |
|---|---|
| `ui.FetchImages(fetch)` | the pictures no file system of the Document holds, off the frame: `ui.FetchImages(web.Images(base))` for pictures on the web ([below](#pictures-that-arent-files)) |
| `ui.FetchFonts(fetch)` | the fonts of the `@font-face` rules no file system holds, off the frame, when text first needs them: `ui.FetchFonts(web.Fonts(base))` for a page's fonts ([below](#fonts-that-arent-files)) |
| `css.FetchSheets(fetch)` | the sheets `@import` rules name, off the frame, each standing where its import is: `css.FetchSheets(web.Sheets(base))` ([CSS](03-css.md#imported-sheets)) |
| `ui.SystemFonts()` | the fonts installed on the machine ([below](#installed-fonts)) |

### Scrolling and selecting

| Option | Default | What it changes |
|---|---|---|
| `ui.ScrollingViewport()` | off | the window scrolls, as a browser's ([below](#a-scrolling-viewport)) |
| `ui.OverlayScrollbars()` | off | scrollbars drawn over the content, as macOS and phones draw theirs ([below](#overlay-scrollbars)) |
| `ui.WheelScroll(f)` | 1 | the wheel scrolls `f` times what it says ([below](#wheel-and-glide)) |
| `ui.InstantScrolls()` | off | the wheel, the keys and a click on a scrollbar's track scroll at once instead of gliding ([below](#wheel-and-glide)) |
| `ui.RightDragSelects()` | off | a drag of the right button selects text, as the left button's does ([Events](04-events.md#selected-text), [decision 0109](../99-decisions/0109-a-right-drag-selects-text-only-where-a-document-asks.md)) |

### A page that was read

`ui.Page(document)` is for a program that reads web pages. The Document then shows the page under `document`, a document node the program made (`dom.NewOfKind`), and makes no `html` and `body` of its own ([decision 0322](../99-decisions/0322-one-tree-in-package-dom.md)):

- `d.HTML()` and `d.Body()` are those of the page as it stands. When one is replaced, the next frame shows the new one, scrolled where the page was.
- A page without one gives an empty element of no page: what is put in it is no part of the page. To know whether it has one, ask the document node.
- Events go up to the document node, so a callback that must outlive a `body` goes there: `ui.OnKey(heard).Apply(document)`.

### Browser sheets

`ui.BrowserSheets()` is for pages written for browsers. It applies to every sheet and style attribute of the Document, wherever it stands among the other options:

- `-webkit-` names that Chrome reads as plain ones are read so;
- another engine's prefixed names are dropped without a warning;
- `@supports` is answered and `@layer` orders the cascade;
- a width is its content's (`box-sizing: content-box`);
- the page's text can be selected and copied (`user-select: auto`);
- on macOS and on Windows, text is as heavy as in Chrome there: light text heavier than dark, in four steps of lightness on macOS and in eight on Windows, where dark text is not darkened and `-webkit-font-smoothing: antialiased` says nothing. A game's text has one weight in every colour and on every system;
- a `role` gives an element no behaviour and no look. A `role="menu"` is shown, a click on a `role="tab"` selects nothing and the arrows move in no `role="listbox"`: in a browser, that is the work of the page's scripts. An element keeps what its tag does, and [automation](06-automation.md) still records it by its role;
- with `ui.ScrollingViewport()` too, the arrows and Space scroll the page and never move the focus ([Focus and keys](05-focus-and-keys.md#in-a-page-for-browsers));
- the `data-` attributes ui knows (`data-window-bar`, `data-window-action`, `data-resizable`, `data-shortcodes`) do nothing: in a page, such a name is the page's own.

Without it, a game's sheet keeps its warnings ([CSS](03-css.md#browser-sheets), [decision 0085](../99-decisions/0085-browser-sheets-are-an-option-of-a-document.md)).

### Installed fonts

With `ui.SystemFonts()`, `font-family` also finds the fonts installed on the machine, by family name in any case (`font-family: Georgia, serif`), after the Document's own. It is for pages a game does not write itself ([decision 0081](../99-decisions/0081-system-fonts-are-an-option-of-a-document.md)), and not in the browser.

A character that no family of the text has is drawn in the one Chrome falls back to there. On a Mac each script has its own, beside a sans-serif, a serif and a monospaced font (Lao Sangam MN, Lao MN); any other script takes the family that bears its name (Noto Sans Tifinagh), and only then the first installed that has the character. On Windows it is a font of the text's generic family and language first (Arial beside `sans-serif`, Yu Gothic in Japanese, Segoe UI in Urdu, by the `lang` of the text), then one for its script or kind of sign (Nirmala UI, Segoe UI Historic, Cambria Math). On Linux it is the font that the system has for the text's generic family, and then the first that the fontconfig library sorts for its language, which ember asks where it is installed, as Chrome does; without that library a shorter list. A family that Linux lacks is drawn in the one made for its widths: Liberation Sans for Arial and Helvetica.

- Installed fonts are read off the frame. Until they land, text shows in the next family of the list.
- A character the first installed font of a list lacks is looked for in the others that the list names. An emoji is drawn in the machine's own font of them, Apple Color Emoji, Segoe UI Emoji or Noto Color Emoji, whether the list names it or not; flags, skin tones, families and keycaps too, and what the selector U+FE0F makes an emoji (❤️). Without it ❤ stays in the text's font. Apple Color Emoji takes more room than its text where an em has fewer than 24 pixels of the screen, as macOS draws it: 16 px text has it 20 px wide on a screen of one pixel a point, and 16 on one of two.
- A character no face of the list has is drawn with an installed face that has it, as Chrome asks the platform for one: Hiragino, Apple SD Gothic Neo, Geeza Pro… on macOS. ember's own face for signs, Go Mono, is asked before the machine's; on a Mac, in a page of `ui.BrowserSheets()` and `ui.ScrollingViewport()`, after them, so an arrow or a tick is the one Chrome shows ([decision 0328](../99-decisions/0328-in-a-browsers-page-on-a-mac-the-machines-faces-come-before-embers.md)). The face is chosen by script, by the text's `lang` for Han (Japanese, Korean, Simplified or Traditional Chinese), and among serif faces under `serif` ([decision 0227](../99-decisions/0227-what-no-face-has-falls-back-to-the-machines-faces-as-chrome-asks-the-platform.md)).

### A scrolling viewport

With `ui.ScrollingViewport()`, the viewport scrolls as a browser's. It is for pages, not game screens ([decision 0084](../99-decisions/0084-a-scrolling-viewport-is-an-option-of-a-document.md)).

- `html` is as high as the page. What overflows the window scrolls by the wheel, the page keys, a scrollbar and, with nothing focused, the arrows (40 points) and Space (a page; Shift+Space goes back), as in Chrome.
- The viewport takes `html`'s `overflow`, or `body`'s while `html`'s is `visible`. So `html { overflow: hidden }` stops it.
- A `position: fixed` box stays put and a sticky one sticks to the window.
- The canvas background's picture is placed in `html`'s box and scrolls with the page.
- The whole window takes the pointer.
- A root of a vertical writing mode, its own or `body`'s, scrolls along its blocks: a `vertical-rl` page from the right ([decision 0221](../99-decisions/0221-a-vertical-root-scrolls-its-viewport-along-its-blocks.md)).

### Overlay scrollbars

With `ui.OverlayScrollbars()`, scrollbars are drawn over the content and take no room of their own. A box that scrolls keeps its whole width, where a classic bar takes 15 points. They scroll as classic ones do and show whenever the content overflows, covering its last 8 points. Use it for pages laid out for such bars ([decision 0083](../99-decisions/0083-overlay-scrollbars-are-an-option-of-a-document.md)).

### Wheel and glide

`ui.WheelScroll(f)` scales what the wheel scrolls: 2 is twice as far, a negative `f` the other way, 0 not at all. It is a reader's setting for the wheel ([decision 0110](../99-decisions/0110-a-document-scales-what-the-wheel-scrolls.md)).

- `doc.SetWheelScroll(f)` changes it while the Document shows.
- The factor of the Document in the window holds for the Documents in its iframes.
- Only scrolling is scaled: `win.Input().Wheel()` stays as it comes.

By default, the wheel, the keys and a click on a scrollbar's track glide, as Chrome's smooth scrolling does on the desktop: a notch for 12 frames down to 6, a key or a track for 9, on an ease-in-out curve. The next scroll goes on from where the glide is. `ui.InstantScrolls()` moves them at once ([decision 0169](../99-decisions/0169-the-users-scrolls-glide-on-chromes-curves-and-two-axis-snaps-land-where-both-areas-show.md)).

- A trackpad's two fingers and a smooth wheel's turns always move at once, by their points. They are told on macOS by AppKit, on Windows by a turn of part of a notch, on Wayland by one off the compositor's notches, and on the web by pixels that aren't whole notches. X11's wheel is always notches.
- `doc.SetInstantScrolls(on)` changes it while the Document shows. The Document in the window rules those in its iframes.
- `scroll-behavior: smooth` still glides the program's own scrolls.
- `doc.Scrolled()` lists the elements whose content was scrolled so far, whatever scrolled it, and `doc.ScrollUnderWay(n)` tells whether a scroll of one is not over: it glides, or a gesture or a press on its scrollbar holds it. A program that follows every scroll reads `doc.Scroll(n)` of these alone.

### Render scale

`ui.RenderScale(f)` draws the Document at `f` of its window's pixels, from 0 to 1, then stretches the picture smoothly over the window. A page at 0.5 costs about a quarter of the pixels to fill, and looks softer. It is a reader's setting for speed.

- Text, pictures, borders, shadows, blurs and backdrop filters are rasterised at that fraction, so the passes under them shrink too.
- The layout, the pointer, `@media` and automation's bounds stay in the window's points: the page lays out and takes clicks as it does at 1.
- `doc.SetRenderScale(f)` changes it from the next frame. A value out of (0, 1] is 1, the default, which draws straight onto the window.
- The Document in the window rules those in its iframes.

### Animated pictures

`ui.AnimatedPictures(play)` says how the Document plays its animated GIFs and WebPs, wherever they show: elements, backgrounds, border images and masks. It is a reader's setting, for speed or for less movement.

| `play` | What a picture does |
|---|---|
| `ui.PlayNormally` | plays as many times as its file says, as in Chrome: the default |
| `ui.PlayOnce` | plays its frames one time and rests on the last |
| `ui.PlayNever` | shows its first frame and never moves |

- A picture that rests asks for no frame, so a window that draws [on demand](../03-windows/01-a-window.md#frames-on-demand) rests with it.
- `doc.SetAnimatedPictures(play)` changes it from the next frame, for the pictures already shown too. `PlayOnce` rests at once those that have played once. From `PlayNever`, a picture plays from its first frame.
- The Document in the window rules those in its iframes.
- CSS animations and transitions are not pictures: they move as before.

A GIF of four frames and three buttons that set the three values while it shows, in a program of its own:

[main.go](../../examples/64-animated-pictures/main.go)

```
go run ./examples/64-animated-pictures
```

[Once](../../examples/64-animated-pictures/main_test.go) is tested with no window: each button sets `doc.AnimatedPictures()`.

### Pictures at the size they are shown

A picture of pixels is decoded down to the largest size the page draws it at, in device pixels, so a 4000×3000 photo shown at 400×300 holds 400×300 pixels on the GPU, not 48 MB ([decision 0280](../99-decisions/0280-a-picture-is-decoded-at-the-size-it-is-shown-at.md)).

- Its `img` box, a background tile and a border image each ask for their size at the window's scale, the zoom and the render scale; the largest draw wins, and the picture is decoded again, larger, when drawn larger. It never shrinks after.
- Layout, `doc.ImageSize` and the boxes keep the picture's natural size, read from its file's header: a picture laid out but never drawn is never decoded.
- Animated pictures, pictures drawn `image-rendering: pixelated` and pictures of shapes keep their own sizes; a fetched picture is decoded off the frame and shows clear until then.
- `ui.FullSizePictures()` (`doc.SetFullSizePictures(on)`) decodes every picture whole, as before: a dev setting to compare the two.

## Reading and changing it

| The tree | |
|---|---|
| `doc.Body()`, `doc.HTML()` | where the game's elements go; the root |
| `doc.ByID(id)` | the first element with that `id` in tree order, or nil, as `getElementById` |
| `n.ByID(id)` | the same, among what the node `n` holds |
| `for d := range n.Descendants()` | all that `n` holds, at any depth, in the order of the page: elements and texts, which `d.IsText()` tells apart. The page may change as it goes: a node taken out before its turn is passed over |
| `n.Children()` | its children, in a slice of your own |
| `n.Append(nodes...)`, `n.InsertBefore(node, before)` | add at the end, or just before one of its children; a node that is elsewhere moves. Both put it exactly there: only a table written with its rows, `html.Table(html.Tr())`, gets the `tbody` HTML gives it |
| `n.Remove()` | takes it out of where it is, with all it holds; it can be put back, and is then styled as a new one: no transition runs from what it showed before, and its animations start over, as in a browser |
| `doc.Warnings()` | what the stylesheets and style attributes got wrong, and calls that could do nothing; a program that runs prints each once, the first twenty (not under `ui.BrowserSheets()`), a test reads them here |
| `doc.Layout(size)` | lays it out now, as each frame does; for tests |
| `doc.Measure(size)` | lays it out now for sizes read between two frames: the fonts, pictures and imported sheets that have arrived wait for the next frame, so two measures agree ([decision 0306](../99-decisions/0306-a-measure-between-two-frames-takes-in-nothing-that-arrived.md)) |

| Boxes on screen | |
|---|---|
| `doc.BorderBox(n)` | an element's border box after layout, in the page's points, as a browser's `getBoundingClientRect`; empty for one that is not shown or not in the page |
| `doc.BoxOf(n)` | its content box in window points; false until laid out or while hidden. A resize reaches it the frame after. Use it to draw over an element that only holds room, and give that element `pointer-events: none` so the game's own widget gets the pointer |
| `doc.BoxRects(n)` | an element's border box in parts, in the space of `doc.BorderBox(n)`: one rectangle on each line an inline spans, one in each column that cuts a block, one for a box in one piece, as a browser's `getClientRects`; none for an element with no box |
| `doc.BoxesOf(n)` | an element's four boxes, margin, border, padding and content (`ui.Boxes`), in the points of `BoxOf`; false as `BoxOf` |
| `doc.ElementAt(at)` | the innermost element under a point in window points, as `elementFromPoint`: what a click there finds, through `pointer-events: none`; nil where no box takes the pointer. For a Document drawn in another's canvas, `host.PointerOn(canvas)` is the point to ask it |
| `doc.ElementsAt(at)` | every element with a box under the point, front to back, as `elementsFromPoint`: the one `ElementAt` answers, then each that a click there would find with those before it gone. One that holds another is there only where it has a box there itself |
| `doc.PositionAt(at)` | the place in a text nearest the point, as `caretPositionFromPoint`: a text node, or a text field, and the characters before it; false where the element there holds no text |

| Styles, for tools | |
|---|---|
| `css.MatchedRules(doc, n)` | the rules that match an element, the strongest first, as a browser's tools show them. Each is a `css.Match`: its origin (`css.Author`, `Agent`, `Inline` for the style attribute, `Hint` for presentational attributes), its sheet, selector, place in the sheet, `@media`, `@container`, `@scope` and `@layer`, and its declarations as written, `Overridden` on those another one wins over. Read-only and made when asked, so not for a frame's work |
| `css.ComputedStyle(doc, n)`, `css.ComputedValue(doc, n, name)` | every longhand of an element after the cascade, by name, then its custom properties (`css.Property`): the winning declaration's value with `var()` replaced and lengths in `px`, else an inherited or initial value; `Declared` tells a declared one. `ComputedValue` is one of them. Colours and keywords stay as written. While a transition or an animation moves a longhand, it is that value now (`calc(7.5% + 7.5px)` a quarter of the way from `10px` to `30%`), for every longhand held as a length and every one with a writer in `movingText` (`css/moving.go`); the others read as declared. A grid container's `grid-template-columns` and `-rows` read as its tracks as the last layout sized them, in px with the names of their lines, as Chrome resolves them, and a laid out element's `transform` as one `matrix()` or `matrix3d()` with its percentages resolved against its border box, and a positioned element's `top`, `right`, `bottom` and `left` in px as CSSOM resolves them: an absolutely or fixed positioned box's auto side where layout placed it, a relative box's the negation of the side across, a sticky box's auto kept |
| `css.AddSheet(doc, text, opts…)`, `css.InsertSheet(doc, before, text, opts…)`, `doc.StyleSheets()` | a stylesheet added while the Document shows, after the others or before one of them, and all of them in cascade order, each a `*ui.Sheet` to change ([CSS](03-css.md#sheets-changed-while-a-document-shows)) |

| Costs, for profilers | |
|---|---|
| `doc.Costs()` | what the last frame cost: style, layout and paint times, the elements restyled, boxes laid out, pictures arrived and decoded, why each restyle of the whole page ran (`WholeRestyles`: `css.WholeMedia`, `WholeFonts`, `WholeSheets`…), and its `Runs`, each run of work in time ([Many sprites](../06-2d/06-many-sprites.md#the-games-own-measures)); a run's `Began` is a time of `clock.Now()`, fine enough for a frame's parts on Windows too, so read the frame's own times there ([decision 0293](../99-decisions/0293-a-frames-parts-are-timed-by-embers-own-clock.md)) |
| `doc.Profile(on)` | from the next frame, its runs also time the layout of each element down to body's grandchildren and the paint of each stacking context, named as a selector (`section#hero`, `div.card`), at a little cost per element, until `Profile(false)` |

| Selection | |
|---|---|
| `doc.SelectionRange(field)`, `doc.SetSelectionRange(field, from, to)` | a text field's own selection in characters of its value, as `selectionStart`, `selectionEnd` and `setSelectionRange`. With `doc.Value` and `doc.SetValue`, enough for a menu's Cut, Copy, Paste and Select all |
| `doc.Selection()`, `doc.Select(anchor, focus)`, `doc.SelectAll()`, `doc.ClearSelection()` | the text selected outside the fields, read and set ([Events](04-events.md#selected-text)) |
| `doc.SelectionHTML()`, `win.SetClipboardHTML(html, text)`, `win.ClipboardHTML()` | the selection's markup as Chrome's copy writes it, with the styles its text shows in inline ([decision 0224](../99-decisions/0224-a-rich-copy-writes-chromes-markup.md)). A copy puts it on the clipboard beside the text where the system takes HTML: macOS, Windows, the web |

## What a frame does again

A Document works each frame only for what changed since the last one. `doc.Costs()` says what a frame cost, and the World's stats count the frames by what they did: `ui replays` for one drawn again as the last paint left it, `ui repaints: …` with the reason for one painted afresh (`changed`, `transition`, `input`, `size`…).

- **Nothing changed.** The frame replays the last paint: no style, no layout, no paint. A caret, a sliding part or a canvas drawn each frame is drawn again over the replay, or in its place in it (`ui replays + live`, `ui replays round live`).
- **A transition or animation of what an element shows** (opacity, transform, filter, colours) on an element that is a stacking context of its own replays the page round that element, which alone is painted again each frame ([decision 0283](../99-decisions/0283-a-page-replays-round-an-element-whose-painted-values-move.md)). A page drawing pictures (a filter, a blend, a mask) replays them too, the GPU keeping them as the paint left them ([decision 0284](../99-decisions/0284-a-page-drawing-pictures-replays-its-passes.md)).
- **A change of style** restyles the elements it reaches: those its selectors read, a `:has()` restyling its subjects alone, and on a resize those a media query or a viewport unit reads ([CSS](03-css.md#selectors)). Elements matched by the same rules under the same parent share one computed style, worked out once ([decision 0285](../99-decisions/0285-a-computed-style-is-shared-groups-and-only-what-rules-set-is-applied.md)).
- **Layout** runs again only where something changed, and a word measured before is not shaped again ([fonts](#while-it-loads-and-when-it-fails), [decision 0289](../99-decisions/0289-layout-runs-only-where-something-changed.md)). A stylesheet is parsed once, wherever its text arrives, and kept for every Document ([CSS](03-css.md#where-styles-come-from), [decision 0288](../99-decisions/0288-a-stylesheet-is-parsed-once-where-its-text-arrives.md)).
- **A still Document** asks for no frame at all in a window given `platform.FramesOnDemand()` ([A window](../03-windows/01-a-window.md)).

Keeping the drawing on the GPU, so that a replay uploads nothing and a scroll or a hover draws only what it changed, is [decision 0286](../99-decisions/0286-paint-keeps-what-it-drew-in-chunks-the-gpu-holds.md), built after [its plan](../design/kept-paint.md): a replay draws the frame by reference from buffers the GPU keeps, a scroll places the chunk painted ahead, and a change draws again the chunks that own it, the rest replayed round them.

## Pictures that aren't files

![A portrait and a tiled wall, both fetched after the page showed](fetched-images.png "ember · fetched-images")

A `url()` background or an `img`'s `src` is looked for in the Document's file systems first. With `ui.FetchImages`, a name none of them holds goes to a fetcher instead of being a warning:

```go
doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	css.CSS(`#banner { background-image: url(https://art.example/banner.jpg); }`),
	ui.FetchImages(web.Images("https://art.example/news/")),
)
doc.Body().Append(html.Div(ui.ID("banner")), html.Img(ui.Attr("src", "today.png")))
```

| | |
|---|---|
| `ui.ImageFetcher` | `func(url string, modifiers ui.RequestModifiers) ([]byte, error)`: the picture's bytes for the name as it is written in the sheet or the `src` |
| `ui.RequestModifiers` | what a `url()` says of its request after the address: `CrossOrigin` for `cross-origin()`, `ReferrerPolicy` for `referrer-policy()`, `Integrity` for `integrity()`. All zero for a `url()` that says nothing, and for an `img`. ember checks none of them: a browser's fetcher heeds them, a game's may pass over them. One address with two sets of modifiers is asked for twice, and kept as two pictures |
| `web.Images(base)` (package `ui/web`) | a fetcher over HTTP: an `http` or `https` address as it is, anything else from `base`, as a browser resolves an `img`'s `src` from its page. It resolves a sheet's `url()` from `base` too, not from the sheet's own address, so a sheet that lives elsewhere names its pictures in full. It passes over the modifiers, so an `integrity()` is not checked. A picture over `web.MaxBytes` (8 MB) or slower than `web.Timeout` (15 s) is an error. Whatever the fetcher, a picture declaring more than 16384 pixels a side or 32 megapixels is refused with a warning before it is decoded |

While its picture is on its way, an `img` is a picture of no size, as in Chrome: it takes the room its style or its `width` and `height` give it, none without them, and draws nothing. Once the fetch fails it is a missing picture: its icon and its `alt` show, and the page is laid out again for them. An `img` that shows a picture and is given another `src` keeps the first until the second lands or fails.

A fetcher is any function that is given the address. This one holds two pictures and says what it was asked for; the third box names a picture it has not, which lands as a warning and leaves the box as it was. Beside the address it is given `modifiers`, how the `url()` of a CSS sheet asks for the picture (`cross-origin(anonymous)` is `modifiers.CrossOrigin == ui.CrossOriginAnonymous`): a program that fetches over a network heeds them, one that reads its own files may pass over them, and a `url()` written in Go, as here, says nothing of it.

[main.go](../../examples/65-fetching-pictures/main.go)

```
go run ./examples/65-fetching-pictures
```

The fetcher is any function, so a game can read from its own cache or a save folder the same way. The page above has one that holds its two pictures back, a second and two, so they land while you watch:

```go
doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	kit.Theme(),
	ui.FetchImages(pictures.fetch),
)
portrait := html.Img(ui.Attr("src", "portrait.png"), css.Style("width: 72px"))
wall := html.Div(css.Style("height: 72px; background-image: url(wall.png)"))
```

```
go run ./examples/92-ui-kit -element fetched-images
```

### When a picture is fetched

- A picture is asked for once, when its element is first laid out (an `img`) or painted (a background), never for an element that doesn't show.
- An `img` with a `srcset`, or in a `picture`, asks for the one it chooses, by the name its candidate is written with ([picture and source](02-elements/87-picture.md)).
- An `img` with `loading="lazy"` waits until it is laid out within 1250 points of the viewport along the page and 625 across, and as near each scroll container it is in, as a desktop Chrome does ([img](02-elements/35-img.md), [decision 0167](../99-decisions/0167-pictures-load-play-and-choose-again-when-a-desktop-chrome-does.md)).
- The fetcher runs off the frame, six pictures at a time, so it may take as long as it needs. It is called from several goroutines.
- Of the pictures a layout asks for, those of an `img` with `fetchpriority="high"` go first and `low` ones last, as in Chrome.
- A fetched picture stays for the Document's life. Nothing is cached between Documents or runs.

### While it loads, and when it fails

- Until a picture lands, its element shows as one without a picture. Nothing is shown in its place: a placeholder is the game's, such as a background colour under the picture.
- When it lands, the Document paints again. It lays out again only what the picture's size moves: an `img` with a width and a height of its own, a background, a mask or a border picture move nothing.
- A fetch that fails, or bytes that are no picture, are in `doc.Warnings()`, once.

### Formats

A picture is known by its first bytes, not its name.

| Format | Read when |
|---|---|
| PNG | always |
| JPEG, GIF, WebP (lossy and lossless, with alpha; [decision 0096](../99-decisions/0096-webp-pictures-are-read-with-the-pictures-of-the-web.md)) | `ui/web` is imported |
| ICO, CUR, BMP (of any depth, run-length encoded or not; an ICO shows its largest picture, as Chrome's does; decisions 0107, 0138) | `ui/web` is imported |
| SVG | `ui/svg` is imported ([below](#svg-pictures)) |

- The `width` and `height` of the `source` an `img` chose its picture by size the `img` when it has either, as in Chrome.
- An animated GIF or WebP plays as Chrome plays it, its frames, delays and loops read as Chrome reads them. Every element showing one address shows the same frame, from the Document's clock (decision 0138).
- It begins when first drawn and stands still while no paint draws it, scrolled out of view or hidden. Drawn again within the play it left, it comes back in step; past it, the next play begins, as in Chrome (decision 0167).
- Its frames past 2^25 pixels in all are drawn as they show. A GIF frame reaching past its picture is cut, a first one making the picture as large as it reaches, as Chrome draws them.

## Fonts that aren't files

An `@font-face` of a `Stylesheet` reads its file from the sheet's file system. With `ui.FetchFonts`, a face whose file no file system holds, and every face of a sheet given as text, is fetched instead of being a warning:

```go
doc := ui.NewDocument(
	ui.Defaults(
		html.Defaults(),
		kit.Base(),
		html.Controls(),
	),
	css.CSS(sheet, ui.From("https://site.example/css/site.css")),
	ui.FetchFonts(web.Fonts("https://site.example/")),
)
```

| | |
|---|---|
| `ui.FontFetcher` | `func(url, sheet string, modifiers ui.RequestModifiers) (held []byte, fetch func() ([]byte, error))`: for the address its `src` names, in full when the sheet says where it came from (`ui.From`), the bytes the program holds in memory, which the layout that asked uses at once, or `nil` and the fetch that gets them, run off the frame. The fetcher itself is called on the frame and must not wait ([decision 0308](../99-decisions/0308-a-font-fetcher-hands-over-what-it-holds-or-its-fetch.md)). `sheet` is the sheet's address, what a request gives as its referrer. `modifiers` is what the `url()` says of its request, as for a [picture](#pictures-that-arent-files): ember does not check an `integrity()`, the fetcher does |
| `web.Fonts(base)` (package `ui/web`) | a fetcher over HTTP, as `web.Images`: a font over `web.MaxFontBytes` (16 MB) or slower than `web.Timeout` is an error. It passes over the modifiers too |
| `doc.FontsLoading()` | how many fonts are on their way |
| `doc.FontsReady(families, weight, italic, text)`, `doc.LoadFonts(…)` | whether that text waits for no font, and the same after asking for those it needs: what a browser's `document.fonts.check` and `load` answer |

A font a program holds in memory needs no fetcher: `ui.FontFace(family, files, file)` gives it to the Document under a family name, in Go, and `style.FontFamily` names it. No CSS text and no import of `css`:

[main.go](../../examples/66-font-in-go/main.go)

```
go run ./examples/66-font-in-go
```

A font the program does not hold, or one that a sheet's `@font-face` names, goes to `ui.FetchFonts`. Its function is called on the frame, in the middle of a layout, so it must not wait: the bytes it holds come back at once as the first value, and anything slower is the second, a function ember calls off the frame.

```go
func fonts(url, sheet string, modifiers ui.RequestModifiers) ([]byte, func() ([]byte, error)) {
	if url == "silk.ttf" {
		return silkscreen, nil
	}

	return nil, func() ([]byte, error) {
		return nil, fmt.Errorf("no font %q", url)
	}
}
```

A face is written as CSS text for now, so a program that fetches fonts imports `css`.

### Which file, and when

- The first entry of `src` that ui reads is taken: by its `format()` (`truetype`, `opentype`, `woff`, `woff2`, and their `-variations`), else by its extension. An `.eot`, an SVG font and a `tech(color-…)` are passed over. When one fails, the next is tried.
- `local()` is looked for only with `ui.SystemFonts()`. A `data:` address needs no fetcher.
- A font is asked for once per Document, by all the faces that name it, and only when text needs a character its face draws. A face no text uses, or whose `unicode-range` holds none of the text, is never fetched. So a Google Fonts sheet of thirty subsets fetches the one or two the page is written in.
- `font-weight` takes one weight or two (a variable font's range); `auto` or none takes the font's own. The face nearest the text's weight and style is used, the last declared of two alike. A bold or italic the family lacks is made up from its face.

### While it loads, and when it fails

Until a font lands, the text is laid out in the next family of its list and shown as the face's `font-display` says, timed on the World's real time as Chrome times it ([decision 0148](../99-decisions/0148-variable-fonts-are-read-in-pure-go-and-font-display-is-timed-on-the-documents-clock.md)):

| `font-display` | Text invisible, in its room, for | A font landing later |
|---|---|---|
| `auto`, `block` | 3 s | is used |
| `fallback` | 100 ms | is used up to 3 s; after that, the text stays in the next family |
| `optional` | 100 ms | is used within 100 ms; after that, the text stays in the next family |
| `swap` | not at all | is used |

- Once fonts land, the Document lays out and paints again, once a frame however many landed.
- A text measured in a font is kept across the Document's layouts: a word a page brings again is not shaped again, until a face arrives, fails or is added. The texts kept hold `ui.DefaultKeptMeasuredText` (16 MB, some 120,000 words, a long article whole) or what `ui.KeepMeasuredText(bytes)` says for the Documents made after it (0 keeps none), the older half leaving first (decision [0289](../99-decisions/0289-layout-runs-only-where-something-changed.md)).
- A blurred shadow is worked out once and kept for every Document. All of them hold `ui.DefaultKeptShadows` points (1,048,576) or what `ui.KeepShadows(points)` says, and leave together past it, the last one made aside. `ui.KeptShadows()` gives the limit and the points kept now, and `caches.Shared` lists them as "shadows", with their bytes.
- Every cache of the engine is listed, measured and emptied through `caches` (decision 0295): `caches.Shared.Stats()` is what every Document and window share (the parsed sheets, the gradients' ramps, the engine faces' glyph atlases, and the renderer's copies of letters, pictures and masks on the GPU), `doc.Caches().Stats()` a Document's own (its fonts' measured text and shaped runs, what it read of font files, the glyph atlases of the faces built for it as one, what its layout keeps for the next one, its pictures, those of shapes only until they are on the GPU, what its cascade keeps), each a `caches.Stats` with its name, entries, bytes, limit, and its hits, misses and drops since it was last emptied; `Empty(name)` on a registry empties every cache so named, `EmptyAll()` all of them, at any time: the next frame draws the same pixels.
- A Document laid out but never drawn has no clock, and takes its fonts whenever they land.
- A character no family there draws, while a face that would is on its way (an icon of an icon font), shows as nothing and takes no room.
- A fetch that fails, or bytes that are no font, are in `doc.Warnings()` once, with the address, and the text stays as it is.

### What is read of a font file

| File | Read as |
|---|---|
| TrueType (`glyf`) and OpenType (`CFF `) | they are |
| WOFF, WOFF2 | unpacked to the same (zlib; Brotli, with WOFF2's packed `glyf`, `loca` and `hmtx`). A file whose sizes or offsets do not hold, or over 32 MB unpacked, is an error ([decision 0099](../99-decisions/0099-a-pages-fonts-are-fetched-and-woff2-is-read-in-pure-go.md)) |
| variable fonts (`fvar`, `avar`, `gvar`, `HVAR`) | drawn and measured at the instance the text asks: its `font-weight` and `font-stretch`, kept within the face's descriptors, on `wght` and `wdth`, then `font-variation-settings` on any axis. Read in pure Go (package `internal/varfont`), TrueType outlines only |
| colour fonts (`COLR`, `CBDT`, `sbix`, `SVG `) | their plain outlines when the file has some, in the text's colour; a file of bitmaps or SVG alone is not read |
| collections (`.ttc`, a WOFF2 collection), `CFF2`, `.eot`, SVG fonts | not read: a warning |

## SVG pictures

A Document shows an SVG file in an `img` or as a `url()` background once its format is imported, as a sound format is:

```go
import _ "github.com/lantervale/ember/ui/svg"
```

- The import registers ember's `svg` reader with ui (`ui.RegisterVectorFormat`). A game that never imports it carries none of the reader, and an SVG is then a broken image with a warning.
- A file is an SVG by its name ending in `.svg`, or by its bytes: an `svg` element after an optional XML declaration, doctype and comments. So a fetched picture needs no content type: `web.Images` asks for `image/svg+xml` and hands the bytes over as they are.
- An SVG written in the page itself is an [`svg` element](02-elements/85-svg.md), `html.Svg(markup, args…)`: the same reader, with `currentColor` the colour of the element's text.

### What size it takes

An SVG may ask for a width and a height, have only a `viewBox`, or neither. ui sizes each as Chrome does:

| The file has | In an `img` with no size | As a background, `background-size: auto` |
|---|---|---|
| `width` and `height` | that size; with one side set, the other keeps the ratio | that size |
| a `viewBox` alone | the width of its block, the height by its ratio; nothing in a block that shrinks to its content (a float, an inline block); a flex row's width as a flex item with no size; its containing block's room between its insets when absolutely positioned | the largest size of its ratio the padding box holds, as `contain` |
| neither | 300 by 150; a side that is set leaves the other alone | the whole padding box |

`width` and `height` attributes on the `img`, CSS sizes, `object-fit`, and the other forms of `background-size` (lengths, percentages, `cover`, `contain`) apply as for any picture. A file with a `width` and a `height` and no `viewBox` has their ratio.

### How it is drawn

- The picture is rasterised once at the size it shows at, times the window's pixel ratio and the Document's `Zoom`, so it is sharp at any size. A repeated background draws one tile.
- A picture from a file system is drawn in the frame that first shows it; a fetched one off the frame, as it was read.
- When its size changes (a resize, a transition of `background-size`), the picture already drawn is stretched while the size moves, and drawn again once the size has held for a frame.
- A Document keeps up to 32 sizes of one picture, 16 million pixels in all. Past that, a size no longer shown makes room; if every one is showing, the nearest is stretched.
- One larger than the window is drawn in tiles, as wide as the window and a quarter as high, each as it first comes into view: it is as sharp as a small one, and costs the memory of what was seen of it. A repeated background, a mask, a border image and one that is turned or skewed are drawn whole: larger than 8192 pixels on a side, at that, and stretched.
- A `border-image` from an SVG is drawn at the size the file asks for, one pixel a point.

### What is drawn

| Area | Drawn |
|---|---|
| Shapes and structure | paths and the basic shapes, groups, `use`, `symbol`, nested `svg` elements, transforms (the root's too), the view box and `preserveAspectRatio` |
| Paint | solid colours, linear and radial gradients, patterns, strokes with caps, joins and dashes, markers, fill rules, opacity, `vector-effect: non-scaling-stroke`. `currentColor` is black |
| Clips and masks | `clip-path` and `mask` naming a `clipPath` or a `mask` of the file; `clip-path` of a basic shape (`circle()`, `ellipse()`, `inset()` and the others, with a radius per corner) or a box; `mask` of a CSS linear or radial gradient (with `mask-mode`, `mask-repeat`, `mask-origin` and `mask-clip`) |
| Filters | `filter` elements of every primitive: blurs, offsets, floods, colour matrices, component transfers, composites, merges, blends, drop shadows, morphology, tiles, noise, convolution, displacement, diffuse and specular lighting, and `feImage` of an element of the file or a `data:` picture; the CSS filter functions, after a filter element too. Filters run on the CPU at the size the picture shows at ([decision 0150](../99-decisions/0150-svg-filters-run-on-the-cpu-over-the-pixels-they-show-at.md)), in a turned element's own space, as Chrome runs them ([decision 0161](../99-decisions/0161-svg-filters-run-in-the-elements-own-space-with-every-primitive-chrome-draws.md)) |
| Compositing | `mix-blend-mode` and `isolation` |
| Style sheets | simple selectors, with `!important` |
| Images | an `image` of a PNG, JPEG, GIF, WebP or SVG held in a `data:` address, and nothing else: no file is fetched |
| Text | in Go's faces whatever its `font-family` asks (the monospace one for a family naming one), so it is set close to Chrome's but not in the same letters ([decision 0136](../99-decisions/0136-svg-pictures-draw-clips-masks-patterns-markers-images-and-text.md)); with `letter-spacing`, `word-spacing`, `text-decoration` and `textPath` |
| Encoding | UTF-8 or UTF-16 |

### What is not

`foreignObject`, animation, and a `mask` of an image other than a gradient are left out of the picture. Each file that uses one is a warning in `doc.Warnings()`, once, naming the file and what was left out:

```
ui: image badge.svg: image/svg+xml is not drawn: foreignObject
```

- A file that is no SVG, or over the reader's limits (16 MB, 100,000 elements or shapes), is a broken image with a warning, as any picture that can't be read.
- An SVG is never scripted or animated, and what it refers to outside itself is not fetched.

To use an SVG outside ui, read it with the `svg` package itself and make a texture of the picture: `p, err := svg.LoadPicture(fsys, "star.svg")`, `img, err := p.Rasterise(64, 64)`, `twod.NewTexture(img)`.

```
go run ./examples/92-ui-kit -element settings
```
