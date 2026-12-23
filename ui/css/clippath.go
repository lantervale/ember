package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propClipPath   = "clip-path"
	kwClosestSide  = "closest-side"
	kwFarthestSide = "farthest-side"
)

//nolint:gochecknoglobals // lookup table
var shapeBoxes = map[string]computed.ShapeBox{
	kwBorderBox: computed.ShapeBorderBox, kwPaddingBox: computed.ShapePaddingBox, kwContentBox: computed.ShapeContentBox,
	kwMarginBox: computed.ShapeMarginBox, "fill-box": computed.ShapeFillBox, "stroke-box": computed.ShapeStrokeBox,
	"view-box": computed.ShapeViewBox,
}

// The basic shapes of a path and of a polygon, as SVG names its shapes too.
const (
	fnPath    = "path"
	fnPolygon = "polygon"
)

// checkClipPath takes none, a basic shape, a reference box, or a shape
// and a box in either order, or a url() to an SVG clipPath.
func checkClipPath(v []Component) error {
	_, err := readShape(v)
	return err
}

// readClipPath reads a clip-path value as its described entry does.
func readClipPath(v []Component) (specifiedShape, bool) {
	s, err := readShape(v)

	return s, err == nil
}

// rest is 100% less the lengths ls.
func rest(ls ...computed.Length) computed.Length {
	l := computed.Length{Kind: computed.Fixed, Percent: 100, IsPercent: true}
	for _, o := range ls {
		l = l.Less(o)
	}
	return l
}

// lerpClip is t of the way from a to b, two shapes alike (shapesAlike)
// side by side.
func lerpClip(a, b *computed.ClipPath, t float32) computed.ClipPath {
	out := *b
	lerpLength := func(x, y computed.Length, t float32) computed.Length {
		l, _ := lerpLength(x, y, t, false)
		return l
	}
	sides := func(x, y computed.Sides[computed.Length]) computed.Sides[computed.Length] {
		return computed.Sides[computed.Length]{Top: lerpLength(x.Top, y.Top, t), Right: lerpLength(x.Right, y.Right, t),
			Bottom: lerpLength(x.Bottom, y.Bottom, t), Left: lerpLength(x.Left, y.Left, t)}
	}
	corner := func(x, y computed.Size[computed.Length]) computed.Size[computed.Length] {
		return computed.Size[computed.Length]{Width: lerpLength(x.Width, y.Width, t), Height: lerpLength(x.Height, y.Height,
			t)}
	}
	out.Inset = sides(a.Inset, b.Inset)
	out.Round = computed.Corners[computed.Size[computed.Length]]{
		TopLeft: corner(a.Round.TopLeft, b.Round.TopLeft), TopRight: corner(a.Round.TopRight, b.Round.TopRight),
		BottomRight: corner(a.Round.BottomRight, b.Round.BottomRight),
		BottomLeft:  corner(a.Round.BottomLeft, b.Round.BottomLeft),
	}
	for i := range out.Radius {
		if a.Radius[i].Side == computed.RadiusLength {
			out.Radius[i].Length = lerpRadius(a.Radius[i].Length, b.Radius[i].Length, t)
		}
	}
	out.At = [2]computed.Length{lerpLength(a.At[0], b.At[0], t), lerpLength(a.At[1], b.At[1], t)}
	out.AtSet = a.AtSet || b.AtSet
	out.PolygonRound = lerpRadius(rounding(a.PolygonRound), rounding(b.PolygonRound), t)
	if len(b.Points) > 0 {
		out.Points = make([][2]computed.Length, len(b.Points))
		for i := range out.Points {
			out.Points[i] = [2]computed.Length{lerpLength(a.Points[i][0], b.Points[i][0], t),
				lerpLength(a.Points[i][1], b.Points[i][1], t)}
		}
	}
	return out
}

// rounding is a polygon's rounding, a length of 0 where it has none.
func rounding(l computed.Length) computed.Length {
	if l == (computed.Length{}) {
		l.Kind = computed.Fixed
	}
	return l
}

