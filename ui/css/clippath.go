package css

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/outline"
	"github.com/lantervale/ember/ui/internal/style"
)

const (
	propClipPath   = "clip-path"
	kwClosestSide  = "closest-side"
	kwFarthestSide = "farthest-side"
)

//nolint:gochecknoglobals // lookup table
var shapeBoxes = map[string]style.ShapeBox{
	kwBorderBox: style.ShapeBorderBox, kwPaddingBox: style.ShapePaddingBox, kwContentBox: style.ShapeContentBox,
	kwMarginBox: style.ShapeMarginBox, "fill-box": style.ShapeFillBox, "stroke-box": style.ShapeStrokeBox,
	"view-box": style.ShapeViewBox,
}

// The basic shapes of a path and of a polygon, as SVG names its shapes too.
const (
	fnPath    = "path"
	fnPolygon = "polygon"
)

// checkClipPath takes none, a basic shape, a reference box, or a shape
// and a box in either order, or a url() to an SVG clipPath.
func checkClipPath(v []Component) error {
	_, err := readClipPath(nil, v)
	return err
}

func clipPath(x *ctx, v []Component) style.ClipPath {
	c, _ := readClipPath(x, v)
	return c
}

// shapeReader reads a basic shape's arguments, measuring lengths on x;
// with x nil it only checks them.
type shapeReader struct{ x *ctx }

func (r shapeReader) length(c Component, t term) (style.Length, error) {
	if err := t(c); err != nil {
		return style.Length{}, err
	}
	if r.x == nil {
		return style.Length{}, nil
	}
	return r.x.length(c), nil
}

// readClipPath reads a clip-path value, given without whitespace.
func readClipPath(x *ctx, v []Component) (style.ClipPath, error) {
	var c style.ClipPath
	if len(v) == 1 && isWord(v[0], kwNone) {
		return c, nil
	}
	if len(v) == 0 || len(v) > 2 {
		return c, errors.New("clip-path takes none, a basic shape, a box, or a shape and a box")
	}
	r := shapeReader{x}
	for _, part := range v {
		switch {
		case part.Kind == Ident && c.Box == style.ShapeBoxUnset:
			b, ok := shapeBoxes[strings.ToLower(part.Text)]
			if !ok {
				return c, fmt.Errorf("clip-path: unknown box %q", part.Text)
			}
			c.Box = b
		case urlTerm(part) == nil && len(v) == 1:
			return r.reference(part), nil
		case part.Kind == Function && c.Shape == style.ShapeNone:
			if err := r.shape(&c, part); err != nil {
				return c, fmt.Errorf("clip-path: %s(): %w", strings.ToLower(part.Text), err)
			}
		default:
			return c, fmt.Errorf("clip-path: unexpected %q", part.String())
		}
	}
	if c.Box == style.ShapeBorderBox && c.Shape != style.ShapeNone {
		c.Box = style.ShapeBoxUnset
	}
	return c, nil
}

func (r shapeReader) shape(c *style.ClipPath, f Component) error {
	args := items(f.Args)
	switch strings.ToLower(f.Text) {
	case kwInset:
		c.Shape = style.ShapeInset
		return r.inset(c, args)
	case "xywh":
		c.Shape = style.ShapeInset
		return r.xywh(c, args)
	case kwRect:
		c.Shape = style.ShapeInset
		return r.rect(c, args)
	case kwCircle:
		c.Shape = style.ShapeCircle
		return r.ellipse(c, args, 1)
	case kwEllipse:
		c.Shape = style.ShapeEllipse
		return r.ellipse(c, args, 2)
	case fnPolygon:
		c.Shape = style.ShapePolygon
		return r.polygon(c, args)
	case fnPath:
		c.Shape = style.ShapePath
		return r.path(c, args)
	case "shape":
		c.Shape = style.ShapeShape
		return r.shapeFunction(c, args)
	}
	return errors.New("not a basic shape")
}

// rounded splits off args' round and reads its corners into c.
func (r shapeReader) rounded(c *style.ClipPath, args []Component) ([]Component, error) {
	for i, a := range args {
		if !isWord(a, "round") {
			continue
		}
		radii, err := r.radii(args[i+1:])
		c.Round = radii
		return args[:i], err
	}
	zero := style.Size[style.Length]{Width: style.Px(0), Height: style.Px(0)}
	c.Round = style.Corners[style.Size[style.Length]]{TopLeft: zero, TopRight: zero, BottomRight: zero, BottomLeft: zero}
	return args, nil
}

