//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/values"

// The specified values of the families that place, paint, write and move an
// element, values' own (decision 0299): the language reads them out of the
// tokens, the element resolves them.
type (
	specifiedLayerSize     = values.LayerSize
	specifiedAxisPosition  = values.AxisPosition
	areaAxis               = values.AreaAxis
	areaWord               = values.AreaWord
	specifiedArea          = values.Area
	specifiedTry           = values.Try
	specifiedContentPart   = values.ContentPart
	specifiedContent       = values.Content
	specifiedCounter       = values.Counter
	specifiedFilter        = values.Filter
	specifiedShadow        = values.Shadow
	specifiedImageSlice    = values.ImageSlice
	specifiedFontStyle     = values.FontStyle
	specifiedIndent        = values.Indent
	specifiedVertical      = values.Vertical
	specifiedAnimationName = values.AnimationName
	specifiedTransitions   = values.Transitions
	specifiedAnimations    = values.Animations
	specifiedTrack         = values.Track
	specifiedTrackRepeat   = values.TrackRepeat
	specifiedTemplate      = values.Template
	specifiedImageWidth    = values.ImageWidth
	specifiedTransformOp   = values.TransformOp
	specifiedTranslation   = values.Translation
	specifiedRotation      = values.Rotation
	specifiedScaling       = values.Scaling
)

const (
	anyAxis    = values.AreaAnyAxis
	xAxis      = values.AreaXAxis
	yAxis      = values.AreaYAxis
	inlineArea = values.AreaInlineAxis
	blockArea  = values.AreaBlockAxis

	contentSaid      = values.ContentSaid
	contentAttribute = values.ContentAttribute
	contentPicture   = values.ContentPicture
)