// lerpRadius is a radius t of the way from a to b, never below zero.
func lerpRadius(a, b computed.Length, t float32) computed.Length {
	l, _ := lerpLength(a, b, t, true)
	return l
}

var _ = writes(propClipPath, clipPathText, always)

func clipPathText(s *computed.Computed) string { return clipPathValue(s.ClipPath) }

//nolint:gochecknoglobals // lookup table
var shapeNames = map[computed.ShapeKind]string{
	computed.ShapeNone:    "",
	computed.ShapeInset:   kwInset,
	computed.ShapeCircle:  kwCircle,
	computed.ShapeEllipse: kwEllipse,
	computed.ShapePolygon: "polygon",
	computed.ShapePath:    "path",
	computed.ShapeShape:   "shape",
}

// clipPathValue is c as getComputedStyle writes it: its shape, then its
// box when one is written.
func clipPathValue(c computed.ClipPath) string {
	if c.Ref != "" {
		return `url("` + c.Ref + `")`
	}
	if c.None() {
		return kwNone
	}
	box := shapeBoxName(c.Box)
	if c.Shape == computed.ShapeNone {
		return box
	}

	args := shapeArgs(&c)
	shape := shapeNames[c.Shape] + "(" + args + ")"
	if c.Box == computed.ShapeBoxUnset {
		return shape
	}
	return shape + " " + box
}

func shapeBoxName(b computed.ShapeBox) string {
	for name, box := range shapeBoxes {
		if box == b {
			return name
		}
	}
	return ""
}

func shapeArgs(c *computed.ClipPath) string {
	switch c.Shape {
	case computed.ShapeInset:
		return insetArgs(c)
	case computed.ShapeCircle:
		return ellipseArgs(c, 1)
	case computed.ShapeEllipse:
		return ellipseArgs(c, 2)
	case computed.ShapePolygon:
		return polygonArgs(c)
	case computed.ShapePath:
		return pathArgs(c)
	case computed.ShapeShape:
		return shapeFunctionArgs(c)
	case computed.ShapeNone:
	}
	return ""
}

// insetArgs are inset()'s sides, then its corners after round unless
// every one is square.
func insetArgs(c *computed.ClipPath) string {
	sides := sidesValue(c.Inset.Top, c.Inset.Right, c.Inset.Bottom, c.Inset.Left)
	r := c.Round
	square := computed.Size[computed.Length]{Width: computed.Px(0), Height: computed.Px(0)}
	if r.TopLeft == square && r.TopRight == square && r.BottomRight == square && r.BottomLeft == square {
		return sides
	}

	widths := sidesValue(r.TopLeft.Width, r.TopRight.Width, r.BottomRight.Width, r.BottomLeft.Width)
	heights := sidesValue(r.TopLeft.Height, r.TopRight.Height, r.BottomRight.Height, r.BottomLeft.Height)
	round := sides + " round " + widths
	if heights == widths {
		return round
	}
	return round + " / " + heights
}

// sidesValue is four sides written as CSS shortens them: a side left out
// is the one across from it, or the first.
func sidesValue(top, right, bottom, left computed.Length) string {
	sides := []computed.Length{top, right, bottom, left}
	switch {
	case left != right:
	case bottom != top:
		sides = sides[:3]
	case right != top:
		sides = sides[:2]
	default:
		sides = sides[:1]
	}

	out := make([]string, len(sides))
	for i, side := range sides {
		out[i] = lengthValue(side)
	}
	return strings.Join(out, " ")
}

// ellipseArgs are a circle()'s radius or an ellipse()'s two, left out when
// each is closest-side, then the centre when it was written.
func ellipseArgs(c *computed.ClipPath, radii int) string {
	var args []string
	given := c.Radius[:radii]
	closest := func(r computed.ShapeRadius) bool { return r.Side == computed.RadiusClosest }
	if !allOf(given, closest) {
		for _, r := range given {
			args = append(args, radiusValue(r))
		}
	}
	if c.AtSet {
		args = append(args, "at", lengthValue(c.At[0]), lengthValue(c.At[1]))
	}
	return strings.Join(args, " ")
}

func allOf[T any](list []T, ok func(T) bool) bool {
	for _, v := range list {
		if !ok(v) {
			return false
		}
	}
	return true
}

