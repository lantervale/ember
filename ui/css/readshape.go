package css

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/outline"
	"github.com/lantervale/ember/internal/values"
)

// readShapeLength reads a length of a shape, checked against its term.
func readShapeLength(c Component, t term) (specifiedLength, error) {
	if err := t(c); err != nil {
		return specifiedLength{}, err
	}
	l, _ := readLength(c)

	return l, nil
}

// specifiedPercent is a plain percentage as a specified length.
func specifiedPercent(pct float64) specifiedLength {
	return values.NewSize(computed.Fixed, values.Pct(pct))
}

// restOf is 100% less the lengths ls; a length that can't be taken off a
// percentage takes nothing off.
func restOf(ls ...specifiedLength) specifiedLength {
	dim := values.Pct(100)
	for _, l := range ls {
		less, ok := dim.Add(sizeDim(l), -1)
		if ok {
			dim = less
		}
	}

	return values.NewSize(computed.Fixed, dim)
}

// sizeDim is the length-percentage s as one dimension: the maths left on it, else
// the sum of its parts.
func sizeDim(s specifiedLength) values.Dim {
	if maths := s.Maths(); maths != nil {
		return *maths
	}

	dim := values.Pixels(s.Px())
	dim, _ = dim.Add(values.Ems(s.Em()), 1)
	dim, _ = dim.Add(values.Rems(s.Rem()), 1)
	if pct, ok := s.Percent(); ok {
		dim, _ = dim.Add(values.Pct(pct), 1)
	}

	return dim
}

// readPlace reads a position of one, two or four values, from the box's
// top-left, an offset from the right or the bottom turned round.
func readPlace(v []Component) ([2]specifiedLength, error) {
	var at [2]specifiedLength
	if len(v) == 3 || len(v) == 0 {
		return at, errors.New("a position takes one, two or four values")
	}
	p, err := parsePosition(v)
	if err != nil {
		return at, err
	}
	if at[0], err = readShapeLength(p.x, lengthPercent); err != nil {
		return at, err
	}
	if at[1], err = readShapeLength(p.y, lengthPercent); err != nil {
		return at, err
	}
	if p.right {
		at[0] = restOf(at[0])
	}
	if p.bot {
		at[1] = restOf(at[1])
	}

	return at, nil
}

// readShapeAngle reads an angle of a shape, never a bare number.
func readShapeAngle(a Component) (Dim, error) {
	if _, err := angle(a); err != nil || a.Kind == Number {
		return Dim{}, fmt.Errorf("expected an angle, found %q", a.String())
	}

	return readAngle(a), nil
}

// readShape reads a clip-path value, given without whitespace: none, a
// basic shape, a reference box, or a shape and a box in either order, or
// a url() to an SVG clipPath.
func readShape(v []Component) (values.Shape, error) {
	var s values.Shape
	if len(v) == 1 && isWord(v[0], kwNone) {
		return s, nil
	}
	if len(v) == 0 || len(v) > 2 {
		return s, errors.New("clip-path takes none, a basic shape, a box, or a shape and a box")
	}
	for _, part := range v {
		switch {
		case part.Kind == Ident && s.Box == computed.ShapeBoxUnset:
			b, ok := shapeBoxes[strings.ToLower(part.Text)]
			if !ok {
				return s, fmt.Errorf("clip-path: unknown box %q", part.Text)
			}
			s.Box = b
		case urlTerm(part) == nil && len(v) == 1:
			s.Ref = urlText(part)
			return s, nil
		case part.Kind == Function && s.Shape == computed.ShapeNone:
			if err := readBasicShape(&s, part); err != nil {
				return s, fmt.Errorf("clip-path: %s(): %w", strings.ToLower(part.Text), err)
			}
		default:
			return s, fmt.Errorf("clip-path: unexpected %q", part.String())
		}
	}
	if s.Box == computed.ShapeBorderBox && s.Shape != computed.ShapeNone {
		s.Box = computed.ShapeBoxUnset
	}

	return s, nil
}

// readBasicShape reads one basic shape function into s.
func readBasicShape(s *values.Shape, f Component) error {
	args := items(f.Args)
	switch strings.ToLower(f.Text) {
	case kwInset:
		s.Shape = computed.ShapeInset
		return readInset(s, args)
	case "xywh":
		s.Shape = computed.ShapeInset
		return readXywh(s, args)
	case kwRect:
		s.Shape = computed.ShapeInset
		return readRect(s, args)
	case kwCircle:
		s.Shape = computed.ShapeCircle
		return readEllipse(s, args, 1)
	case kwEllipse:
		s.Shape = computed.ShapeEllipse
		return readEllipse(s, args, 2)
	case fnPolygon:
		s.Shape = computed.ShapePolygon
		return readPolygon(s, args)
	case fnPath:
		s.Shape = computed.ShapePath
		return readPath(s, args)
	case "shape":
		s.Shape = computed.ShapeShape
		return readShapeFunction(s, args)
	}

	return errors.New("not a basic shape")
}

