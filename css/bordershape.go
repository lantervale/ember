package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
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
func readBorderShapeValue(v []Component) (values.BorderShape, bool) {
	b, err := readBorderShape(items(v))

	return b, err == nil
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
