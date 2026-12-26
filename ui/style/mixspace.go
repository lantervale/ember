package style

import "github.com/lantervale/ember/internal/values"

// MixSpace is the colour space a gradient mixes its colours in, named after In:
// sRGB for colours all written the older way (a name, a hex, RGB, RGBA), Oklab
// otherwise, where none is named.
type MixSpace string

// The colour spaces a gradient mixes in.
const (
	MixSRGB        MixSpace = "srgb"
	MixSRGBLinear  MixSpace = "srgb-linear"
	MixDisplayP3   MixSpace = "display-p3"
	MixA98RGB      MixSpace = "a98-rgb"
	MixProPhotoRGB MixSpace = "prophoto-rgb"
	MixRec2020     MixSpace = "rec2020"
	MixLab         MixSpace = "lab"
	MixOklab       MixSpace = "oklab"
	MixXYZ         MixSpace = "xyz"
	MixXYZD50      MixSpace = "xyz-d50"
	MixXYZD65      MixSpace = "xyz-d65"
	MixHSL         MixSpace = "hsl"
	MixHWB         MixSpace = "hwb"
	MixLCH         MixSpace = "lch"
	MixOklch       MixSpace = "oklch"
)

// HueWay is the way round the hue circle two colours mix by in a polar space
// (MixHSL, MixHWB, MixLCH, MixOklch), named after the space in InHue.
type HueWay int

// The ways round the hue circle.
const (
	HueShorter    HueWay = values.HueShorter
	HueLonger     HueWay = values.HueLonger
	HueIncreasing HueWay = values.HueIncreasing
	HueDecreasing HueWay = values.HueDecreasing
)

// mixIn is the interpolation method of space, round the hue circle by hue where
// one is named.
func mixIn(space MixSpace, hue *HueWay) *values.Interpolation {
	method := values.Interpolation{Space: string(space)}
	if hue != nil {
		method.Hue = values.HueMethodNames[*hue]
	}

	return &method
}

// centre is a gradient's centre x along the width and y along the height of the
// box, as CSS's "at" places it.
func centre(x, y AxisPlace) *values.Position {
	return &values.Position{
		X:      x.Offset,
		Right:  x.FromEnd,
		Y:      y.Offset,
		Bottom: y.FromEnd,
	}
}
