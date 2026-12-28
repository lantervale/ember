package values

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
)

// ImageKind is which kind of image an Image is.
type ImageKind uint8

const (
	ImageNone ImageKind = iota
	// ImageAddress is a url(), by its address as written.
	ImageAddress
	ImageGradient
	// ImageFade is a cross-fade().
	ImageFade
	// ImageFunction is image().
	ImageFunction
	// ImageColour is a colour where an image goes: a picture of a
	// cross-fade().
	ImageColour
	// ImageSet is an image-set().
	ImageSet
	// ImageFiltered is a filter().
	ImageFiltered
)

// Image is an image read with nothing of the element: none, a url() by
// its address as written, a gradient, a cross-fade(), an image(), an
// image-set(), a filter(), or, as a picture of a cross-fade(), a colour. The zero value is none. It is the
// type at the seam between the language and a picture given from Go, as
// ColourValue is for a colour.
type Image struct {
	Kind    ImageKind
	Address string
	// Modifiers are a url()'s request modifiers after its address, each as
	// the computed text writes it, cross-origin() before integrity() before
	// referrer-policy(), the rest as written.
	Modifiers []string
	// Request is those of Modifiers that shape the request.
	Request  computed.RequestModifiers
	Gradient *Gradient
	Fades    []Fade
	Function *ImageFn
	Choices  []ImageChoice
	Filtered *FilteredImage
	Colour   ColourValue
	// Dark is the image read in the dark scheme, where light-dark() or a
	// system colour makes it another; nil where the scheme changes nothing.
	Dark *Image
}

// Gradient is a gradient read with nothing of the element: its kind, its
// first part, its colour interpolation method and its stops.
type Gradient struct {
	Kind computed.GradientKind
	// Repeating says the function is a repeating-*-gradient().
	Repeating bool
	// Sizes are a radial gradient's explicit size, one length for a
	// circle or two for an ellipse, kept for the text; drawn as the
	// farthest corner.
	Sizes []Size
	// Angle is a linear gradient's angle or a conic one's from angle, set
	// when one is written; a number written there is 0.
	Angle  *Dim
	Angled bool
	// Toward is a linear gradient's "to" side or corner when one is
	// written: the corner, or the side's angle. To the bottom is the default,
	// and stands as none written.
	Toward    bool
	Corner    [2]int8
	SideAngle float32
	// Circle and Size are a radial gradient's shape and extent.
	Circle bool
	Size   computed.RadialSize
	// At is a conic or radial gradient's centre, nil for the middle.
	At     *Position
	Method *Interpolation
	Legacy bool
	Stops  []Stop
}

// Stop is a colour stop: its colour and, when placed, where it stands, a
// conic gradient's as the angle or percentage of a turn written; or a
// transition hint, a position alone between two stops, which the text
// keeps and the drawing leaves out.
type Stop struct {
	Colour ColourValue
	At     Size
	Turn   *Dim
	Placed bool
	Hint   bool
}

// Fade is one picture of a cross-fade(): the picture and its share of the
// whole, when one is written.
type Fade struct {
	Picture Image
	Share   *Dim
}

// ImageFn is image() read: its direction tag, its picture's address
// as written with its url()'s request modifiers, and its colour, each
// where it is.
type ImageFn struct {
	Tag       string
	Address   string
	Modifiers []string
	Request   computed.RequestModifiers
	Colour    ColourValue
	HasSrc    bool
	HasFill   bool
}

// ImageChoice is one picture of an image-set(): the picture, the
// resolution it is for, 1x where none is written, and the media type its
// type() names, Typed where it has one.
type ImageChoice struct {
	Picture    Image
	Resolution Dim
	Typed      bool
	Type       string
}

// Density is the choice's resolution worked out on the element el, in
// device pixels a CSS pixel: none under 0, NaN 0, an infinity the greatest
// number.
func (c ImageChoice) Density(el ElementUnits) float64 {
	dppx := el.Absolute(c.Resolution).Resolve(0)
	if math.IsNaN(dppx) {
		return 0
	}

	return min(max(dppx, 0), math.MaxFloat64)
}

// FilteredImage is filter() read: its picture and the filters it is shown
// through.
type FilteredImage struct {
	Picture Image
	Filters []Filter
}

// Interpolation is a gradient's colour interpolation method: its space,
// and for a polar one its hue method, "" when shorter.
type Interpolation struct {
	Space, Hue string
}

// Position is a position as declared: its two offsets, each from the left
// or the right, the top or the bottom.
type Position struct {
	X, Y          Size
	Right, Bottom bool
}
