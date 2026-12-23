package css

import (
	"math"
	"strings"
)

// specifiedCornerShape is a corner-*-shape as declared: a keyword's or an
// infinity's exponent, else the number or math of numbers of a
// superellipse(), worked out on the element.
type specifiedCornerShape struct {
	exponent float32
	maths    Dim
	plain    bool
}

// readCornerShape reads a corner's shape: a keyword, or superellipse() of a
// number, a math function of numbers, infinity or -infinity; false for
// another word.
func readCornerShape(c Component) (specifiedCornerShape, bool) {
	if c.Kind == Ident {
		exponent, ok := cornerShapeKeywords[strings.ToLower(c.Text)]

		return specifiedCornerShape{exponent: exponent, plain: true}, ok
	}
	args := items(c.Args)
	if len(args) == 0 {
		return specifiedCornerShape{}, false
	}
	arg := args[0]
	switch {
	case isWord(arg, kwInfinity):
		return specifiedCornerShape{exponent: float32(math.Inf(1)), plain: true}, true
	case isWord(arg, "-"+kwInfinity):
		return specifiedCornerShape{exponent: float32(math.Inf(-1)), plain: true}, true
	}
	maths, ok := readNumber(arg)

	return specifiedCornerShape{maths: maths}, ok
}

// resolveCornerShape is the exponent of s on the element.
func (x *ctx) resolveCornerShape(s specifiedCornerShape) float32 {
	if s.plain {
		return s.exponent
	}

	return x.resolveNumber(s.maths)
}

// cornerShapeProps are the four corners' longhands, described.
func cornerShapeProps() map[string]prop {
	m := make(map[string]prop, len(cornerShapeLonghands))
	for name, get := range cornerShapeLonghands {
		m[name] = onElement(get, one(readCornerShape), (*ctx).resolveCornerShape, cornerShapes)
	}

	return m
}
