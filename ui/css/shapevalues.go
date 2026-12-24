//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/values"

// The specified values of the shape and offset longhands, values' own
// (decision 0299): the language reads them out of the tokens, the element
// resolves them (resolveshape.go).
type (
	specifiedShape          = values.Shape
	specifiedRadius         = values.Radius
	specifiedCommand        = values.Command
	specifiedControl        = values.Control
	specifiedBorderShape    = values.BorderShape
	specifiedViewBox        = values.ViewBox
	specifiedClipRect       = values.ClipRect
	specifiedOffsetPath     = values.OffsetPath
	specifiedRay            = values.Ray
	specifiedOffsetPlace    = values.OffsetPlace
	specifiedOffsetRotation = values.OffsetRotation
)
