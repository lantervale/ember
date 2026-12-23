//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// An image's getComputedStyle text is written from its typed tree on the
// element, as Chrome writes it: a url() quoted, a gradient's angles in
// degrees with the defaults left out, its colours as they compute in the
// element's scheme, currentcolor the element's colour, a cross-fade()'s
// pictures and shares, an image()'s tag, address and colour.

const (
	kwAt   = "at"
	kwTo   = "to"
	kwFrom = "from"
)

// imageTextOf is s as getComputedStyle writes it.
func (x *ctx) imageTextOf(s specifiedImage) string {
	switch s.kind {
	case imgNone:
		return kwNone
	case imgAddress:
		return "url(" + cssQuoted(s.address) + ")"
	case imgColour:
		return x.colourTextOf(s.colour)
	case imgGradient:
		return x.gradientTextOf(s.gradient)
	case imgFade:
		return x.fadesTextOf(s.fades)
	case imgFunction:
		return x.imageFunctionTextOf(s.function)
	}

	return ""
}

// cssQuoted is text as a CSS string, its quotes and backslashes escaped.
func cssQuoted(text string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text)

	return `"` + escaped + `"`
}

// gradientTextOf is a gradient's text: its own words, the interpolation
// method with its default left out, then its stops and hints.
func (x *ctx) gradientTextOf(g *specifiedGradient) string {
	if g == nil {
		return ""
	}
	own := x.gradientWords(g)
	if method := g.method.text(g.legacy); method != "" {
		own = append(own, method)
	}

	args := make([]string, 0, len(g.stops)+1)
	if len(own) > 0 {
		args = append(args, strings.Join(own, " "))
	}
	for _, stop := range g.stops {
		args = append(args, x.stopTextOf(g.kind, stop))
	}

	return gradientNames[g.kind] + "(" + strings.Join(args, ", ") + ")"
}

// gradientNames are the gradient functions by kind.
//
//nolint:gochecknoglobals // a fixed table
var gradientNames = [...]string{
	computed.LinearGradient: fnLinearGradient,
	computed.ConicGradient:  fnConicGradient,
	computed.RadialGradient: fnRadialGradient,
}

// gradientWords are a gradient's own words before its stops: a linear
// one's angle or side, a conic one's from angle, a radial one's shape and
// size, then the centre; each left out where it is the default.
func (x *ctx) gradientWords(g *specifiedGradient) []string {
	var words []string
	switch g.kind {
	case computed.LinearGradient:
		words = x.linearDirection(g)
	case computed.ConicGradient:
		if g.angled {
			if from := x.gradientAngle(g); from != 0 {
				words = append(words, kwFrom+" "+degrees(float32(from)))
			}
		}
	case computed.RadialGradient:
		words = x.radialShape(g)
	}
	if g.at != nil {
		if at := x.centreText(*g.at); at != "" {
			words = append(words, kwAt+" "+at)
		}
	}

	return words
}

// linearDirection is a linear gradient's direction: its angle in degrees,
// or "to" its side or corner, the corner's horizontal word first; nothing
// for the default, to bottom.
func (x *ctx) linearDirection(g *specifiedGradient) []string {
	switch {
	case g.angled:
		deg := x.gradientAngle(g)
		if deg == 180 {
			return nil
		}
		return []string{degrees(float32(deg))}
	case !g.toward:
		return nil
	case g.corner != [2]int8{}:
		return []string{kwTo + " " + horizontalWord(g.corner[0]) + " " + verticalWord(g.corner[1])}
	}
	switch g.sideAngle {
	case 0:
		return []string{kwTo + " " + kwTop}
	case 90:
		return []string{kwTo + " " + kwRight}
	case 270:
		return []string{kwTo + " " + kwLeft}
	}

	return nil
}

func horizontalWord(side int8) string {
	if side < 0 {
		return kwLeft
	}

	return kwRight
}

func verticalWord(side int8) string {
	if side < 0 {
		return kwTop
	}

	return kwBottom
}

// gradientAngle is a gradient's written angle in degrees on the element, 0
// for a bare number.
func (x *ctx) gradientAngle(g *specifiedGradient) float64 {
	if g.angle == nil {
		return 0
	}

	return x.resolveAngle(*g.angle)
}

// radialShape is a radial gradient's shape and size: its explicit sizes
// alone, which say the shape; else circle where it is one and its size
// keyword but the default, farthest-corner.
func (x *ctx) radialShape(g *specifiedGradient) []string {
	if len(g.sizes) > 0 {
		sizes := make([]string, len(g.sizes))
		for i, size := range g.sizes {
			sizes[i] = lengthValue(x.resolveLength(size))
		}
		return []string{strings.Join(sizes, " ")}
	}

	var words []string
	if g.circle {
		words = append(words, kwCircle)
	}
	switch g.size {
	case computed.ClosestSide:
		words = append(words, kwClosestSide)
	case computed.ClosestCorner:
		words = append(words, kwClosestCorner)
	case computed.FarthestSide:
		words = append(words, kwFarthestSide)
	case computed.FarthestCorner:
	}

	return words
}

// centreText is a gradient's centre from the box's top-left, "" for the
// middle, the default.
func (x *ctx) centreText(at specifiedPosition) string {
	pos := x.resolvePosition(at)
	px := fromStart(pos.X, pos.FromRight)
	py := fromStart(pos.Y, pos.FromBottom)
	if isMiddle(px) && isMiddle(py) {
		return ""
	}

	return lengthValue(px) + " " + lengthValue(py)
}

