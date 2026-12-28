package cascade

import (
	"github.com/lantervale/ember/color"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// The text of an image, as getComputedStyle writes it, is the language's to
// write from the image's tree and the element's answers; the engine stores it
// beside the image it works out. The language plugs its writer in
// (imageWriterPlug); a program without the language stores no text
// (decision 0301).

// imageWriter writes an image's text on an element.
type imageWriter interface {
	Text(el ImageElement, s values.Image) string
}

//nolint:gochecknoglobals // the language plugs itself in once, as the program starts
var ImageWriterPlug imageWriter = noImageWriter{}

// noImageWriter is a program without the language: it writes nothing.
type noImageWriter struct{}

func (noImageWriter) Text(ImageElement, values.Image) string { return "" }

// imageText is how the families take the writer: a function, read from the
// plug when an image is computed, never as the table is built.
type imageText func(el ImageElement, s values.Image) string

// writtenImage is s's text by the writer plugged in now.
func writtenImage(el ImageElement, s values.Image) string {
	return ImageWriterPlug.Text(el, s)
}

// ImageElement is what the writer of an image's text asks of the element: its
// units for a length or an angle, its colour for currentcolor, its scheme and
// its sheet's origin for a relative address. The ctx of the element is one.
type ImageElement interface {
	values.ElementUnits
	// Length is a specified length worked out on the element.
	Length(s values.Size) computed.Length
	// Filters are filter functions worked out on the element.
	Filters(list []values.Filter) []computed.Filter
	// CurrentColor is the element's colour.
	CurrentColor() color.Color
	// Dark says whether the element draws in the dark scheme.
	Dark() bool
	// Origin is where the sheet of the declaration being applied came from.
	Origin() *rules.Origin
}