// readRounded splits off args' round and reads its corners into s, zero
// corners without it.
func readRounded(s *values.Shape, args []Component) ([]Component, error) {
	for i, a := range args {
		if !isWord(a, "round") {
			continue
		}
		radii, err := readRadii(args[i+1:])
		s.Round = radii

		return args[:i], err
	}
	zero := values.NewSize(computed.Fixed, values.Pixels(0))
	for i := range s.Round {
		s.Round[i] = [2]specifiedLength{zero, zero}
	}

	return args, nil
}

// readRadii reads a border-radius: one to four horizontal radii, then
// after a slash one to four vertical ones; the corners top-left, top-right,
// bottom-right, bottom-left, each its width then its height.
func readRadii(v []Component) ([4][2]specifiedLength, error) {
	var out [4][2]specifiedLength
	parts := splitOn(v, isSlash)
	if len(parts) > 2 {
		return out, errors.New("round takes one slash at most")
	}
	var lists [2][4]specifiedLength
	for k, part := range parts {
		ls, err := readShapeSides(part, sizeLP)
		if err != nil {
			return out, err
		}
		lists[k] = ls
	}
	if len(parts) == 1 {
		lists[1] = lists[0]
	}
	for i := range out {
		out[i] = [2]specifiedLength{lists[0][i], lists[1][i]}
	}

	return out, nil
}