// radii reads a border-radius: one to four horizontal radii, then after
// a slash one to four vertical ones.
func (r shapeReader) radii(v []Component) (style.Corners[style.Size[style.Length]], error) {
	var out style.Corners[style.Size[style.Length]]
	parts := splitOn(v, isSlash)
	if len(parts) > 2 {
		return out, errors.New("round takes one slash at most")
	}
	var lists [2][4]style.Length
	for k, part := range parts {
		ls, err := r.sides(part, sizeLP)
		if err != nil {
			return out, err
		}
		lists[k] = ls
	}
	if len(parts) == 1 {
		lists[1] = lists[0]
	}
	h, w := lists[1], lists[0]
	out.TopLeft = style.Size[style.Length]{Width: w[0], Height: h[0]}
	out.TopRight = style.Size[style.Length]{Width: w[1], Height: h[1]}
	out.BottomRight = style.Size[style.Length]{Width: w[2], Height: h[2]}
	out.BottomLeft = style.Size[style.Length]{Width: w[3], Height: h[3]}
	return out, nil
}

// sides reads one to four values of t, repeated as CSS repeats a box's
// sides.
func (r shapeReader) sides(v []Component, t term) ([4]style.Length, error) {
	var out [4]style.Length
	if len(v) < 1 || len(v) > 4 {
		return out, fmt.Errorf("expected 1 to 4 values, found %d", len(v))
	}
	var ls [4]style.Length
	for i, c := range v {
		l, err := r.length(c, t)
		if err != nil {
			return out, err
		}
		ls[i] = l
	}
	pick := [4][4]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(v)-1]
	for i := range out {
		out[i] = ls[pick[i]]
	}
	return out, nil
}

func (r shapeReader) inset(c *style.ClipPath, args []Component) error {
	args, err := r.rounded(c, args)
	if err != nil {
		return err
	}
	s, err := r.sides(args, lengthPercent)
	c.Inset = style.Sides[style.Length]{Top: s[0], Right: s[1], Bottom: s[2], Left: s[3]}
	return err
}

// rest is 100% less the lengths ls.
func rest(ls ...style.Length) style.Length {
	l := style.Length{Kind: style.Fixed, Percent: 100, IsPercent: true}
	for _, o := range ls {
		l = l.Less(o)
	}
	return l
}

// xywh reads x, y, a width and a height, as the inset that leaves them.
func (r shapeReader) xywh(c *style.ClipPath, args []Component) error {
	args, err := r.rounded(c, args)
	if err != nil {
		return err
	}
	if len(args) != 4 {
		return fmt.Errorf("expected 4 values, found %d", len(args))
	}
	var ls [4]style.Length
	for i, a := range args {
		t := lengthPercent
		if i >= 2 {
			t = sizeLP
		}
		if ls[i], err = r.length(a, t); err != nil {
			return err
		}
	}
	c.Inset = style.Sides[style.Length]{Top: ls[1], Right: rest(ls[0], ls[2]), Bottom: rest(ls[1], ls[3]), Left: ls[0]}
	return nil
}

// rect reads the top, right, bottom and left edges from the box's
// top-left, auto standing for the box's own, as the inset that leaves
// them.
func (r shapeReader) rect(c *style.ClipPath, args []Component) error {
	args, err := r.rounded(c, args)
	if err != nil {
		return err
	}
	if len(args) != 4 {
		return fmt.Errorf("expected 4 values, found %d", len(args))
	}
	var ls [4]style.Length
	for i, a := range args {
		if isWord(a, "auto") {
			ls[i] = style.Length{Kind: style.Fixed, IsPercent: true}
			if i == 1 || i == 2 {
				ls[i].Percent = 100
			}
			continue
		}
		if ls[i], err = r.length(a, lengthPercent); err != nil {
			return err
		}
	}
	c.Inset = style.Sides[style.Length]{Top: ls[0], Right: rest(ls[1]), Bottom: rest(ls[2]), Left: ls[3]}
	return nil
}

