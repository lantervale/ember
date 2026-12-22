package css

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propShapeOutside = "shape-outside"
	kwMarginBox      = "margin-box"
)

var (
	_ = writes(propShapeOutside, shapeOutsideText, always)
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
	_, err := readShapeOutside(nil, v)
	return err
}

func shapeOutside(x *ctx, v []Component) computed.ClipPath {
	c, _ := readShapeOutside(x, v)
	return c
}

// readShapeOutside reads a shape-outside value: an image is none, which
// the picture's own shape will stand for once floats wrap round it.
func readShapeOutside(x *ctx, v []Component) (computed.ClipPath, error) {
	var c computed.ClipPath
	if len(v) == 1 && isWord(v[0], kwNone) {
		return c, nil
	}
	if len(v) == 1 && imageTerm(v[0]) == nil {
		return c, nil
	}
	if len(v) == 0 || len(v) > 2 {
		return c, errors.New("shape-outside takes none, a basic shape, a box, a shape and a box, or an image")
	}

	r := shapeReader{x}
	for _, part := range v {
		if err := r.shapeOutsidePart(&c, part); err != nil {
			return c, err
		}
	}
	if c.Box == computed.ShapeMarginBox && c.Shape != computed.ShapeNone {
		c.Box = computed.ShapeBoxUnset
	}
	return c, nil
}

func (r shapeReader) shapeOutsidePart(c *computed.ClipPath, part Component) error {
	switch {
	case part.Kind == Ident && c.Box == computed.ShapeBoxUnset:
		box, ok := floatBoxes[strings.ToLower(part.Text)]
		if !ok {
			return fmt.Errorf("shape-outside: unknown box %q", part.Text)
		}
		c.Box = box
		return nil
	case part.Kind == Function && c.Shape == computed.ShapeNone:
		err := r.shape(c, part)
		if err != nil {
			return fmt.Errorf("shape-outside: %s(): %w", strings.ToLower(part.Text), err)
		}
		return nil
	}
	return fmt.Errorf("shape-outside: unexpected %q", part.String())
}

func shapeImageThreshold(x *ctx, v []Component) float32 {
	return float32(clamp01(float64(x.num(v[0]))))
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
