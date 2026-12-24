package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

const (
	kwMarginBox = "margin-box"
)

var (
	_ = writes(computed.PropShapeOutside, shapeOutsideText, always)
	_ = writes("shape-image-threshold", shapeImageThresholdText, always)
)

//nolint:gochecknoglobals // lookup table
var floatBoxes = map[string]computed.ShapeBox{
	kwMarginBox:  computed.ShapeMarginBox,
	kwBorderBox:  computed.ShapeBorderBox,
	kwPaddingBox: computed.ShapePaddingBox,
	kwContentBox: computed.ShapeContentBox,
}

// checkShapeOutside takes none, a basic shape, a box, a shape and a box in
// either order, or an image.
func checkShapeOutside(v []Component) error {
	_, err := readShapeOutside(v)
	return err
}

// readShapeOutsideValue reads a shape-outside value as its described entry does.
func readShapeOutsideValue(v []Component) (values.Shape, bool) {
	s, err := readShapeOutside(v)

	return s, err == nil
}

// shapeOutsideText is shape-outside as getComputedStyle writes it: as
// clip-path is, margin-box being the box left out; "" for an image, read
// as declared.
func shapeOutsideText(s *computed.Computed) string {
	c := s.ShapeOutside
	if c.Box == computed.ShapeMarginBox && c.Shape == computed.ShapeNone {
		return kwMarginBox
	}
	if c.None() {
		return ""
	}
	return clipPathValue(c)
}

func shapeImageThresholdText(s *computed.Computed) string {
	return decimal(s.ShapeImageThreshold)
}
