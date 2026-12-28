//ember:token-free
package css

import (
	"math"
	"strings"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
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
func imageTextOf(el cascade.ImageElement, s values.Image) string {
	switch s.Kind {
	case values.ImageNone:
		return kwNone
	case values.ImageAddress:
		return modifiedURLText(s.Address, s.Modifiers)
	case values.ImageColour:
		return colourTextOf(el, s.Colour)
	case values.ImageGradient:
		return gradientTextOf(el, s.Gradient)
	case values.ImageFade:
		return fadesTextOf(el, s.Fades)
	case values.ImageFunction:
		return imageFunctionTextOf(el, s.Function)
	case values.ImageSet:
		return imageSetTextOf(el, s.Choices)
	case values.ImageFiltered:
		return filterImageTextOf(el, s.Filtered)
	}

	return ""
}

// cssQuoted is text as a CSS string: its quotes and backslashes escaped,
// a line break as the serialization writes one, a code point escape and a
// space.
func cssQuoted(text string) string {
	escaped := cssStringEscapes.Replace(text)

	return `"` + escaped + `"`
}

// cssStringEscapes are the characters a CSS string cannot hold raw, each
// as it is written inside the quotes.
//
//nolint:gochecknoglobals // a fixed table
var cssStringEscapes = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\a `, "\r", `\d `, "\f", `\c `)

// gradientTextOf is a gradient's text: its own words, the interpolation
// method with its default left out, then its stops and hints.
func gradientTextOf(el cascade.ImageElement, g *values.Gradient) string {
	if g == nil {
		return ""
	}
	own := gradientWords(el, g)
	if method := interpolationText(g.Method, g.Legacy); method != "" {
		own = append(own, method)
	}

	args := make([]string, 0, len(g.Stops)+1)
	if len(own) > 0 {
		args = append(args, strings.Join(own, " "))
	}
	for _, stop := range g.Stops {
		args = append(args, stopTextOf(el, g.Kind, stop))
	}

	return gradientName(g.Kind, g.Repeating) + "(" + strings.Join(args, ", ") + ")"
}

// gradientNames are the gradient functions by kind.
//
//nolint:gochecknoglobals // a fixed table
var gradientNames = [...]string{
	computed.LinearGradient: fnLinearGradient,
	computed.ConicGradient:  fnConicGradient,
	computed.RadialGradient: fnRadialGradient,
}

// gradientName is the function of a gradient of kind, repeating or not.
func gradientName(kind computed.GradientKind, repeating bool) string {
	name := gradientNames[kind]
	if repeating {
		return fnRepeating + name
	}

	return name
}

// gradientWords are a gradient's own words before its stops: a linear
// one's angle or side, a conic one's from angle, a radial one's shape and
// size, then the centre; each left out where it is the default.
func gradientWords(el cascade.ImageElement, g *values.Gradient) []string {
	var words []string
	switch g.Kind {
	case computed.LinearGradient:
		words = linearDirection(el, g)
	case computed.ConicGradient:
		if g.Angled {
			if from := gradientAngle(el, g); from != 0 {
				words = append(words, kwFrom+" "+degrees(float32(from)))
			}
		}
	case computed.RadialGradient:
		words = radialShape(el, g)
	}
	if g.At != nil {
		if at := centreText(el, *g.At); at != "" {
			words = append(words, kwAt+" "+at)
		}
	}

	return words
}

// linearDirection is a linear gradient's direction: its angle in degrees,
// or "to" its side or corner, the corner's horizontal word first; nothing
// for the default, to bottom.
func linearDirection(el cascade.ImageElement, g *values.Gradient) []string {
	switch {
	case g.Angled:
		deg := gradientAngle(el, g)
		if deg == 180 {
			return nil
		}
		return []string{degrees(float32(deg))}
	case !g.Toward:
		return nil
	case g.Corner != [2]int8{}:
		return []string{kwTo + " " + horizontalWord(g.Corner[0]) + " " + verticalWord(g.Corner[1])}
	}
	switch g.SideAngle {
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
func gradientAngle(el cascade.ImageElement, g *values.Gradient) float64 {
	if g.Angle == nil {
		return 0
	}

	return angleOf(el, *g.Angle)
}

// angleOf is an angle in degrees on the element, held finite.
func angleOf(el cascade.ImageElement, d Dim) float64 {
	return float64(computed.Finite(el.Absolute(d).Resolve(0), math.MaxFloat32))
}

// radialShape is a radial gradient's shape and size: its explicit sizes
// alone, which say the shape; else circle where it is one and its size
// keyword but the default, farthest-corner.
func radialShape(el cascade.ImageElement, g *values.Gradient) []string {
	if len(g.Sizes) > 0 {
		sizes := make([]string, len(g.Sizes))
		for i, size := range g.Sizes {
			sizes[i] = lengthValue(el.Length(size))
		}
		return []string{strings.Join(sizes, " ")}
	}

	var words []string
	if g.Circle {
		words = append(words, kwCircle)
	}
	switch g.Size {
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
func centreText(el cascade.ImageElement, at values.Position) string {
	px := el.Length(at.X).FromStart(at.Right)
	py := el.Length(at.Y).FromStart(at.Bottom)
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
func stopTextOf(el cascade.ImageElement, kind computed.GradientKind, stop values.Stop) string {
	var position string
	switch {
	case !stop.Placed:
	case kind == computed.ConicGradient:
		position = turnText(el, stop.Turn)
	default:
		position = lengthValue(el.Length(stop.At))
	}
	if stop.Hint {
		return position
	}
	colour := colourTextOf(el, stop.Colour)
	if position == "" {
		return colour
	}

	return colour + " " + position
}

// turnText is a conic gradient's position: a percentage as written, an
// angle in degrees.
func turnText(el cascade.ImageElement, d *Dim) string {
	if d == nil {
		return ""
	}
	if pct, isPct := d.ConstantPct(); isPct && d.Type() == typePercent {
		return decimal(float32(pct)) + "%"
	}

	return degrees(float32(angleOf(el, *d)))
}

// colourTextOf is a colour of an image as it computes on the element: a
// legacy syntax, rgb(), hsl(), hwb(), a name or a hex, in hexadecimal; a
// colour of another space in its own function; a mix in its space, or in
// color(srgb) when mixed in sRGB, hsl or hwb; a relative colour of a
// legacy syntax in color(srgb); currentcolor the element's colour.
func colourTextOf(el cascade.ImageElement, s values.ColourValue) string {
	switch s.Kind {
	case values.ColourCurrent:
		return hexOf(values.SRGBOf(el.CurrentColor()))
	case values.ColourPlain:
		return imageColourText(s.Plain, s.Modern)
	case values.ColourAuto:
		return ""
	case values.ColourWritten:
	}
	if s.Expr == nil {
		return ""
	}
	dark := el.Dark()
	env := values.Env{Cur: values.SRGBOf(el.CurrentColor()), HasCur: true, Units: el, Dark: dark}
	expr := values.SideOfScheme(s.Expr, dark)
	switch e := expr.(type) {
	case values.Contrast, values.Current, values.System:
		return hexOf(e.Eval(env).SRGB())
	case values.Mix:
		return imageColourText(e.Eval(env), true)
	case values.Function:
		return functionColourText(e, e.Eval(env))
	case values.Plain:
		// The side of a light-dark() that the scheme picked, read as it was
		// written there: a legacy syntax, as a rule.
		return imageColourText(e.C, false)
	}

	return imageColourText(expr.Eval(env), s.Modern)
}

// functionColourText is a colour function worked out on the element: a
// legacy syntax in color(srgb), or in its own function where a channel is
// missing; another space in its own function.
func functionColourText(e values.Function, c values.Colour) string {
	if e.Space == values.SRGB || e.Space == values.HSL || e.Space == values.HWB {
		return legacyComputedText(c)
	}

	return computedColourText(c)
}

// imageColourText is a colour worked out: one written in a legacy syntax
// in hexadecimal, unless a channel is missing; one written in a modern
// form, or of another space, in its own function, a mix in hsl or hwb in
// color(srgb).
func imageColourText(c values.Colour, modern bool) string {
	legacy := c.Space == values.SRGB || c.Space == values.HSL || c.Space == values.HWB
	missing := c.Missing[0] || c.Missing[1] || c.Missing[2] || c.Missing[3]
	if legacy && !missing && !modern {
		return hexOf(c.SRGB())
	}
	if c.Space == values.HSL || c.Space == values.HWB {
		c = c.To(values.SRGB)
	}

	return computedColourText(c)
}

// hexOf is an sRGB colour in hexadecimal, its alpha when it is not 1.
func hexOf(c Color) string {
	return "#" + hexDigits(c)
}

// fadesTextOf is a cross-fade()'s text: each picture and, where written,
// its share, held to the whole.
func fadesTextOf(el cascade.ImageElement, fades []values.Fade) string {
	parts := make([]string, 0, len(fades))
	for _, fade := range fades {
		text := imageTextOf(el, fade.Picture)
		if fade.Share != nil {
			share := el.Absolute(*fade.Share).Resolve(100)
			held := min(max(share, 0), 100)
			text += " " + decimal(float32(held)) + "%"
		}
		parts = append(parts, text)
	}

	return fnCrossFade + "(" + strings.Join(parts, ", ") + ")"
}

// imageFunctionTextOf is an image()'s text: its tag before its picture's
// address, resolved against the sheet's, then its colour.
func imageFunctionTextOf(el cascade.ImageElement, fn *values.ImageFn) string {
	if fn == nil {
		return ""
	}
	parts := make([]string, 0, 2)
	if fn.HasSrc {
		picture := modifiedURLText(el.Origin().Resolve(fn.Address), fn.Modifiers)
		if fn.Tag != "" {
			picture = fn.Tag + " " + picture
		}
		parts = append(parts, picture)
	}
	if fn.HasFill {
		parts = append(parts, colourTextOf(el, fn.Colour))
	}

	return fnImage + "(" + strings.Join(parts, ", ") + ")"
}

// imageSetTextOf is an image-set()'s text: each picture, its resolution in
// dppx, then its type() where it has one, whether or not that is read.
func imageSetTextOf(el cascade.ImageElement, choices []values.ImageChoice) string {
	parts := make([]string, len(choices))
	for i, choice := range choices {
		picture := imageTextOf(el, choice.Picture)
		density := cssNum(choice.Density(el)) + unitDppx
		parts[i] = picture + " " + density
		if choice.Typed {
			parts[i] += " " + mediaTypeText(choice.Type)
		}
	}

	return fnImageSet + "(" + strings.Join(parts, ", ") + ")"
}

// filterImageTextOf is a filter()'s text: its picture, then its filters as
// the filter property computes them.
func filterImageTextOf(el cascade.ImageElement, filtered *values.FilteredImage) string {
	if filtered == nil {
		return ""
	}
	picture := imageTextOf(el, filtered.Picture)
	filters := filtersText(el.Filters(filtered.Filters))

	return fnFilter + "(" + picture + ", " + filters + ")"
}

// mediaTypeText is type() of an image-set()'s picture.
func mediaTypeText(media string) string {
	return fnType + "(" + cssQuoted(media) + ")"
}