// centre reads the position after at, from the box's top-left.
func (r shapeReader) centre(c *style.ClipPath, pos []Component) error {
	if len(pos) == 3 || len(pos) == 0 {
		return errors.New("at takes a position of one, two or four values")
	}
	p, err := parsePosition(pos)
	if err != nil {
		return err
	}
	c.AtSet = true
	if c.At[0], err = r.length(p.x, lengthPercent); err != nil {
		return err
	}
	if c.At[1], err = r.length(p.y, lengthPercent); err != nil {
		return err
	}
	if p.right {
		c.At[0] = rest(c.At[0])
	}
	if p.bot {
		c.At[1] = rest(c.At[1])
	}
	return nil
}

// ellipse reads a circle's radius or an ellipse's two, and the centre
// after at.
func (r shapeReader) ellipse(c *style.ClipPath, args []Component, radii int) error {
	at := len(args)
	for i, a := range args {
		if isWord(a, "at") {
			at = i
			break
		}
	}
	if at < len(args) {
		if err := r.centre(c, args[at+1:]); err != nil {
			return err
		}
	} else {
		c.At = [2]style.Length{style.Percent(50), style.Percent(50)}
		c.At[0].IsPercent, c.At[1].IsPercent = true, true
	}
	given := args[:at]
	if len(given) != 0 && len(given) != radii {
		return fmt.Errorf("expected %d radii, found %d", radii, len(given))
	}
	for i, a := range given {
		switch {
		case isWord(a, kwClosestSide):
			c.Radius[i] = style.ShapeRadius{Side: style.RadiusClosest}
		case isWord(a, kwFarthestSide):
			c.Radius[i] = style.ShapeRadius{Side: style.RadiusFarthest}
		default:
			l, err := r.length(a, sizeLP)
			if err != nil {
				return err
			}
			c.Radius[i] = style.ShapeRadius{Side: style.RadiusLength, Length: l}
		}
	}
	return nil
}

// fillRule reads parts' leading nonzero or evenodd, if any, into c.
func fillRule(c *style.ClipPath, parts [][]Component) [][]Component {
	if len(parts[0]) == 1 && isWord(parts[0][0], "nonzero", "evenodd") {
		c.EvenOdd = isWord(parts[0][0], "evenodd")
		return parts[1:]
	}
	return parts
}

func (r shapeReader) polygon(c *style.ClipPath, args []Component) error {
	if len(args) == 0 {
		return errors.New("a polygon needs a point")
	}
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	first, roundErr := r.polygonRound(c, parts[0])
	if roundErr != nil {
		return roundErr
	}
	parts = append([][]Component{first}, parts[1:]...)
	if len(first) == 0 {
		parts = parts[1:]
	}
	parts = fillRule(c, parts)
	if len(parts) == 0 {
		return errors.New("a polygon needs a point")
	}
	for _, p := range parts {
		if len(p) != 2 {
			return errors.New("each point is an x and a y")
		}
		x, err := r.length(p[0], lengthPercent)
		if err != nil {
			return err
		}
		y, err := r.length(p[1], lengthPercent)
		if err != nil {
			return err
		}
		if r.x != nil {
			c.Points = append(c.Points, [2]style.Length{x, y})
		}
	}
	return nil
}

// polygonRound reads a polygon's first part's round and its length,
// at its end after any fill rule, and returns what is left of the part.
func (r shapeReader) polygonRound(c *style.ClipPath, part []Component) ([]Component, error) {
	at := -1
	for i, word := range part {
		if isWord(word, "round") {
			at = i
			break
		}
	}
	if at < 0 {
		return part, nil
	}
	if at != len(part)-2 || at > 1 {
		return nil, errors.New("round is a polygon's first, after its fill rule, with one length")
	}
	if part[at+1].Kind == Percentage {
		return nil, errors.New("a polygon is rounded by a length, never a percentage")
	}
	if part[at+1].Num < 0 {
		return nil, errors.New("a polygon's rounding is never negative")
	}
	radius, err := r.length(part[at+1], lengthPercent)
	if err != nil {
		return nil, err
	}
	if r.x != nil {
		c.PolygonRound = radius
	}
	return part[:at], nil
}

func (r shapeReader) path(c *style.ClipPath, args []Component) error {
	if len(args) == 0 {
		return errors.New("a path needs its data")
	}
	parts := fillRule(c, splitOn(args, func(c Component) bool { return c.Kind == Comma }))
	if len(parts) != 1 || len(parts[0]) != 1 || parts[0][0].Kind != String {
		return errors.New("expected a fill rule and a string of path data")
	}
	_, d, ok := outline.Parse(parts[0][0].Text)
	if !ok {
		return errors.New("bad path data")
	}
	c.Path = d
	return nil
}

