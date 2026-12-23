package values

import (
	"fmt"
	"strconv"
)

// ColourKind is what a ColourValue is.
type ColourKind uint8

const (
	// PlainColour is a colour that needs nothing of the element.
	PlainColour ColourKind = iota
	// WrittenColour is a colour that waits for the element.
	WrittenColour
	// CurrentColour is currentcolor.
	CurrentColour
	// AutoColour is auto, of accent-color and caret-color.
	AutoColour
)

// ColourValue is a colour as a declaration says it, with nothing of the
// element: a colour as it is, a tree that waits for the element, currentcolor
// or auto. The zero value is transparent.
type ColourValue struct {
	kind  ColourKind
	plain Colour
	expr  Expr
}

// PlainOf is the colour c, which needs nothing of the element.
func PlainOf(c Colour) ColourValue {
	return ColourValue{kind: PlainColour, plain: c}
}

// WrittenAs is the colour e works out to on the element.
func WrittenAs(e Expr) ColourValue {
	return ColourValue{kind: WrittenColour, expr: e}
}

// CurrentColourValue is currentcolor.
func CurrentColourValue() ColourValue {
	return ColourValue{kind: CurrentColour}
}

// AutoColourValue is auto.
func AutoColourValue() ColourValue {
	return ColourValue{kind: AutoColour}
}

// Kind is what v is.
func (v ColourValue) Kind() ColourKind { return v.kind }

// Plain is the colour of a PlainColour.
func (v ColourValue) Plain() Colour { return v.plain }

// Expr is the tree of a WrittenColour, nil for the other kinds.
func (v ColourValue) Expr() Expr { return v.expr }

// ParseHex reads the digits of a hex colour, those after its #: three, four,
// six or eight.
func ParseHex(digits string) (Color, error) {
	// A digit alone stands for itself twice: f is ff, 17 times its value.
	var width, scale int
	switch len(digits) {
	case 3, 4:
		width, scale = 1, 17
	case 6, 8:
		width, scale = 2, 1
	default:
		return Color{}, fmt.Errorf("bad hex colour #%s", digits)
	}

	channels := [4]float64{3: 1}
	for i := range len(digits) / width {
		channel, err := strconv.ParseUint(digits[i*width:(i+1)*width], 16, 8)
		if err != nil {
			return Color{}, fmt.Errorf("bad hex colour #%s", digits)
		}
		channels[i] = float64(int(channel)*scale) / RGBScale
	}

	return Color{R: channels[0], G: channels[1], B: channels[2], A: channels[3]}, nil
}
