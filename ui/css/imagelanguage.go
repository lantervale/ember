//ember:token-free
package css

import (
	"github.com/lantervale/ember/color"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// imageText is the text getComputedStyle writes an image by, from its tree with
// the element's answers, its units, its scheme and its colour, which the engine
// stores beside the image it works out: the one place where a longhand's engine
// half calls the language (the ruling on ember#867; written on demand after the
// cut, ember#1058).
type imageText func(el imageElement, s specifiedImage) string

// imageElement is what the writer of an image's text asks of the element: its
// units for a length or an angle, its colour for currentcolor, its scheme and
// its sheet's origin for a relative address. The ctx of the element is one.
type imageElement interface {
	values.ElementUnits
	// Length is a specified length worked out on the element.
	Length(s values.Size) computed.Length
	// CurrentColor is the element's colour.
	CurrentColor() color.Color
	// Dark says whether the element draws in the dark scheme.
	Dark() bool
	// Origin is where the sheet of the declaration being applied came from.
	Origin() *rules.Origin
}
