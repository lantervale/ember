# Style in Go by example

Twenty looks people reach for first, each a few lines of typed style and the elements it styles, with a picture of the result. None of them writes a line of CSS text: they use the 180 properties that have a function in `ui/style` ([what is typed, and what is not](#what-needs-css-text)).

A look that changes with a state, such as the pointer over an element, a selected row above it or an empty field's placeholder, is a `style.New` with `style.When`, `style.Parent` and `style.Placeholder`: [a style several elements share](../05-ui/01-document.md#a-style-several-elements-share) says how, and [Button](../05-ui/07-kit/09-button.md) is one made so.

## How an example is made

Each look is a function that returns a `look`: a sheet written with `style.Sheet` and `style.Rule`, and the nodes it styles. `main.go` shows one in a window, with `-look` and its name, over the kit's look, and the test builds every one of them in a window with no display and checks what the rules did to the boxes and the computed styles.

[main.go](../../examples/62-style-by-example/main.go)

[looks.go](../../examples/62-style-by-example/looks.go)

## 1. A centred column

Things stacked one under the other, in the middle of the window: `CenterChildren` puts them in the middle, `FlexDirection` makes them a column, and a `Gap` stands between. Without the direction they stand side by side.

![A centred column](style/column.png "ember · column")

[column.go](../../examples/62-style-by-example/column.go)

## 2. A card with a shadow

A box that stands off the page: a colour, rounded corners, padding and a `style.Shadow`, whose fields are the ones CSS's `box-shadow` has.

![A card with a shadow](style/card.png "ember · card")

[card.go](../../examples/62-style-by-example/card.go)

## 3. A button's hover and focus

A rule for the same element in another state: `.Hover()` and `.FocusVisible()` on its selector, written after the resting rule. The left button is hovered, the right one has the focus (`ui.Attr("autofocus", "")`), which a keyboard gives a ring.

![A button's hover and focus](style/button.png "ember · button")

[button.go](../../examples/62-style-by-example/button.go)

## 4. A transition

`style.Transition` moves a property to its new value in the time it is given, instead of jumping. `Property` is a property's CSS name, as a string. The picture is taken once the pointer has been over the bar for a moment.

![A transition](style/transition.png "ember · transition")

[transition.go](../../examples/62-style-by-example/transition.go)

## 5. A pulsing light

`style.Keyframes` names the frames, `style.Animation` runs them for ever, and the sheet holds them with `WithKeyframes`.

![A pulsing light](style/pulse.png "ember · pulse")

[pulse.go](../../examples/62-style-by-example/pulse.go)

## 6. A grid that reflows

As many columns of at least 100 points as fit, sharing the room: `AutoFill` of a `MinMax`. Make the window narrower and the tiles take fewer columns.

![A grid that reflows](style/grid.png "ember · grid")

[grid.go](../../examples/62-style-by-example/grid.go)

## 7. A sidebar

A column of a fixed width and one that takes the rest: `Tracks` of a `TrackOf` and a `Fr`.

![A sidebar](style/sidebar.png "ember · sidebar")

[sidebar.go](../../examples/62-style-by-example/sidebar.go)

## 8. Tags that wrap

A row that runs on to the next line when the window is too narrow for it: `FlexWrap` with `Gap` for the space between lines and tags.

![Tags that wrap](style/wrap.png "ember · wrap")

[wrap.go](../../examples/62-style-by-example/wrap.go)

## 9. Text that truncates

A line kept to one line and ended with an ellipsis: no wrapping, a box that cuts what overflows, and `TextEllipsis` for how the cut ends. The second line, with no such rule, runs on.

![Text that truncates](style/truncate.png "ember · truncate")

[truncate.go](../../examples/62-style-by-example/truncate.go)

## 10. A sticky header

`PositionSticky` with a `Top` of 0 keeps a header at the top of its scrolling box while the rows pass under it. The picture is taken after the wheel has turned.

![A sticky header](style/sticky.png "ember · sticky")

[sticky.go](../../examples/62-style-by-example/sticky.go)

## 11. A badge on a corner

`PositionAbsolute` places a box from the edges of the nearest `PositionRelative` one, so a dot can hang off a corner of its holder, outside it, without moving anything.

![A badge on a corner](style/overlay.png "ember · overlay")

[overlay.go](../../examples/62-style-by-example/overlay.go)

## 12. A box with a shape

`AspectRatio` of `RatioOf(16, 9)` gives a box its height from its width, whatever the width is.

![A box with a shape](style/ratio.png "ember · ratio")

[ratio.go](../../examples/62-style-by-example/ratio.go)

## 13. A picture cut to a circle

`ClipPath` with a `CircleShape`: its radius, here half the box's size, and its centre along the width and the height. What falls outside is neither drawn nor hit.

![A picture cut to a circle](style/clip.png "ember · clip")

[clip.go](../../examples/62-style-by-example/clip.go)

## 14. A blur behind

A panel that is half clear, with a `BackdropFilter` of a `Blur`: what shows through it is blurred, and the panel's own text is not.

![A blur behind](style/blur.png "ember · blur")

[blur.go](../../examples/62-style-by-example/blur.go)

## 15. A gradient in the letters

The gradient is the background, `BackgroundClip` cuts it to the text, and `TextFillColor` makes the text itself clear so the background shows.

![A gradient in the letters](style/gradient-text.png "ember · gradient-text")

[gradienttext.go](../../examples/62-style-by-example/gradienttext.go)

## 16. A glow

`TextShadow` takes a list of shadows; two with no offset and different blurs light a word from behind.

![A glow](style/glow.png "ember · glow")

[glow.go](../../examples/62-style-by-example/glow.go)

## 17. A badge

A short word in a pill, as wide as the word: an inline block with `PaddingXY` and a `BorderRadius` bigger than the box is high.

![A badge](style/badge.png "ember · badge")

[badge.go](../../examples/62-style-by-example/badge.go)

## 18. Every other row

`NthChild(2, 0)` picks the second, fourth, sixth child and so on: the `2n` of CSS, whatever the number of rows.

![Every other row](style/zebra.png "ember · zebra")

[zebra.go](../../examples/62-style-by-example/zebra.go)

## 19. One colour, named once

`style.Custom` declares a variable for the program, `style.Var` reads it, and `style.Set` gives it another value for the elements a rule picks and everything inside them.

![One colour, named once](style/theme.png "ember · theme")

[theme.go](../../examples/62-style-by-example/theme.go)

## 20. A dark theme

`.When(media.Dark())` gives a rule only while the system is dark; `ui.Preferences` makes the Document follow the system, and `ui.ColorScheme` plays one, as `-dark` does here. Light, then dark:

![The page in its light colours](style/light.png "ember · dark")

![The page in its dark colours](style/dark.png "ember · dark")

[dark.go](../../examples/62-style-by-example/dark.go)

## What needs CSS text

180 of the 328 longhands have a function. The 148 others have none yet, because no program of ours writes them: text's finer points (`line-clamp`, hyphens, `writing-mode`), masks' sizes and places, scroll snapping, the rules between columns and rows, `grid-template-areas`, containment, anchors and the others. When a look needs one, write it as CSS text in a sheet of its own: a program that does imports `css`, and a program that does not links no CSS parser. [Writing the rest as CSS text](#writing-the-rest-as-css-text) shows how.

## Writing the rest as CSS text

A sheet of CSS text sits beside the sheets in Go, given to the Document in the same list of options, and `css` is the package that reads it:

```go
doc := kit.NewDocument(
	ui.Styles(looks),
	css.CSS(`.page { display: grid; grid-template-areas: "header header" "side main"; }`),
)
```

[Themes](../05-ui/09-walkthroughs/05-themes.md) does it with `css.CSS`, and with `css.Stylesheet` for a sheet kept in a file. A program that imports `css` links the CSS parser; one that does not, as every example on this page, does not.

## Try it

[62-style-by-example](../../examples/62-style-by-example)

Show a look with its name, `-look card` for instance, and `-dark` plays a system in its dark scheme:

```sh
go run ./examples/62-style-by-example -look card
```

The test of the looks is [main_test.go](../../examples/62-style-by-example/main_test.go).
