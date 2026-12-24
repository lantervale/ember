package values

// SpaceOklab is the space a gradient mixes in where its author names none.
const SpaceOklab = "oklab"

//nolint:gochecknoglobals // the colour spaces by name
var (
	// PredefinedSpaces are color()'s spaces by name, and the spaces color-mix()
	// interpolates in besides the functions' own.
	PredefinedSpaces = map[string]Space{
		"srgb":              SRGB,
		"srgb-linear":       SRGBLinear,
		"display-p3":        DisplayP3,
		"display-p3-linear": DisplayP3Linear,
		"a98-rgb":           A98,
		"prophoto-rgb":      ProPhoto,
		"rec2020":           Rec2020,
		"xyz":               XYZD65,
		"xyz-d50":           XYZD50,
		"xyz-d65":           XYZD65,
	}
	// FunctionSpaces are the spaces of the colour functions, by the function's
	// name.
	FunctionSpaces = map[string]Space{
		"rgb":      SRGB,
		"rgba":     SRGB,
		"hsl":      HSL,
		"hsla":     HSL,
		"hwb":      HWB,
		"lab":      Lab,
		"lch":      LCH,
		SpaceOklab: Oklab,
		"oklch":    Oklch,
	}
)
