//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/values"

// specifiedColour is a colour longhand's specified value, values' own
// (decision 0299): the language reads it out of the tokens, a style given
// from Go holds one, and the colour family resolves it on the element.
type (
	specifiedColour = values.ColourValue
	colourKind      = values.ColourKind
)

const (
	colourPlain   = values.ColourPlain
	colourWritten = values.ColourWritten
	colourCurrent = values.ColourCurrent
	colourAuto    = values.ColourAuto
)
