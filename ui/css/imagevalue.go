//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/values"

// specifiedImage is an image's specified value, values' own (decision
// 0299), with its gradient, stops, fades, image() and the interpolation
// method and position they hold: the language reads it out of the tokens,
// a style given from Go holds one, and the image families resolve it on
// the element.
type (
	specifiedImage    = values.Image
	specifiedGradient = values.Gradient
	specifiedStop     = values.Stop
	specifiedFade     = values.Fade
	specifiedImageFn  = values.ImageFn
	interpolation     = values.Interpolation
	specifiedPosition = values.Position
)

const (
	imgNone     = values.ImageNone
	imgAddress  = values.ImageAddress
	imgGradient = values.ImageGradient
	imgFade     = values.ImageFade
	imgFunction = values.ImageFunction
	imgColour   = values.ImageColour
)
