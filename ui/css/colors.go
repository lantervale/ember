package css

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/values"
)

// spaceFunctions are the functions that write a space's colours, "" for
// color()'s spaces.
//
//nolint:gochecknoglobals // lookup table
var spaceFunctions = [...]string{
	values.Lab:   fnLab,
	values.LCH:   fnLCH,
	values.Oklab: fnOklab,
	values.Oklch: fnOklch,
	values.HSL:   fnHSL,
	values.HWB:   fnHWB,
}

//nolint:gochecknoglobals // the colour spaces by name
var (
	// predefinedSpaces are color()'s spaces by name, and the spaces color-mix()
	// interpolates in besides the functions' own.
	predefinedSpaces = map[string]values.Space{
		"srgb":              values.SRGB,
		"srgb-linear":       values.SRGBLinear,
		"display-p3":        values.DisplayP3,
		"display-p3-linear": values.DisplayP3Linear,
		"a98-rgb":           values.A98,
		"prophoto-rgb":      values.ProPhoto,
		"rec2020":           values.Rec2020,
		"xyz":               values.XYZD65,
		"xyz-d50":           values.XYZD50,
		"xyz-d65":           values.XYZD65,
	}
	functionSpaces = map[string]values.Space{
		fnRGB:   values.SRGB,
		fnRGBA:  values.SRGB,
		fnHSL:   values.HSL,
		fnHSLA:  values.HSL,
		fnHWB:   values.HWB,
		fnLab:   values.Lab,
		fnLCH:   values.LCH,
		fnOklab: values.Oklab,
		fnOklch: values.Oklch,
	}
)

const (
	fnColor = "color"
	fnRGB   = "rgb"
	fnLab   = "lab"
	fnLCH   = "lch"
	fnOklab = "oklab"
	fnOklch = "oklch"
)

// colourParser reads a colour within others: cur is what currentcolor
// stands for, nil where it is not known yet, and taken as black.
type colourParser struct {
	cur *Color
	// units works out a channel's math on the element, its font-relative
	// units known; nil where nothing is known yet, which leaves such a
	// channel 0 and the colour valid.
	units values.ElementUnits
}

// colorIn is parseColor with currentcolor standing for cur inside the
// colour functions, nil for black where it is not known yet.
func colorIn(c Component, cur *Color) (Color, error) {
	return colourIn(c, cur, nil)
}

// colourIn is colorIn with the element's units for a channel's math.
func colourIn(c Component, cur *Color, units values.ElementUnits) (Color, error) {
	col, err := colourParser{cur: cur, units: units}.read(c)
	if err != nil {
		return Color{}, err
	}
	return col.SRGB(), nil
}

// read reads c as a colour, worked out with what p knows of the element.
// A colour written plain, a name or a hex, is read as it is, with no tree
// to hold: the tree is for the functions.
func (p colourParser) read(c Component) (values.Colour, error) {
	if c.Kind != Function {
		return plainColourOf(c)
	}
	x, err := readColour(c, false)
	if err != nil {
		return values.Colour{}, err
	}

	env := values.Env{HasCur: p.cur != nil, Units: p.units}
	if p.cur != nil {
		env.Cur = *p.cur
	}

	return x.Eval(env), nil
}

// plainColourOf is c, a colour written plain, a name or a hex, in sRGB; a
// system colour in the light scheme.
func plainColourOf(c Component) (values.Colour, error) {
	s, err := plainColor(c)
	if err != nil {
		return values.Colour{}, err
	}

	return values.Colour{Ch: [3]float64{s.R, s.G, s.B}, Alpha: s.A}, nil
}

func containsComma(toks []Component) bool {
	for _, t := range toks {
		if t.Kind == Comma {
			return true
		}
	}
	return false
}

func commasBetweenItems(toks []Component) bool {
	for i, t := range toks {
		if (i%2 == 1) != (t.Kind == Comma) {
			return false
		}
	}
	return true
}

// mixMethod reads color-mix()'s interpolation method: in, a colour space
// and, for a polar one, a hue interpolation method.
func mixMethod(head []Component) (values.Space, int, error) {
	if len(head) < 2 || head[1].Kind != Ident {
		return 0, 0, fmt.Errorf("color-mix(): in takes a colour space")
	}
	name := strings.ToLower(head[1].Text)
	sp, ok := predefinedSpaces[name]
	if !ok {
		sp, ok = functionSpaces[name]
		if !ok || name == fnRGB || name == fnRGBA || name == "hsla" {
			return 0, 0, fmt.Errorf("color-mix(): unknown colour space %q", head[1].Text)
		}
	}
	if len(head) == 2 {
		return sp, 0, nil
	}
	probe := values.Colour{Space: sp}
	if len(head) != 4 || probe.Polar() < 0 || !isWord(head[3], "hue") || !isWord(head[2], values.HueMethodNames[:]...) {
		return 0, 0, fmt.Errorf("color-mix(): %q is no hue interpolation of %s", join(head), name)
	}
	method := 0
	for i, m := range values.HueMethodNames {
		if isWord(head[2], m) {
			method = i
		}
	}
	return sp, method, nil
}

