package values

import "github.com/lantervale/ember/ui/internal/computed"

// Filter is one function of filter or backdrop-filter as declared: its kind,
// and its argument in the shape its kind takes, a length for blur, an angle
// for hue-rotate, a number for the rest, a shadow for drop-shadow, a
// reference for url().
type Filter struct {
	Kind   computed.FilterKind
	Given  bool
	Length Size
	Amount Dim
	Shadow Shadow
	Ref    string
}

// Shadow is one shadow of text-shadow or box-shadow as declared: its two to
// four lengths in the order written, its colour, currentcolor when none is
// written, and inset.
type Shadow struct {
	Lengths []Size
	Colour  ColourValue
	Inset   bool
}

// ImageSlice is border-image-slice read: its slices side by side and whether
// the middle is drawn too.
type ImageSlice struct {
	Sides computed.Sides[computed.ImageSlice]
	Fill  bool
}
