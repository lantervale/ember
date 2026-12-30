# svg

![A compass drawn twice, small in amber and large in blue](svg.png "ember · svg")

```go
import (
	"github.com/lantervale/ember/html"
	_ "github.com/lantervale/ember/ui/svg"
)

html.Svg(`<circle cx="12" cy="12" r="10" fill="currentColor"/>`,
	ui.Attr("viewBox", "0 0 24 24"), ui.Attr("width", "24"))
```

A picture written in the page: the element holds SVG as text, `markup`, and shows it as an `img` shows a file, drawn at the size the element takes on the screen. It needs `ui/svg` imported, as SVG files do ([decision 0098](../../99-decisions/0098-an-svg-element-is-one-picture-holding-its-markup.md)).

| | |
|---|---|
| `width`, `height` | the element's size, a number of pixels or a length with a unit (`3em`, `50%`), under every rule |
| `viewBox` | what of the drawing shows, and the ratio a missing side follows; with neither a size nor a `viewBox` the element is 300 by 150 |
| `currentColor` | the colour of the element's text, so an icon takes its button's `color`, on hover too |
| `fill`, `stroke`, `fill-opacity`, `stroke-opacity`, `stroke-width`, `stroke-linecap`, `stroke-linejoin`, `stroke-miterlimit`, `stroke-dasharray`, `stroke-dashoffset`, `fill-rule`, `clip-rule`, `paint-order`, `text-anchor` | what the shapes inherit, by attribute or by a rule on the `svg` or above it, as `color` is: `.icon { fill: currentcolor }` |
| `ui.PictureOf(n)` | the address of the picture it shows, a data URL of its markup |

A rule naming `svg`, its classes or its attributes sizes, places and colours it as any element, and the shapes inside inherit from it. A program that reads web pages puts the shapes in the tree (`dom.NewElementNS`), and the picture is drawn from there, again after each change; what a `use`, a gradient or a clip path refers to may stand in another `svg` of the page, a hidden one too. What ember's svg reader doesn't draw is a warning, as for a file ([What is missing](../10-missing.md#svg-pictures)).

| Default CSS | |
|---|---|
| `svg` | `display: inline-block` |

## Shapes

A rule reaches a shape that is in the tree, as in Chrome: `.chart .bar { fill: teal }`, `g > :first-child { opacity: .5 }`. One written as `markup` is text, which no rule reaches.

What a `use` shows is a copy that stands alone, as in Chrome: it inherits from the `use`, variables too, and a rule reaches it where all it names is in the copy. `.ring { fill: teal }` and `#bell path { … }` colour the symbol `bell` wherever it is shown; `.sheet path { … }` and `.icon path { … }` do not.

| A rule on a shape gives it | |
|---|---|
| `fill`, `stroke`, `stroke-dasharray` and the others above | over its attributes of those names |
| `opacity`, `transform`, `display: none`, `visibility` | for the shape or its whole group |
| `color`, `font-size`, `font-weight`, `font-style`, `font-family` | what `currentcolor` is, and how a `text` is written |

A ring of progress is a circle with a `pathLength`, which its dashes are measured by: `<circle pathLength="100" …>` and `.ring { stroke-dasharray: 25 100 }` show a quarter.

A change of any of them shows at once: a transition or an animation of a shape stands where it ends, an endless one where its first round does, as the picture does not move. An endless one that fades out, or comes back to an `opacity: 0` of its own, as the dots of a loader do, is out of sight.

**The pointer finds a shape,** as in Chrome: `:hover` holds on it and on what holds it, an event reaches it first, and `ElementAt` answers it. It is found on its fill unless that is `none`, and on its stroke, whatever its opacity; not where a `clip-path` cuts it, nor where it is hidden or has `pointer-events: none`. A `use` is found in place of what it draws. In Go, `svg.Picture.ElementAt` tells the same of a file.

The shapes of an `svg` are styled only where a rule of the page may match one of them: an icon that none can match costs no style.

Automation: not recorded.

Sized as Chrome sizes it in `TestSvgElementsAreSizedAsChromeSizesThem`, coloured as Chrome colours it in `TestTheInkOfAnSvgIsAsInChrome`; its shapes under rules are compared with Chrome's in `TestPagesLookLikeChrome/./internal/pages/svg-shapes`, and those under the pointer in `TestThePointerFindsTheShapesChromeFinds`.

```
go run ./examples/93-html-elements -element svg
```