func isPercentage(c Component) bool {
	if c.Kind == Percentage {
		return true
	}
	if c.Kind != Function {
		return false
	}
	d, err := dimOf(c)
	return err == nil && d.Type() == typePercent
}

// mixPercent reads a color-mix() percentage, 0% to 100%.
func mixPercent(c Component) (float64, error) {
	d, err := dimOf(c)
	if err != nil || d.Type() != typePercent {
		return 0, fmt.Errorf("expected a percentage, found %q", c.String())
	}
	v := d.Resolve(100)
	if c.Kind == Percentage && (v < 0 || v > 100) {
		return 0, fmt.Errorf("a percentage of color-mix() is 0%% to 100%%, found %q", c.String())
	}
	return min(max(v, 0), 100), nil
}

// computed writes c as its space's function does a computed colour: its
// channels as numbers, none where missing, its alpha only when it is not
// 1. A space of color() is written in color().
func computedColourText(c values.Colour) string {
	parts := make([]string, 0, 5)
	fn := spaceFunctions[c.Space]
	if fn == "" {
		fn = fnColor
		parts = append(parts, values.SpaceNames[c.Space])
	}
	for i, v := range c.Ch {
		parts = append(parts, computedChannel(v, c.Missing[i]))
	}
	switch {
	case c.Missing[3]:
		parts = append(parts, "/", kwNone)
	case c.Alpha < 1:
		parts = append(parts, "/", computedChannel(c.Alpha, false))
	}
	return fn + "(" + strings.Join(parts, " ") + ")"
}

// computedChannel writes v with at most six significant digits, none
// when missing, 0 for NaN, for -0 and for what float arithmetic leaves
// of a 0 (below a millionth), calc() of an infinity.
func computedChannel(v float64, missing bool) string {
	if missing {
		return kwNone
	}
	if math.IsInf(v, 0) {
		return "calc(" + calcNumber(v) + ")"
	}
	if math.IsNaN(v) || math.Abs(v) < 1e-6 {
		v = 0
	}
	return plainNumber(v)
}

// plainNumber writes v with at most six significant digits, never with
// an exponent, as Chrome writes a colour's channel.
func plainNumber(v float64) string {
	short := strconv.FormatFloat(v, 'g', 6, 64)
	if !strings.ContainsRune(short, 'e') {
		return short
	}
	rounded, _ := strconv.ParseFloat(short, 64)
	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

// legacyComputed writes a colour of rgb(), hsl() or hwb() as it computes:
// in color(srgb), keeping an rgb() channel or alpha left none, or in
// hsl() or hwb() when one of theirs is none, which sRGB cannot say.
func legacyComputedText(c values.Colour) string {
	missing := c.Missing[0] || c.Missing[1] || c.Missing[2] || c.Missing[3]
	if !missing || c.Space == values.SRGB {
		srgb := c.To(values.SRGB)
		return computedColourText(srgb)
	}
	return ownFunctionText(c)
}

// specifiedLegacy writes c, a colour of rgb(), hsl() or hwb(), as the
// CSSOM serializes it specified: in rgb() with its channels in 0-255,
// unless a channel or the alpha is none, which hsl() and hwb() say in
// their own function and rgb() in color(srgb).
func specifiedLegacy(c Component) (string, bool) {
	col, err := colourParser{}.read(c)
	if err != nil {
		return "", false
	}
	none := col.Missing[0] || col.Missing[1] || col.Missing[2] || col.Missing[3]
	switch {
	case !none:
		return rgbText(col.SRGB()), true
	case col.Space == values.SRGB:
		return computedColourText(col), true
	}
	return ownFunctionText(col), true
}

// ownFunction writes c in its legacy function, rgb(), hsl() or hwb(),
// none where a channel is missing.
func ownFunctionText(c values.Colour) string {
	fn := spaceFunctions[c.Space]
	if c.Space == values.SRGB {
		fn = fnRGB
	}
	parts := make([]string, 0, 5)
	for i, v := range c.Ch {
		parts = append(parts, legacyChannel(c.Space, i, v, c.Missing[i]))
	}
	switch {
	case c.Missing[3]:
		parts = append(parts, "/", kwNone)
	case c.Alpha < 1:
		parts = append(parts, "/", computedChannel(c.Alpha, false))
	}
	return fn + "(" + strings.Join(parts, " ") + ")"
}

// legacyChannel writes channel i of a legacy function: rgb()'s 0-255,
// hsl()'s and hwb()'s hue, then percentages.
func legacyChannel(sp values.Space, i int, v float64, missing bool) string {
	if missing {
		return kwNone
	}
	if sp == values.SRGB {
		return computedChannel(v*values.RGBScale, false)
	}
	if i == 0 {
		return computedChannel(v, false)
	}
	return computedChannel(v, false) + "%"
}
