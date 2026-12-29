# Scroll

![Scroll boxes overflowing down, both ways, fitting, with the vertical bar always and never](scroll.png "ember · scroll")

<!-- chrome -->
Matches Chrome within 0.28% of its pixels (threshold 0.94%).
<!-- /chrome -->

```go
short := ui.Styled(style.Height(style.Px(200)))
log := kit.Scroll(short, lines...)
```

| Option | Default | |
|---|---|---|
| `kit.VerticalBar(kit.BarAlways)` | `kit.BarAuto` | the bar and its gutter even when everything fits (`overflow-y: scroll`) |
| `kit.VerticalBar(kit.BarNever)` | `kit.BarAuto` | no bar; the wheel and keys still scroll, and both axes' bars hide |
| `kit.HorizontalBar(…)` | `kit.BarAuto` | the same across |

With nothing in it that takes the focus, Tab stops at the box itself and the arrows scroll it ([a list that scrolls](../05-focus-and-keys.md#a-list-that-scrolls)).

What a program writes wins over its look: any rule of its sheets, any class, or `ui.Styled`.

| CSS | |
|---|---|
| `.kit-scroll` | clips and scrolls its content; may shrink below it in a row or column |

Its bars are Chrome's classic ones in their dark colours: kit's scrolling boxes (`.kit-scroll`, `.kit-text-area`, `.kit-table`, `.kit-sidebar`, `.kit-thumbnails`) declare `color-scheme: dark` ([decision 0291](../../99-decisions/0291-classic-bars-are-drawn-as-chromes.md)).

Automation: none of its own; its content is seen where it shows.

```
go run ./examples/92-ui-kit -element scroll
```
