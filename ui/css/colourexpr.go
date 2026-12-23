//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/values"

// The colour tree is values' (decision 0299): a colour as specified, read
// once from what is written and worked out on the element by Eval. The
// language names its nodes as it did and builds them in colourread.go.
type (
	colourExpr    = values.Expr
	colourEnv     = values.Env
	elementUnits  = values.ElementUnits
	unitsFunc     = values.UnitsFunc
	plainExpr     = values.Plain
	currentExpr   = values.Current
	systemExpr    = values.System
	lightDarkExpr = values.LightDark
	channelExpr   = values.Channel
	functionExpr  = values.Function
	alphaExpr     = values.WithAlpha
	mixExpr       = values.Mix
	contrastExpr  = values.Contrast
	layersExpr    = values.Layers
)

const (
	channelNumber    = values.ChannelNumber
	channelNone      = values.ChannelNone
	channelNamed     = values.ChannelNamed
	channelMath      = values.ChannelMath
	channelMathPct   = values.ChannelMathPct
	channelMathAngle = values.ChannelMathAngle
)