// lerpClip is t of the way from a to b, two shapes alike (shapesAlike)
// side by side.
func lerpClip(a, b *style.ClipPath, t float32) style.ClipPath {
	out := *b
	lerpLength := func(x, y style.Length, t float32) style.Length {
		l, _ := lerpLength(x, y, t, false)
		return l
	}
	sides := func(x, y style.Sides[style.Length]) style.Sides[style.Length] {
		return style.Sides[style.Length]{Top: lerpLength(x.Top, y.Top, t), Right: lerpLength(x.Right, y.Right, t),
			Bottom: lerpLength(x.Bottom, y.Bottom, t), Left: lerpLength(x.Left, y.Left, t)}
	}
	corner := func(x, y style.Size[style.Length]) style.Size[style.Length] {
		return style.Size[style.Length]{Width: lerpLength(x.Width, y.Width, t), Height: lerpLength(x.Height, y.Height, t)}
	}
	out.Inset = sides(a.Inset, b.Inset)
	out.Round = style.Corners[style.Size[style.Length]]{
		TopLeft: corner(a.Round.TopLeft, b.Round.TopLeft), TopRight: corner(a.Round.TopRight, b.Round.TopRight),
		BottomRight: corner(a.Round.BottomRight, b.Round.BottomRight),
		BottomLeft:  corner(a.Round.BottomLeft, b.Round.BottomLeft),
	}
	for i := range out.Radius {
		if a.Radius[i].Side == style.RadiusLength {
			out.Radius[i].Length = lerpRadius(a.Radius[i].Length, b.Radius[i].Length, t)
		}
	}
	out.At = [2]style.Length{lerpLength(a.At[0], b.At[0], t), lerpLength(a.At[1], b.At[1], t)}
	out.AtSet = a.AtSet || b.AtSet
	out.PolygonRound = lerpRadius(rounding(a.PolygonRound), rounding(b.PolygonRound), t)
	if len(b.Points) > 0 {
		out.Points = make([][2]style.Length, len(b.Points))
		for i := range out.Points {
			out.Points[i] = [2]style.Length{lerpLength(a.Points[i][0], b.Points[i][0], t),
				lerpLength(a.Points[i][1], b.Points[i][1], t)}
		}
	}
	return out
}

// rounding is a polygon's rounding, a length of 0 where it has none.
func rounding(l style.Length) style.Length {
	if l == (style.Length{}) {
		l.Kind = style.Fixed
	}
	return l
}

// lerpRadius is a radius t of the way from a to b, never below zero.
func lerpRadius(a, b style.Length, t float32) style.Length {
	l, _ := lerpLength(a, b, t, true)
	return l
}

var _ = writes(propClipPath, clipPathText, always)

func clipPathText(s *style.Computed) string { return clipPathValue(s.ClipPath) }

//nolint:gochecknoglobals // lookup table
var shapeNames = map[style.ShapeKind]string{
	style.ShapeNone:    "",
	style.ShapeInset:   kwInset,
	style.ShapeCircle:  kwCircle,
	style.ShapeEllipse: kwEllipse,
	style.ShapePolygon: "polygon",
	style.ShapePath:    "path",
	style.ShapeShape:   "shape",
}

// clipPathValue is c as getComputedStyle writes it: its shape, then its
// box when one is written.
func clipPathValue(c style.ClipPath) string {
	if c.Ref != "" {
		return `url("` + c.Ref + `")`
	}
	if c.None() {
		return kwNone
	}
	box := shapeBoxName(c.Box)
	if c.Shape == style.ShapeNone {
		return box
	}

	args := shapeArgs(&c)
	shape := shapeNames[c.Shape] + "(" + args + ")"
	if c.Box == style.ShapeBoxUnset {
		return shape
	}
	return shape + " " + box
}

func shapeBoxName(b style.ShapeBox) string {
	for name, box := range shapeBoxes {
		if box == b {
			return name
		}
	}
	return ""
}

func shapeArgs(c *style.ClipPath) string {
	switch c.Shape {
	case style.ShapeInset:
		return insetArgs(c)
	case style.ShapeCircle:
		return ellipseArgs(c, 1)
	case style.ShapeEllipse:
		return ellipseArgs(c, 2)
	case style.ShapePolygon:
		return polygonArgs(c)
	case style.ShapePath:
		return pathArgs(c)
	case style.ShapeShape:
		return shapeFunctionArgs(c)
	case style.ShapeNone:
	}
	return ""
}

