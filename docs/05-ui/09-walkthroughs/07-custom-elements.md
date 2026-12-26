# Custom elements

A game can make its own UI elements and draw them itself. Here a red health orb sits next to built-in ones: a label and two buttons, Hurt and Heal.

![A health orb beside its label and two buttons](orb.png "ember · custom elements")

## The element

`Orb` holds a `html.Canvas`, so the layout places it like any element and the page's sheet sizes it. Its draw function paints on a `twod.Canvas`, the same canvas 2D games draw on, in the element's own space: `c.Size()` is the size the layout gave it. A canvas keeps its last drawing, so `SetHealth` asks for a new one with `doc.Invalidate`. Its `role="meter"` and `aria-valuenow`, kept current, tell automation what it shows ([Automation](../06-automation.md)).

[orb.go](../../../examples/21-custom-elements/orb.go)

## Drawing on the canvas

Beyond the orb, a `twod.Canvas` draws:

| Call | Draws |
|---|---|
| `c.RoundRectCorners(rect, radii, colour)` | a box whose corners each take their own radius, top-left, top-right, bottom-right then bottom-left as in CSS, scaled down together when two on one side would overlap: `[4]float32{8, 8, 0, 0}` is a tab, one sharp corner a speech bubble |
| `c.BorderCorners(rect, radii, thickness, colour)` | the same outline, stroked inside the box |
| `c.Glow(rect, radius, spread, colour)` | a soft halo around a rectangle with corners rounded by radius, fading out over spread points, as a kit panel's glow does |
| `c.Triangles(points, indices, colour)` | any shape cut into triangles |
| `c.TrianglesColored(points, colours, indices)` | the same, each point its own colour, blended across, so a shape can fade at its rim: a light disc on a `Blend(Multiply)` layer, bright in the middle and gone at its edge, or a line-of-sight polygon |
| `c.Image(rect, texture, uv, tint)` | a picture; turned, its edges stay as its pixels fall, as a sprite's |
| `c.SmoothImage(rect, texture, uv, tint)` | the same, but under a rotation or a skew its edges are anti-aliased over a pixel, as ui draws a turned `img` ([decision 0220](../../99-decisions/0220-a-turned-pictures-and-borders-edges-are-covered-by-their-distance.md)) |

A disc that fades at its rim:

```go
points, colours := []geom.Vec2{{}}, []color.Color{color.White}
var indices []int
for i := range 32 {
	points = append(points, geom.FromAngle(float32(i)*2*geom.Pi/32).Scale(radius))
	colours = append(colours, color.White.Alpha(0))
	indices = append(indices, 0, i+1, (i+1)%32+1)
}
c.TrianglesColored(points, colours, indices)
```

## Changing it

`Health`'s `Hurt` and `Heal` are the buttons' `ui.OnClick` callbacks: they set the orb and the label.

[health.go](../../../examples/21-custom-elements/health.go)

## With built-in elements

The orb goes in a row with a column of kit elements, inside a panel, and they lay out together.

[main.go](../../../examples/21-custom-elements/main.go)

## Try it

[21-custom-elements](../../../examples/21-custom-elements)
