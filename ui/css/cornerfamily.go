//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/values"

// resolveCornerShape is the exponent of s on the element.
func (x *ctx) resolveCornerShape(s values.CornerShape) float32 {
	if s.Plain {
		return s.Exponent
	}

	return x.resolveNumber(s.Maths)
}

// cornerShapeProps are the four corners' longhands, described.
func cornerShapeProps() map[string]prop {
	m := make(map[string]prop, len(cornerShapeLonghands))
	for name, get := range cornerShapeLonghands {
		m[name] = onElement(get, one(readCornerShape), (*ctx).resolveCornerShape, cornerShapes)
	}

	return m
}