// readShapeSides reads one to four values of t, repeated as CSS repeats a
// box's sides.
func readShapeSides(v []Component, t term) ([4]specifiedLength, error) {
	var out [4]specifiedLength
	if len(v) < 1 || len(v) > 4 {
		return out, fmt.Errorf("expected 1 to 4 values, found %d", len(v))
	}
	var ls [4]specifiedLength
	for i, c := range v {
		l, err := readShapeLength(c, t)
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

func readInset(s *values.Shape, args []Component) error {
	args, err := readRounded(s, args)
	if err != nil {
		return err
	}
	s.Inset, err = readShapeSides(args, lengthPercent)

	return err
}

// readXywh reads x, y, a width and a height, as the inset that leaves them.
func readXywh(s *values.Shape, args []Component) error {
	args, err := readRounded(s, args)
	if err != nil {
		return err
	}
	if len(args) != 4 {
		return fmt.Errorf("expected 4 values, found %d", len(args))
	}
	var ls [4]specifiedLength
	for i, a := range args {
		t := lengthPercent
		if i >= 2 {
			t = sizeLP
		}
		if ls[i], err = readShapeLength(a, t); err != nil {
			return err
		}
	}
	s.Inset = [4]specifiedLength{ls[1], restOf(ls[0], ls[2]), restOf(ls[1], ls[3]), ls[0]}

	return nil
}

// readRect reads the top, right, bottom and left edges from the box's
// top-left, auto standing for the box's own, as the inset that leaves
// them.
func readRect(s *values.Shape, args []Component) error {
	args, err := readRounded(s, args)
	if err != nil {
		return err
	}
	if len(args) != 4 {
		return fmt.Errorf("expected 4 values, found %d", len(args))
	}
	var ls [4]specifiedLength
	for i, a := range args {
		if isWord(a, "auto") {
			ls[i] = specifiedPercent(0)
			if i == 1 || i == 2 {
				ls[i] = specifiedPercent(100)
			}
			continue
		}
		if ls[i], err = readShapeLength(a, lengthPercent); err != nil {
			return err
		}
	}
	s.Inset = [4]specifiedLength{ls[0], restOf(ls[1]), restOf(ls[2]), ls[3]}

	return nil
}

// readEllipse reads a circle's radius or an ellipse's two, and the centre
// after at, the box's middle without it.
func readEllipse(s *values.Shape, args []Component, radii int) error {
	at := len(args)
	for i, a := range args {
		if isWord(a, "at") {
			at = i
			break
		}
	}
	if at < len(args) {
		centre, err := readPlace(args[at+1:])
		if err != nil {
			return err
		}
		s.At, s.AtSet = centre, true
	} else {
		s.At = [2]specifiedLength{specifiedPercent(50), specifiedPercent(50)}
	}
	given := args[:at]
	if len(given) != 0 && len(given) != radii {
		return fmt.Errorf("expected %d radii, found %d", radii, len(given))
	}
	for i, a := range given {
		switch {
		case isWord(a, kwClosestSide):
			s.Radius[i] = values.Radius{Side: computed.RadiusClosest}
		case isWord(a, kwFarthestSide):
			s.Radius[i] = values.Radius{Side: computed.RadiusFarthest}
		default:
			l, err := readShapeLength(a, sizeLP)
			if err != nil {
				return err
			}
			s.Radius[i] = values.Radius{Side: computed.RadiusLength, Length: l}
		}
	}

	return nil
}

// readFillRule reads parts' leading nonzero or evenodd, if any, into s.
func readFillRule(s *values.Shape, parts [][]Component) [][]Component {
	if len(parts[0]) == 1 && isWord(parts[0][0], "nonzero", "evenodd") {
		s.EvenOdd = isWord(parts[0][0], "evenodd")
		return parts[1:]
	}

	return parts
}

func readPolygon(s *values.Shape, args []Component) error {
	if len(args) == 0 {
		return errors.New("a polygon needs a point")
	}
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	first, roundErr := readPolygonRound(s, parts[0])
	if roundErr != nil {
		return roundErr
	}
	parts = append([][]Component{first}, parts[1:]...)
	if len(first) == 0 {
		parts = parts[1:]
	}
	parts = readFillRule(s, parts)
	if len(parts) == 0 {
		return errors.New("a polygon needs a point")
	}
	for _, p := range parts {
		if len(p) != 2 {
			return errors.New("each point is an x and a y")
		}
		x, err := readShapeLength(p[0], lengthPercent)
		if err != nil {
			return err
		}
		y, err := readShapeLength(p[1], lengthPercent)
		if err != nil {
			return err
		}
		s.Points = append(s.Points, [2]specifiedLength{x, y})
	}

	return nil
}

// readPolygonRound reads a polygon's first part's round and its length,
// at its end after any fill rule, and returns what is left of the part.
func readPolygonRound(s *values.Shape, part []Component) ([]Component, error) {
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
	radius, err := readShapeLength(part[at+1], lengthPercent)
	if err != nil {
		return nil, err
	}
	s.PolygonRound = radius

	return part[:at], nil
}

func readPath(s *values.Shape, args []Component) error {
	if len(args) == 0 {
		return errors.New("a path needs its data")
	}
	parts := readFillRule(s, splitOn(args, func(c Component) bool { return c.Kind == Comma }))
	if len(parts) != 1 || len(parts[0]) != 1 || parts[0][0].Kind != String {
		return errors.New("expected a fill rule and a string of path data")
	}
	_, d, ok := outline.Parse(parts[0][0].Text)
	if !ok {
		return errors.New("bad path data")
	}
	s.Path = d

	return nil
}

// readShapeOutside reads a shape-outside value: none, a basic shape, a box,
// a shape and a box in either order, or an image, which is none, the
// picture's own shape to stand for it once floats wrap round it.
func readShapeOutside(v []Component) (values.Shape, error) {
	var s values.Shape
	if len(v) == 1 && isWord(v[0], kwNone) {
		return s, nil
	}
	if len(v) == 1 && imageTerm(v[0]) == nil {
		return s, nil
	}
	if len(v) == 0 || len(v) > 2 {
		return s, errors.New("shape-outside takes none, a basic shape, a box, a shape and a box, or an image")
	}
	for _, part := range v {
		if err := readOutsidePart(&s, part); err != nil {
			return s, err
		}
	}
	if s.Box == computed.ShapeMarginBox && s.Shape != computed.ShapeNone {
		s.Box = computed.ShapeBoxUnset
	}

	return s, nil
}

// readOutsidePart reads one part of shape-outside: a float box, or a basic
// shape, path() and shape() among them as Chrome has it.
func readOutsidePart(s *values.Shape, part Component) error {
	switch {
	case part.Kind == Ident && s.Box == computed.ShapeBoxUnset:
		box, ok := floatBoxes[strings.ToLower(part.Text)]
		if !ok {
			return fmt.Errorf("shape-outside: unknown box %q", part.Text)
		}
		s.Box = box
		return nil
	case part.Kind == Function && s.Shape == computed.ShapeNone:
		err := readBasicShape(s, part)
		if err != nil {
			return fmt.Errorf("shape-outside: %s(): %w", strings.ToLower(part.Text), err)
		}
		return nil
	}

	return fmt.Errorf("shape-outside: unexpected %q", part.String())
}

// readBorderShape reads none, or one or two shapes each followed by its
// box or not.
func readBorderShape(v []Component) (values.BorderShape, error) {
	var b values.BorderShape
	if len(v) == 1 && isWord(v[0], kwNone) {
		b.None = true
		return b, nil
	}
	var halves [][]Component
	for _, c := range v {
		if c.Kind == Function {
			halves = append(halves, nil)
		}
		if len(halves) == 0 {
			return b, errors.New("border-shape takes a basic shape first")
		}
		last := len(halves) - 1
		halves[last] = append(halves[last], c)
	}
	if len(halves) == 0 || len(halves) > 2 {
		return b, errors.New("border-shape takes one or two basic shapes")
	}
	outer, err := readShapeHalf(halves[0], computed.ShapeBorderBox)
	if err != nil {
		return b, err
	}
	b.Outer = outer
	if len(halves) == 2 {
		inner, innerErr := readShapeHalf(halves[1], computed.ShapePaddingBox)
		if innerErr != nil {
			return b, innerErr
		}
		b.Inner, b.HasInner = inner, true
	}

	return b, nil
}

// readShapeHalf reads a basic shape and its box, unset where it is
// fallback, the box a shape of its place takes when none is written.
func readShapeHalf(half []Component, fallback computed.ShapeBox) (values.Shape, error) {
	if len(half) > 2 {
		return values.Shape{}, errors.New("a border-shape's shape takes one box")
	}
	shape, err := readShape(half[:1])
	if err != nil {
		return shape, err
	}
	if shape.Shape == computed.ShapeNone {
		return shape, errors.New("expected a basic shape")
	}
	if len(half) == 2 {
		box, ok := borderShapeBoxes[strings.ToLower(half[1].Text)]
		if half[1].Kind != Ident || !ok {
			return shape, errors.New("expected a box after a border-shape's shape")
		}
		shape.Box = box
	}
	if shape.Box == fallback {
		shape.Box = computed.ShapeBoxUnset
	}

	return shape, nil
}

// readViewBox reads an object-view-box value, given without whitespace.
func readViewBox(v []Component) (values.ViewBox, error) {
	var b values.ViewBox
	if len(v) != 1 {
		return b, errors.New("object-view-box takes none or one of inset(), rect() and xywh()")
	}
	if isWord(v[0], kwNone) {
		return b, nil
	}
	f := v[0]
	kind, ok := viewBoxKinds[strings.ToLower(f.Text)]
	if f.Kind != Function || !ok {
		return b, fmt.Errorf("object-view-box: unexpected %q", f.String())
	}
	b.Kind = kind
	args := items(f.Args)
	var err error
	switch kind {
	case computed.ViewBoxInset:
		b.Values, err = readShapeSides(args, lengthPercent)
	case computed.ViewBoxRect:
		err = readRectEdges(&b, args)
	case computed.ViewBoxXywh:
		err = readXywhValues(&b, args)
	case computed.ViewBoxNone:
	}
	if err != nil {
		return values.ViewBox{}, fmt.Errorf("object-view-box: %s(): %w", strings.ToLower(f.Text), err)
	}

	return b, nil
}

// readRectEdges reads rect()'s four edges, each a length or auto.
func readRectEdges(b *values.ViewBox, args []Component) error {
	if len(args) != 4 {
		return fmt.Errorf("expected 4 values, found %d", len(args))
	}
	for i, a := range args {
		if isWord(a, kwAuto) {
			b.Auto[i] = true
			continue
		}
		l, err := readShapeLength(a, lengthPercent)
		if err != nil {
			return err
		}
		b.Values[i] = l
	}

	return nil
}

// readXywhValues reads xywh()'s x, y, width and height, the sides never
// negative.
func readXywhValues(b *values.ViewBox, args []Component) error {
	if len(args) != 4 {
		return fmt.Errorf("expected 4 values, found %d", len(args))
	}
	for i, a := range args {
		t := lengthPercent
		if i >= 2 {
			t = sizeLP
		}
		l, err := readShapeLength(a, t)
		if err != nil {
			return err
		}
		b.Values[i] = l
	}

	return nil
}

// urlText is the address a url() or src() component holds.
func urlText(u Component) string {
	if u.Kind == URL {
		return u.Text
	}
	args := items(u.Args)
	if len(args) == 0 {
		return ""
	}
	return args[0].Text
}
