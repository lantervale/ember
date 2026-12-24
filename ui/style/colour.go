package style

import (
	"math"
	"strings"

	"github.com/lantervale/ember/internal/values"
)

// AnyColor is what a property such as Color takes: a colour as it is, or one that
// waits for the element, such as CurrentColor. RGB, RGBA and Hex make one; the zero
// value is Transparent.
type AnyColor = values.ColourValue

// The colours with a name.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// CurrentColor is the colour of the element's text; for Color itself, its
	// parent's.
	CurrentColor = AnyColor{Kind: values.ColourCurrent}
	// Transparent lets what is behind show through.
	Transparent = AnyColor{}
)

// RGB is an opaque colour by its red, green and blue in sRGB, each 0 to 255.
func RGB(red, green, blue uint8) AnyColor {
	return RGBA(red, green, blue, 1)
}

// RGBA is RGB with its alpha, from 0, clear, to 1, opaque; beyond either it is
// held to it, and an alpha that is no number is 0.
func RGBA(red, green, blue uint8, alpha float64) AnyColor {
	if math.IsNaN(alpha) {
		alpha = 0
	}

	return inSRGB(SRGB{
		R: float64(red) / values.RGBScale,
		G: float64(green) / values.RGBScale,
		B: float64(blue) / values.RGBScale,
		A: min(max(alpha, 0), 1),
	})
}

// Hex is a colour in "#rgb", "#rgba", "#rrggbb" or "#rrggbbaa", for constants in
// code: it panics on a string that is no hex colour.
func Hex(text string) AnyColor {
	digits, marked := strings.CutPrefix(text, "#")
	if !marked {
		panic("style: " + text + " is no hex colour: it starts with #")
	}
	read, err := values.ParseHex(digits)
	if err != nil {
		panic("style: " + err.Error())
	}

	return inSRGB(read)
}

func inSRGB(c SRGB) AnyColor {
	return AnyColor{
		Kind: values.ColourPlain,
		Plain: values.Colour{
			Ch:    [3]float64{c.R, c.G, c.B},
			Alpha: c.A,
		},
	}
}

// ColorValue is what a property that takes a colour is given: the colour, a keyword
// of the cascade, or a late value.
type ColorValue interface {
	AnyColor | Keyword | *Late[AnyColor]
}

// Color is the colour of an element's text, which what it holds inherits.
func Color[V ColorValue](value V) Declaration {
	return declare[AnyColor]("color", value)
}

// BackgroundColor is the colour behind an element, under its background images.
func BackgroundColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("background-color", value)
}

// AccentColor is the colour a control marks its state with: a check, the part done
// of a slider or of a progress bar. Initial leaves it to the control.
func AccentColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("accent-color", value)
}
