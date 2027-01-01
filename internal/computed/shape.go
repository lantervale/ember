package computed

import (
	"math"
	"strings"

	"github.com/lantervale/ember/geom"
)

const propPointerEvents = "pointer-events"

// ShapeProperties are the longhands that a rule may give a shape of an svg, as its picture reads them.
//
//nolint:gochecknoglobals // a table, never written
var ShapeProperties = [...]string{
	PropDisplay, PropVisibility, PropOpacity, PropTransform, PropColor,
	PropFill, PropStroke, PropFillOpacity, PropStrokeOpacity, PropStrokeWidth,
	PropTextAnchor, PropFontSize, PropFontWeight, PropFontStyle, PropFontFamily,
	propPointerEvents,
	PropStrokeLinecap, PropStrokeLinejoin, PropStrokeMiterlimit, PropStrokeDasharray, PropStrokeDashoffset,
	PropFillRule, PropClipRule, PropPaintOrder,
}

// ShapeSet is some of ShapeProperties, a bit for each by its place.
type ShapeSet uint32

// ShapeText is what c says of the properties of set, as the style of an element in a picture.
func ShapeText(c *Computed, set ShapeSet) string {
	var said []string
	for i, name := range ShapeProperties {
		if set&(1<<i) == 0 {
			continue
		}
		if value := c.shapeValue(name); value != "" {
			said = append(said, name+": "+value)
		}
	}

	return strings.Join(said, "; ")
}

// shapeValue is "" for a value that a picture has no words for.
func (c *Computed) shapeValue(name string) string {
	ink := c.Ink()
	switch name {
	case PropDisplay:
		if c.Display == DisplayNone {
			return SvgPaint{Kind: PaintNone}.text()
		}

		return "inline"
	case PropVisibility:
		if c.Visible {
			return "visible"
		}

		return "hidden"
	case PropOpacity:
		return decimalText(c.Opacity)
	case PropTransform:
		return matrixOf(c.Transform)
	case propPointerEvents:
		if c.PointerNone {
			return SvgPaint{Kind: PaintNone}.text()
		}

		return WordAuto
	case PropColor:
		return RGBAText(c.Color)
	case PropFontSize, PropFontWeight, PropFontStyle, PropFontFamily:
		return c.Font.declared(name)
	}

	return ink.value(name)
}

// turnNoise is what a turn by a right angle leaves of a zero, computed in floats.
const turnNoise = 1e-6

// matrixOf is ops as one matrix() of a picture, "" where they move by a percentage or out of the
// page.
func matrixOf(ops []TransformOp) string {
	whole := Identity4()
	for _, op := range ops {
		m, known := op.Matrix4(geom.Vec2{}, false)
		if !known {
			return ""
		}
		whole = whole.Times(m)
	}
	if !whole.Is2D() {
		return ""
	}

	var entries []string
	for _, at := range [...]int{0, 1, 4, 5, 12, 13} {
		entry := float32(whole[at])
		if math.Abs(float64(entry)) < turnNoise {
			entry = 0
		}
		entries = append(entries, decimalText(entry))
	}

	return "matrix(" + strings.Join(entries, ",") + ")"
}