// insetArgs are inset()'s sides, then its corners after round unless
// every one is square.
func insetArgs(c *style.ClipPath) string {
	sides := sidesValue(c.Inset.Top, c.Inset.Right, c.Inset.Bottom, c.Inset.Left)
	r := c.Round
	square := style.Size[style.Length]{Width: style.Px(0), Height: style.Px(0)}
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
func sidesValue(top, right, bottom, left style.Length) string {
	sides := []style.Length{top, right, bottom, left}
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
func ellipseArgs(c *style.ClipPath, radii int) string {
	var args []string
	given := c.Radius[:radii]
	closest := func(r style.ShapeRadius) bool { return r.Side == style.RadiusClosest }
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

func radiusValue(r style.ShapeRadius) string {
	switch r.Side {
	case style.RadiusClosest:
		return kwClosestSide
	case style.RadiusFarthest:
		return kwFarthestSide
	case style.RadiusLength:
	}
	return lengthValue(r.Length)
}

func polygonArgs(c *style.ClipPath) string {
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

func pathArgs(c *style.ClipPath) string {
	data := `"` + c.Path + `"`
	if c.EvenOdd {
		return "evenodd, " + data
	}
	return data
}

// hasRadiusKeyword reports whether c is a circle or an ellipse with a
// radius closest-side or farthest-side, which Chrome neither moves nor
// adds.
func hasRadiusKeyword(c *style.ClipPath) bool {
	if c.Shape != style.ShapeCircle && c.Shape != style.ShapeEllipse {
		return false
	}
	radii := c.Radius[:1]
	if c.Shape == style.ShapeEllipse {
		radii = c.Radius[:]
	}
	for _, r := range radii {
		if r.Side != style.RadiusLength {
			return true
		}
	}
	return false
}

// addClip is b added to a, two basic shapes alike, value by value: a
// circle's or an ellipse's radii and centre, an inset's sides and
// corners, a polygon's points. Any other two do not add, and b replaces a.
func addClip(a, b style.ClipPath, _ bool) (style.ClipPath, bool) {
	addable := a.Shape == style.ShapeInset || a.Shape == style.ShapeCircle ||
		a.Shape == style.ShapeEllipse || a.Shape == style.ShapePolygon
	if !addable || hasRadiusKeyword(&a) || hasRadiusKeyword(&b) || !shapesAlike(&a, &b) {
		return b, false
	}
	sum := lerpClip(&a, &b, 1)
	sum.Inset = style.Sides[style.Length]{
		Top:    plus(a.Inset.Top, b.Inset.Top),
		Right:  plus(a.Inset.Right, b.Inset.Right),
		Bottom: plus(a.Inset.Bottom, b.Inset.Bottom),
		Left:   plus(a.Inset.Left, b.Inset.Left),
	}
	sum.Round = style.Corners[style.Size[style.Length]]{
		TopLeft:     plusSize(a.Round.TopLeft, b.Round.TopLeft),
		TopRight:    plusSize(a.Round.TopRight, b.Round.TopRight),
		BottomRight: plusSize(a.Round.BottomRight, b.Round.BottomRight),
		BottomLeft:  plusSize(a.Round.BottomLeft, b.Round.BottomLeft),
	}
	for i := range sum.Radius {
		if a.Radius[i].Side == style.RadiusLength {
			sum.Radius[i].Length = plus(a.Radius[i].Length, b.Radius[i].Length)
		}
	}
	sum.At = [2]style.Length{plus(a.At[0], b.At[0]), plus(a.At[1], b.At[1])}
	sum.PolygonRound = plus(rounding(a.PolygonRound), rounding(b.PolygonRound))
	for i := range sum.Points {
		sum.Points[i] = [2]style.Length{plus(a.Points[i][0], b.Points[i][0]), plus(a.Points[i][1], b.Points[i][1])}
	}
	return sum, true
}

func plus(a, b style.Length) style.Length {
	sum, _ := addLength(a, b)
	return sum
}

func plusSize(a, b style.Size[style.Length]) style.Size[style.Length] {
	return style.Size[style.Length]{Width: plus(a.Width, b.Width), Height: plus(a.Height, b.Height)}
}
