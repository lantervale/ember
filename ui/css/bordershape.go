package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// border-shape (CSS Borders 4): none, or a basic shape the border runs
// along outside and, after it, one it runs along inside, each with its
// box; the outer shape's box is the border box and the inner's the
// padding box where none is written. Two border-shapes move shape by
// shape as clip-path's do, a missing inner shape the outer one. Nothing
// draws them yet.

var _ = writes("border-shape", borderShapeText, always)

// borderShapeBoxes are the boxes a border-shape's shape is placed in.
//
//nolint:gochecknoglobals // lookup table
var borderShapeBoxes = func() map[string]computed.ShapeBox {
	boxes := make(map[string]computed.ShapeBox, len(shapeBoxes)+1)
	for name, box := range shapeBoxes {
		boxes[name] = box
	}
	boxes["half-border-box"] = computed.ShapeHalfBorderBox
	return boxes
}()

func checkBorderShape(v []Component) error {
	_, err := readBorderShape(items(v))
	return err
}

// readBorderShapeValue reads a border-shape value as its described entry does.
func readBorderShapeValue(v []Component) (specifiedBorderShape, bool) {
	b, err := readBorderShape(items(v))

	return b, err == nil
}

// borderShapes interpolates two border-shapes shape by shape, as clip-path
// moves its shapes, one without an inner shape taking its outer one.
//
//nolint:gochecknoglobals // an interpolation, fixed
var borderShapes = interp[computed.BorderShape]{
	lerp: func(a, b computed.BorderShape, t float32) (computed.BorderShape, bool) {
		if a.None() || b.None() {
			return a, false
		}
		a, b = boxedLike(a, b), boxedLike(b, a)
		outer, outerOK := clipPaths.lerp(a.Outer, b.Outer, t)
		inner, innerOK := clipPaths.lerp(innerShape(a), innerShape(b), t)
		out := computed.BorderShape{Outer: outer, Inner: inner, HasInner: a.HasInner || b.HasInner}
		return out, outerOK && innerOK
	},
	equal: func(a, b computed.BorderShape) bool { return a.Equal(&b) },
}

// boxedLike is a, a lone shape written without its box taking the boxes
// of other's two shapes, as Chrome moves one toward the other.
func boxedLike(a, other computed.BorderShape) computed.BorderShape {
	if a.HasInner || !other.HasInner || a.Outer.Box != computed.ShapeBoxUnset {
		return a
	}
	a.Inner = a.Outer
	a.Outer.Box = other.Outer.Box
	a.Inner.Box = other.Inner.Box
	a.HasInner = true
	return a
}

// innerShape is b's inner shape, or its outer one in the inner's place:
// the border box written where it was the outer's unwritten box.
func innerShape(b computed.BorderShape) computed.ClipPath {
	if b.HasInner {
		return b.Inner
	}
	inner := b.Outer
	if inner.Box == computed.ShapeBoxUnset {
		inner.Box = computed.ShapeBorderBox
	}
	return inner
}

// borderShapeText is border-shape as computed: none, or its shapes, each
// with its box where it is not its place's own.
func borderShapeText(s *computed.Computed) string {
	b := s.BorderShape
	if b.None() {
		return kwNone
	}
	words := []string{shapeHalfText(b.Outer)}
	if b.HasInner {
		words = append(words, shapeHalfText(b.Inner))
	}
	return strings.Join(words, " ")
}

func shapeHalfText(c computed.ClipPath) string {
	box := c.Box
	c.Box = computed.ShapeBoxUnset
	shape := clipPathValue(c)
	if box == computed.ShapeBoxUnset {
		return shape
	}
	for name, b := range borderShapeBoxes {
		if b == box {
			return shape + " " + name
		}
	}
	return shape
}
