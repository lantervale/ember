//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// resolveCornerShape is the exponent of s on the element.
func (x *ctx) resolveCornerShape(s values.CornerShape) float32 {
	if s.Plain {
		return s.Exponent
	}

	return x.resolveNumber(s.Maths)
}

// cornerShapeProps are the four corners' longhands, described.
func cornerShapeProps() map[string]engineProp {
	m := make(map[string]engineProp, len(cornerShapeLonghands))
	for name, get := range cornerShapeLonghands {
		m[name] = describedOn(get, (*ctx).resolveCornerShape, cornerShapes).engine()
	}

	return m
}

// cornerShapeLonghands are the four corners' longhands, in corner-shape's
// order, by the field each sets.
//
//nolint:gochecknoglobals // the corners' table
var cornerShapeLonghands = map[string]func(c *computed.Computed) *float32{
	"corner-top-left-shape":     func(c *computed.Computed) *float32 { return &c.CornerShapes.TopLeft },
	"corner-top-right-shape":    func(c *computed.Computed) *float32 { return &c.CornerShapes.TopRight },
	"corner-bottom-right-shape": func(c *computed.Computed) *float32 { return &c.CornerShapes.BottomRight },
	"corner-bottom-left-shape":  func(c *computed.Computed) *float32 { return &c.CornerShapes.BottomLeft },
}

// cornerShapes interpolates two corners' shapes by their half corners.
//
//nolint:gochecknoglobals // an interpolation, fixed
var cornerShapes = interp[float32]{
	lerp: func(a, b float32, t float32) (float32, bool) {
		half := lerpf(halfCorner(a), halfCorner(b), t)
		return exponentOf(half), true
	},
	equal: same[float32],
}

// halfCorner is where the superellipse of exponent k meets the corner's
// diagonal, as a share of its size from the corner's outer point: 0.5
// for a bevel, 1 for a square, 0 for a notch, a negative exponent the
// mirror of the positive one.
func halfCorner(k float32) float32 {
	if k < 0 {
		return 1 - halfCorner(-k)
	}
	return float32(math.Pow(0.5, math.Pow(2, -float64(k))))
}

// exponentOf is halfCorner's inverse, infinity past 1 and -infinity
// below 0.
func exponentOf(half float32) float32 {
	switch {
	case half >= 1:
		return float32(math.Inf(1))
	case half <= 0:
		return float32(math.Inf(-1))
	case half < 0.5:
		return -exponentOf(1 - half)
	}
	k := -math.Log2(math.Log(float64(half)) / math.Log(0.5))
	return float32(k)
}
