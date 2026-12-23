package style

import "github.com/lantervale/ember/ui/internal/values"

// Dim is the maths of a value: a length, percentage, number, angle, time or
// flex value as a sum of parts and the math functions left on them, worked
// out on the element by Absolute and Resolve.
type Dim = values.Dim

// Units are what the relative units of a Dim stand for on an element, in
// points.
type Units = values.Units

// SRGB is a colour in sRGB, each channel 0 to 1, as the font palettes carry
// one. A property takes an AnyColor.
type SRGB = values.Color
