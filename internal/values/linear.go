package values

import "github.com/lantervale/ember/color"

// Linear is c as a colour of ember's: its sRGB channels decoded to linear
// light, its alpha kept.
func (c Colour) Linear() color.Color {
	encoded := c.SRGB()
	channels := [3]float32{float32(encoded.R), float32(encoded.G), float32(encoded.B)}

	out := color.FromSRGB(channels)
	out.A = float32(encoded.A)

	return out
}

// SRGBOf is c, a linear colour, as the sRGB colour the colour functions
// read currentcolor as.
func SRGBOf(c color.Color) Color {
	in := c.SRGB()

	return Color{R: float64(in[0]), G: float64(in[1]), B: float64(in[2]), A: float64(c.A)}
}