func isMiddle(l computed.Length) bool {
	return l.IsPercent && l.Percent == 50 && l.Px == 0
}

// stopTextOf is a colour stop's text, its colour then its position, or a
// hint's position alone; a conic gradient's positions are angles in
// degrees or percentages of a turn.
func (x *ctx) stopTextOf(kind computed.GradientKind, stop specifiedStop) string {
	var position string
	switch {
	case !stop.placed:
	case kind == computed.ConicGradient:
		position = x.turnText(stop.turn)
	default:
		position = lengthValue(x.resolveLength(stop.at))
	}
	if stop.hint {
		return position
	}
	colour := x.colourTextOf(stop.colour)
	if position == "" {
		return colour
	}

	return colour + " " + position
}

// turnText is a conic gradient's position: a percentage as written, an
// angle in degrees.
func (x *ctx) turnText(d *Dim) string {
	if d == nil {
		return ""
	}
	if pct, isPct := d.ConstantPct(); isPct && d.Type() == typePercent {
		return decimal(float32(pct)) + "%"
	}

	return degrees(float32(x.resolveAngle(*d)))
}

// colourTextOf is a colour of an image as it computes on the element: a
// legacy syntax, rgb(), hsl(), hwb(), a name or a hex, in hexadecimal; a
// colour of another space in its own function; a mix in its space, or in
// color(srgb) when mixed in sRGB, hsl or hwb; a relative colour of a
// legacy syntax in color(srgb); currentcolor the element's colour.
func (x *ctx) colourTextOf(s specifiedColour) string {
	switch s.kind {
	case colourCurrent:
		return hexOf(sRGBOf(x.c.Color))
	case colourPlain:
		return imageColourText(s.plain, s.modern)
	case colourAuto:
		return ""
	case colourWritten:
	}
	if s.expr == nil {
		return ""
	}
	env := colourEnv{Cur: sRGBOf(x.c.Color), HasCur: true, Units: x, Dark: x.c.Dark}
	expr := sideOfScheme(s.expr, x.c.Dark)
	switch e := expr.(type) {
	case contrastExpr, currentExpr, systemExpr:
		return hexOf(e.Eval(env).SRGB())
	case mixExpr:
		return imageColourText(e.Eval(env), true)
	case functionExpr:
		return functionColourText(e, e.Eval(env))
	case plainExpr:
		// The side of a light-dark() that the scheme picked, read as it was
		// written there: a legacy syntax, as a rule.
		return imageColourText(e.C, false)
	}

	return imageColourText(expr.Eval(env), s.modern)
}

// functionColourText is a colour function worked out on the element: a
// legacy syntax in color(srgb), or in its own function where a channel is
// missing; another space in its own function.
func functionColourText(e functionExpr, c colour) string {
	if e.Space == spaceSRGB || e.Space == spaceHSL || e.Space == spaceHWB {
		return legacyComputedText(c)
	}

	return computedColourText(c)
}

// plainColourText is a colour that needs nothing of the element: a legacy
// syntax in hexadecimal, unless a channel is missing; another space in its
// own function.

// imageColourText is a colour worked out: one written in a legacy syntax
// in hexadecimal, unless a channel is missing; one written in a modern
// form, or of another space, in its own function, a mix in hsl or hwb in
// color(srgb).
func imageColourText(c colour, modern bool) string {
	legacy := c.Space == spaceSRGB || c.Space == spaceHSL || c.Space == spaceHWB
	missing := c.Missing[0] || c.Missing[1] || c.Missing[2] || c.Missing[3]
	if legacy && !missing && !modern {
		return hexOf(c.SRGB())
	}
	if c.Space == spaceHSL || c.Space == spaceHWB {
		c = c.To(spaceSRGB)
	}

	return computedColourText(c)
}

// hexOf is an sRGB colour in hexadecimal, its alpha when it is not 1.
func hexOf(c Color) string {
	return "#" + hexDigits(c)
}

// fadesTextOf is a cross-fade()'s text: each picture and, where written,
// its share, held to the whole.
func (x *ctx) fadesTextOf(fades []specifiedFade) string {
	parts := make([]string, 0, len(fades))
	for _, fade := range fades {
		text := x.imageTextOf(fade.picture)
		if fade.share != nil {
			share := fade.share.Absolute(x.units(fade.share)).Resolve(100)
			held := min(max(share, 0), 100)
			text += " " + decimal(float32(held)) + "%"
		}
		parts = append(parts, text)
	}

	return fnCrossFade + "(" + strings.Join(parts, ", ") + ")"
}

// imageFunctionTextOf is an image()'s text: its tag before its picture's
// address, resolved against the sheet's, then its colour.
func (x *ctx) imageFunctionTextOf(fn *specifiedImageFn) string {
	if fn == nil {
		return ""
	}
	parts := make([]string, 0, 2)
	if fn.hasSrc {
		picture := "url(" + cssQuoted(x.base.Resolve(fn.address)) + ")"
		if fn.tag != "" {
			picture = fn.tag + " " + picture
		}
		parts = append(parts, picture)
	}
	if fn.hasFill {
		parts = append(parts, x.colourTextOf(fn.colour))
	}

	return fnImage + "(" + strings.Join(parts, ", ") + ")"
}
