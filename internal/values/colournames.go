package values

// HueMethodNames are the ways round the hue circle, by their constant: what
// color-mix() and a gradient's interpolation method write after "in".
//
//nolint:gochecknoglobals // lookup table
var HueMethodNames = [...]string{
	HueShorter:    "shorter",
	HueLonger:     "longer",
	HueIncreasing: "increasing",
	HueDecreasing: "decreasing",
}

// SpaceNames are color()'s spaces by their canonical names, "" for a space
// written by a function of its own.
//
//nolint:gochecknoglobals // lookup table
var SpaceNames = [...]string{
	SRGB:            "srgb",
	SRGBLinear:      "srgb-linear",
	DisplayP3:       "display-p3",
	DisplayP3Linear: "display-p3-linear",
	A98:             "a98-rgb",
	ProPhoto:        "prophoto-rgb",
	Rec2020:         "rec2020",
	XYZD50:          "xyz-d50",
	XYZD65:          "xyz-d65",
}
