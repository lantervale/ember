//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// The keywords and functions the computation reads
// outside its tables.
const (
	kwAnd           = "and"
	kwNone          = computed.WordNone
	kwUnset         = "unset"
	kwCurrentColor  = computed.WordCurrentColor
	kwFlex          = "flex"
	kwContainer     = "container"
	kwLeft          = computed.WordLeft
	kwRight         = computed.WordRight
	kwTop           = computed.WordTop
	kwBottom        = computed.WordBottom
	kwCenter        = "center"
	kwInset         = "inset"
	kwRect          = "rect"
	kwStart         = "start"
	kwEnd           = "end"
	kwAll           = computed.WordAll
	kwBoth          = computed.WordBoth
	kwBorder        = "border"
	kwHidden        = "hidden"
	kwSolid         = "solid"
	kwMedium        = "medium"
	kwThin          = "thin"
	kwThick         = "thick"
	kwMinContent    = "min-content"
	kwMaxContent    = "max-content"
	kwFitContent    = "fit-content"
	kwStretch       = "stretch"
	kwJustify       = "justify"
	kwContent       = "content"
	kwContents      = "contents"
	kwAuto          = computed.WordAuto
	kwMiddle        = "middle"
	kwInherit       = "inherit"
	kwInitial       = "initial"
	atSupports      = "supports"
	fnStyle         = "style"
	unitDeg         = "deg"
	nameResolution  = "resolution"
	kwRevert        = "revert"
	kwRevertLayer   = "revert-layer"
	kwRevertRule    = "revert-rule"
	kwBaseline      = "baseline"
	kwRepeat        = "repeat"
	kwSubgrid       = "subgrid"
	kwInfinite      = "infinite"
	kwRow           = "row"
	kwSpaceBetween  = "space-between"
	kwSpaceAround   = "space-around"
	kwSpaceEvenly   = "space-evenly"
	kwColumn        = "column"
	kwRunning       = "running"
	kwEase          = "ease"
	kwLinear        = "linear"
	kwEaseIn        = "ease-in"
	kwEaseOut       = "ease-out"
	kwEaseInOut     = "ease-in-out"
	kwStepStart     = "step-start"
	kwStepEnd       = "step-end"
	kwJumpStart     = "jump-start"
	kwJumpEnd       = "jump-end"
	kwJumpNone      = "jump-none"
	kwJumpBoth      = "jump-both"
	fnCubicBezier   = "cubic-bezier"
	fnSteps         = "steps"
	kwPaused        = "paused"
	kwNormal        = computed.WordNormal
	zeroPx          = "0px"
	kwAllowDiscrete = "allow-discrete"
	kwCircle        = computed.WordCircle
	kwEllipse       = "ellipse"
	kwDisc          = "disc"
	kwSquare        = "square"
	kwDecimal       = computed.WordDecimal
	kwFixed         = "fixed"
	kwKey           = "key"
	kwMarker        = computed.WordMarker
	kwBefore        = "before"
	kwAfter         = "after"
	kwFirstLine     = "first-line"
	kwFirstLetter   = "first-letter"
	kwInlineBlock   = "inline-block"
	kwBackdrop      = computed.WordBackdrop
	kwScroll        = computed.WordScroll
	kwCollapse      = computed.WordCollapse
	kwStatic        = "static"
	kwSelection     = "selection"
	kwBorderBox     = "border-box"
	kwContentBox    = "content-box"
	kwPaddingBox    = "padding-box"

	unitRem  = "rem"
	nameVmin = "vmin"
	nameVmax = "vmax"
	fnCalc   = "calc"
	fnRGBA   = "rgba"
	fnHSL    = "hsl"
	fnHSLA   = "hsla"
	fnHWB    = "hwb"

	fnTranslate   = values.TransformTranslate
	fnTranslateX  = values.TransformTranslateX
	fnTranslateY  = values.TransformTranslateY
	fnScale       = values.TransformScale
	fnScaleX      = values.TransformScaleX
	fnScaleY      = values.TransformScaleY
	fnRotate      = values.TransformRotate
	fnSkew        = values.TransformSkew
	fnSkewX       = values.TransformSkewX
	fnSkewY       = values.TransformSkewY
	fnMatrix      = values.TransformMatrix
	fnTranslateZ  = values.TransformTranslateZ
	fnTranslate3D = values.TransformTranslate3D
	fnScaleZ      = values.TransformScaleZ
	fnScale3D     = values.TransformScale3D
	fnRotateX     = values.TransformRotateX
	fnRotateY     = values.TransformRotateY
	fnRotateZ     = values.TransformRotateZ
	fnRotate3D    = values.TransformRotate3D
	fnPerspective = values.TransformPerspective
	fnMatrix3D    = values.TransformMatrix3D

	kwNumber    = "number"
	atKeyframes = "keyframes"
	atMedia     = "media"
	atNamespace = "namespace"
	atLayer     = "layer"
	kwScope     = "scope"

	classAnyLink = "any-link"
)

// anonymous begins the name a layer without one goes by.
const anonymous = rules.AnonymousLayer

// Display words the inspector writes back blockified (blockifiedWords).
const (
	kwInlineFlex      = "inline-flex"
	kwInlineGrid      = "inline-grid"
	kwRubyText        = "ruby-text"
	kwInlineTable     = "inline-table"
	kwWebkitBox       = "-webkit-box"
	kwWebkitInlineBox = "-webkit-inline-box"
)
