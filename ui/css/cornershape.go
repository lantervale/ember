package css

import (
	"errors"
	"math"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// corner-shape (CSS Borders 4): each corner's shape as a superellipse of
// exponent K, its keywords standing for one (round 1, squircle 2, square
// infinity, bevel 0, scoop -1, notch -infinity). A corner computes to
// superellipse(K), and moves as Chrome moves it: by the point where the
// curve meets the corner's diagonal, half of the corner's size at K = 0.
// Only square is drawn: a corner of no radius. The others are drawn round.

const (
	kwSuperellipse = "superellipse"
	kwInfinity     = "infinity"
)

// The shorthands of two corners.
const (
	shortCornerTopShape         = "corner-top-shape"
	shortCornerRightShape       = "corner-right-shape"
	shortCornerBottomShape      = "corner-bottom-shape"
	shortCornerLeftShape        = "corner-left-shape"
	shortCornerBlockStartShape  = "corner-block-start-shape"
	shortCornerBlockEndShape    = "corner-block-end-shape"
	shortCornerInlineStartShape = "corner-inline-start-shape"
	shortCornerInlineEndShape   = "corner-inline-end-shape"
)

// cornerShapeLonghands are the four corners' longhands, in corner-shape's
// order, by the field each sets.
//
//nolint:gochecknoglobals,goconst // the corners' table
var cornerShapeLonghands = map[string]func(c *computed.Computed) *float32{
	"corner-top-left-shape":     func(c *computed.Computed) *float32 { return &c.CornerShapes.TopLeft },
	"corner-top-right-shape":    func(c *computed.Computed) *float32 { return &c.CornerShapes.TopRight },
	"corner-bottom-right-shape": func(c *computed.Computed) *float32 { return &c.CornerShapes.BottomRight },
	"corner-bottom-left-shape":  func(c *computed.Computed) *float32 { return &c.CornerShapes.BottomLeft },
}

// cornerShapeKeywords are the exponents the keywords stand for.
//
//nolint:gochecknoglobals // a lookup table
var cornerShapeKeywords = map[string]float32{
	kwRound: 1, "squircle": 2, "square": float32(math.Inf(1)),
	"bevel": 0, "scoop": -1, "notch": float32(math.Inf(-1)),
}

// cornerShapeSides are the shorthands of two corners.
//
//nolint:gochecknoglobals // the shorthands' table
var cornerShapeSides = []string{
	shortCornerTopShape, shortCornerRightShape, shortCornerBottomShape, shortCornerLeftShape,
	shortCornerBlockStartShape, shortCornerBlockEndShape, shortCornerInlineStartShape, shortCornerInlineEndShape,
}

var _ = func() bool {
	for name, get := range cornerShapeLonghands {
		writes(name, cornerShapeText(get), always)
	}
	specifiedForm("corner-shape", cornerShapesSpecified("corner-shape", fourSidesText))
	writesShorthand("corner-shape", fourSidesText)
	for _, name := range cornerShapeSides {
		specifiedForm(name, cornerShapesSpecified(name, pairText))
		writesShorthand(name, pairText)
	}
	return true
}()

// cornerShape is a corner's shape: a keyword, or superellipse() of a
// number, infinity or -infinity.
func cornerShape(c Component) error {
	if c.Kind == Ident {
		if _, ok := cornerShapeKeywords[strings.ToLower(c.Text)]; ok {
			return nil
		}
		return errors.New("expected a corner shape")
	}
	if c.Kind != Function || !strings.EqualFold(c.Text, kwSuperellipse) {
		return errors.New("expected a corner shape")
	}
	args := items(c.Args)
	if len(args) != 1 {
		return errors.New("superellipse() takes one number")
	}
	return superellipseExponent(args[0])
}

// superellipseExponent is a number, a math function of numbers,
// infinity or -infinity.
func superellipseExponent(c Component) error {
	switch {
	case isWord(c, kwInfinity, "-"+kwInfinity):
		return nil
	case c.Kind == Number:
		return nil
	case c.Kind == Function:
		if d, err := parseDim(c); err == nil && d.IsNumber() {
			return nil
		}
	}
	return errors.New("expected a number, infinity or -infinity")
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

// cornerShapeText writes the corner get reads as computed:
// superellipse() of its exponent.
func cornerShapeText(get func(c *computed.Computed) *float32) func(s *computed.Computed) string {
	return func(s *computed.Computed) string {
		k := float64(*get(s))
		exponent := decimal(float32(k))
		switch {
		case math.IsInf(k, 1):
			exponent = kwInfinity
		case math.IsInf(k, -1):
			exponent = "-" + kwInfinity
		}
		return kwSuperellipse + "(" + exponent + ")"
	}
}

// cornerShapesSpecified is a corner-shape shorthand: its corners'
// shapes, as few as write writes them.
func cornerShapesSpecified(name string, write func(v []string) string) func(v []Component) string {
	return func(v []Component) string {
		if globalKeyword(v) != "" {
			return strings.ToLower(spelled(items(v)))
		}
		parts, ok := longhandsSpecified(name, v)
		if !ok {
			return spelled(items(v))
		}
		return write(parts)
	}
}

// readCornerShape reads a corner's shape: a keyword, or superellipse() of a
// number, a math function of numbers, infinity or -infinity; false for
// another word.
func readCornerShape(c Component) (values.CornerShape, bool) {
	if c.Kind == Ident {
		exponent, ok := cornerShapeKeywords[strings.ToLower(c.Text)]

		return values.CornerShape{Exponent: exponent, Plain: true}, ok
	}
	args := items(c.Args)
	if len(args) == 0 {
		return values.CornerShape{}, false
	}
	arg := args[0]
	switch {
	case isWord(arg, kwInfinity):
		return values.CornerShape{Exponent: float32(math.Inf(1)), Plain: true}, true
	case isWord(arg, "-"+kwInfinity):
		return values.CornerShape{Exponent: float32(math.Inf(-1)), Plain: true}, true
	}
	maths, ok := readNumber(arg)

	return values.CornerShape{Maths: maths}, ok
}