func radiusValue(r computed.ShapeRadius) string {
	switch r.Side {
	case computed.RadiusClosest:
		return kwClosestSide
	case computed.RadiusFarthest:
		return kwFarthestSide
	case computed.RadiusLength:
	}
	return lengthValue(r.Length)
}

func polygonArgs(c *computed.ClipPath) string {
	var points []string
	var first []string
	if c.EvenOdd {
		first = append(first, "evenodd")
	}
	if c.PolygonRound.Px != 0 {
		first = append(first, "round "+lengthValue(c.PolygonRound))
	}
	if len(first) > 0 {
		points = append(points, strings.Join(first, " "))
	}
	for _, p := range c.Points {
		point := lengthValue(p[0]) + " " + lengthValue(p[1])
		points = append(points, point)
	}
	return strings.Join(points, ", ")
}

func pathArgs(c *computed.ClipPath) string {
	data := `"` + c.Path + `"`
	if c.EvenOdd {
		return "evenodd, " + data
	}
	return data
}

// hasRadiusKeyword reports whether c is a circle or an ellipse with a
// radius closest-side or farthest-side, which Chrome neither moves nor
// adds.
func hasRadiusKeyword(c *computed.ClipPath) bool {
	if c.Shape != computed.ShapeCircle && c.Shape != computed.ShapeEllipse {
		return false
	}
	radii := c.Radius[:1]
	if c.Shape == computed.ShapeEllipse {
		radii = c.Radius[:]
	}
	for _, r := range radii {
		if r.Side != computed.RadiusLength {
			return true
		}
	}
	return false
}

// addClip is b added to a, two basic shapes alike, value by value: a
// circle's or an ellipse's radii and centre, an inset's sides and
// corners, a polygon's points. Any other two do not add, and b replaces a.
func addClip(a, b computed.ClipPath, _ bool) (computed.ClipPath, bool) {
	addable := a.Shape == computed.ShapeInset || a.Shape == computed.ShapeCircle ||
		a.Shape == computed.ShapeEllipse || a.Shape == computed.ShapePolygon
	if !addable || hasRadiusKeyword(&a) || hasRadiusKeyword(&b) || !shapesAlike(&a, &b) {
		return b, false
	}
	sum := lerpClip(&a, &b, 1)
	sum.Inset = computed.Sides[computed.Length]{
		Top:    plus(a.Inset.Top, b.Inset.Top),
		Right:  plus(a.Inset.Right, b.Inset.Right),
		Bottom: plus(a.Inset.Bottom, b.Inset.Bottom),
		Left:   plus(a.Inset.Left, b.Inset.Left),
	}
	sum.Round = computed.Corners[computed.Size[computed.Length]]{
		TopLeft:     plusSize(a.Round.TopLeft, b.Round.TopLeft),
		TopRight:    plusSize(a.Round.TopRight, b.Round.TopRight),
		BottomRight: plusSize(a.Round.BottomRight, b.Round.BottomRight),
		BottomLeft:  plusSize(a.Round.BottomLeft, b.Round.BottomLeft),
	}
	for i := range sum.Radius {
		if a.Radius[i].Side == computed.RadiusLength {
			sum.Radius[i].Length = plus(a.Radius[i].Length, b.Radius[i].Length)
		}
	}
	sum.At = [2]computed.Length{plus(a.At[0], b.At[0]), plus(a.At[1], b.At[1])}
	sum.PolygonRound = plus(rounding(a.PolygonRound), rounding(b.PolygonRound))
	for i := range sum.Points {
		sum.Points[i] = [2]computed.Length{plus(a.Points[i][0], b.Points[i][0]), plus(a.Points[i][1], b.Points[i][1])}
	}
	return sum, true
}

func plus(a, b computed.Length) computed.Length {
	sum, _ := addLength(a, b)
	return sum
}

func plusSize(a, b computed.Size[computed.Length]) computed.Size[computed.Length] {
	return computed.Size[computed.Length]{Width: plus(a.Width, b.Width), Height: plus(a.Height, b.Height)}
}
