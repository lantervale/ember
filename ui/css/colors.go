package css

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// space is a colour space a colour function writes its channels in.
type space uint8

const (
	spaceSRGB space = iota
	spaceSRGBLinear
	spaceDisplayP3
	spaceDisplayP3Linear
	spaceA98
	spaceProPhoto
	spaceRec2020
	spaceXYZD50
	spaceXYZD65
	spaceLab
	spaceLCH
	spaceOklab
	spaceOklch
	spaceHSL
	spaceHWB
)

// spaceInfo is how a space's channels read: each one's name in a
// relative colour, what 100% stands for (0 for a hue), and its kind, as
// color-mix() carries a missing channel to the analogous one of another
// space.
type spaceInfo struct {
	names [3]string
	pct   [3]float64
	kind  [3]channelKind
	// fn is the function that writes it, "" for color()'s spaces.
	fn string
}

type channelKind uint8

const (
	chanRed channelKind = iota + 1
	chanGreen
	chanBlue
	chanLightness
	chanColorfulness
	chanHue
	chanOpposingA
	chanOpposingB
)

//nolint:gochecknoglobals // the colour spaces' table
var (
	rgbInfo = spaceInfo{names: [3]string{"r", "g", "b"}, pct: [3]float64{1, 1, 1},
		kind: [3]channelKind{chanRed, chanGreen, chanBlue}}
	xyzInfo = spaceInfo{names: [3]string{"x", "y", "z"}, pct: [3]float64{1, 1, 1},
		kind: [3]channelKind{chanRed, chanGreen, chanBlue}}
	spaces = [...]spaceInfo{
		spaceSRGB: rgbInfo, spaceSRGBLinear: rgbInfo, spaceDisplayP3: rgbInfo, spaceDisplayP3Linear: rgbInfo,
		spaceA98:      rgbInfo,
		spaceProPhoto: rgbInfo, spaceRec2020: rgbInfo, spaceXYZD50: xyzInfo, spaceXYZD65: xyzInfo,
		spaceLab: {names: [3]string{"l", "a", "b"}, pct: [3]float64{100, 125, 125}, fn: fnLab,
			kind: [3]channelKind{chanLightness, chanOpposingA, chanOpposingB}},
		spaceLCH: {names: [3]string{"l", "c", "h"}, pct: [3]float64{100, 150, 0}, fn: fnLCH,
			kind: [3]channelKind{chanLightness, chanColorfulness, chanHue}},
		spaceOklab: {names: [3]string{"l", "a", "b"}, pct: [3]float64{1, 0.4, 0.4}, fn: fnOklab,
			kind: [3]channelKind{chanLightness, chanOpposingA, chanOpposingB}},
		spaceOklch: {names: [3]string{"l", "c", "h"}, pct: [3]float64{1, 0.4, 0}, fn: fnOklch,
			kind: [3]channelKind{chanLightness, chanColorfulness, chanHue}},
		spaceHSL: {names: [3]string{"h", "s", "l"}, pct: [3]float64{0, 100, 100}, fn: fnHSL,
			kind: [3]channelKind{chanHue, chanColorfulness, chanLightness}},
		spaceHWB: {names: [3]string{"h", "w", "b"}, pct: [3]float64{0, 100, 100}, fn: fnHWB,
			kind: [3]channelKind{chanHue, 0, 0}},
	}
	// predefinedSpaces are color()'s spaces by name, and the spaces color-mix()
	// interpolates in besides the functions' own.
	predefinedSpaces = map[string]space{
		"srgb": spaceSRGB, "srgb-linear": spaceSRGBLinear, "display-p3": spaceDisplayP3,
		"display-p3-linear": spaceDisplayP3Linear,
		"a98-rgb":           spaceA98,
		"prophoto-rgb":      spaceProPhoto, "rec2020": spaceRec2020, "xyz": spaceXYZD65, "xyz-d50": spaceXYZD50,
		"xyz-d65": spaceXYZD65,
	}
	functionSpaces = map[string]space{
		fnRGB: spaceSRGB, fnRGBA: spaceSRGB, fnHSL: spaceHSL, fnHSLA: spaceHSL, fnHWB: spaceHWB, fnLab: spaceLab,
		fnLCH: spaceLCH, fnOklab: spaceOklab, fnOklch: spaceOklch,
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

// rgb() and rgba() write their channels from 0 to 255, where color()'s
// sRGB is 0 to 1.
const rgbScale = 255

// colour is a colour in a space: its channels, alpha, and the components
// written none, missing to color-mix().
type colour struct {
	sp      space
	ch      [3]float64
	alpha   float64
	missing [4]bool
}

func (c colour) polar() int {
	switch c.sp {
	case spaceLCH, spaceOklch:
		return 2
	case spaceHSL, spaceHWB:
		return 0
	case spaceSRGB, spaceSRGBLinear, spaceDisplayP3, spaceDisplayP3Linear, spaceA98, spaceProPhoto, spaceRec2020,
		spaceXYZD50, spaceXYZD65,
		spaceLab, spaceOklab:
	}
	return -1
}

// colourParser reads a colour within others: cur is what currentcolor
// stands for, nil where it is not known yet, and taken as black.
type colourParser struct {
	cur *Color
	// resolve works out a channel's math on the element, its font-relative
	// units known; nil where nothing is known yet, which leaves such a
	// channel 0 and the colour valid.
	resolve func(Dim) Dim
}

// colorIn is parseColor with currentcolor standing for cur inside the
// colour functions, nil for black where it is not known yet.
func colorIn(c Component, cur *Color) (Color, error) {
	return colourIn(c, cur, nil)
}

// colourIn is colorIn with the element's resolve for a channel's math.
func colourIn(c Component, cur *Color, resolve func(Dim) Dim) (Color, error) {
	col, err := colourParser{cur: cur, resolve: resolve}.read(c, false)
	if err != nil {
		return Color{}, err
	}
	return col.sRGB(), nil
}

// read reads c as a colour, currentcolor among them when inner.
func (p colourParser) read(c Component, inner bool) (colour, error) {
	if inner && isWord(c, kwCurrentColor) {
		if p.cur == nil {
			return colour{alpha: 1}, nil
		}
		return colour{ch: [3]float64{p.cur.R, p.cur.G, p.cur.B}, alpha: p.cur.A}, nil
	}
	if c.Kind == Function {
		name := strings.ToLower(c.Text)
		if sp, ok := functionSpaces[name]; ok {
			return p.function(name, sp, c.Args)
		}
		switch name {
		case fnColor:
			return p.colorFunction(c.Args)
		case "color-mix":
			return p.mix(c.Args)
		case fnContrastColor:
			return p.contrast(c.Args)
		case kwAlpha:
			return p.alphaFunction(c.Args)
		case fnColorLayers:
			return p.layers(c.Args)
		case "light-dark":
			light, dark, ok := lightDark(c.Args)
			if !ok {
				return colour{}, fmt.Errorf("light-dark() takes two colours, separated by a comma")
			}
			if _, err := p.read(dark, true); err != nil {
				return colour{}, fmt.Errorf("light-dark(): %w", err)
			}
			col, err := p.read(light, true)
			if err != nil {
				return colour{}, fmt.Errorf("light-dark(): %w", err)
			}
			return col, nil
		}
	}
	s, err := plainColor(c)
	if err != nil {
		return colour{}, err
	}
	return colour{ch: [3]float64{s.R, s.G, s.B}, alpha: s.A}, nil
}

// function reads name(), a function of space sp: its channels in the
// modern form, rgb() and hsl() in the legacy one too, or relative to an
// origin colour after from.
func (p colourParser) function(name string, sp space, args []Component) (colour, error) {
	toks := items(args)
	if len(toks) > 0 && isWord(toks[0], "from") {
		if len(toks) < 2 {
			return colour{}, fmt.Errorf("%s(): from needs a colour", name)
		}
		origin, err := p.read(toks[1], true)
		if err != nil {
			return colour{}, fmt.Errorf("%s(): %w", name, err)
		}
		col, err := p.channels(sp, channelScale(sp), toks[2:], &origin)
		if err != nil {
			return colour{}, fmt.Errorf("%s(): %w", name, err)
		}
		return col, nil
	}
	var col colour
	var err error
	if (sp == spaceSRGB || sp == spaceHSL) && containsComma(toks) {
		col, err = p.legacy(sp, toks)
	} else {
		col, err = p.channels(sp, channelScale(sp), toks, nil)
	}
	if err != nil {
		return colour{}, fmt.Errorf("%s(): %w", name, err)
	}
	return col, nil
}

func containsComma(toks []Component) bool {
	for _, t := range toks {
		if t.Kind == Comma {
			return true
		}
	}
	return false
}

// colorFunction reads color(): a predefinedSpaces space and its channels,
// relative to an origin colour after from or not.
func (p colourParser) colorFunction(args []Component) (colour, error) {
	toks := items(args)
	var origin *colour
	if len(toks) > 0 && isWord(toks[0], "from") {
		if len(toks) < 2 {
			return colour{}, fmt.Errorf("color(): from needs a colour")
		}
		o, err := p.read(toks[1], true)
		if err != nil {
			return colour{}, fmt.Errorf("color(): %w", err)
		}
		origin, toks = &o, toks[2:]
	}
	if len(toks) == 0 || toks[0].Kind != Ident {
		return colour{}, fmt.Errorf("color() takes a colour space first")
	}
	sp, ok := predefinedSpaces[strings.ToLower(toks[0].Text)]
	if !ok {
		return colour{}, fmt.Errorf("color(): unknown colour space %q", toks[0].Text)
	}
	col, err := p.channels(sp, 1, toks[1:], origin)
	if err != nil {
		return colour{}, fmt.Errorf("color(): %w", err)
	}
	return col, nil
}

// channels reads three channels and an optional alpha after '/', in the
// modern form, each a number, a percentage, none, a hue's angle or a
// math function of them, written scale times the space's own; relative
// to origin, the channels' names stand for its channels in sp, as
// numbers.
func (p colourParser) channels(sp space, scale float64, toks []Component, origin *colour) (colour, error) {
	info := spaces[sp]
	var names map[string]float64
	nones := map[string]bool{}
	alpha := 1.0
	if origin != nil {
		o := origin.to(sp)
		names = map[string]float64{kwAlpha: o.alpha}
		nones[kwAlpha] = o.missing[3]
		for i, n := range info.names {
			v := o.ch[i]
			if o.missing[i] || math.IsNaN(v) {
				v = 0
			}
			names[n] = v * scale
			nones[n] = o.missing[i]
		}
		alpha = o.alpha
	}
	missingAlpha := origin != nil && nones[kwAlpha]
	n := len(toks)
	var alphaTok *Component
	if n >= 2 && isSlash(toks[n-2]) {
		alphaTok, toks = &toks[n-1], toks[:n-2]
	}
	if len(toks) != 3 {
		return colour{}, fmt.Errorf("expected three channels, found %d", len(toks))
	}
	col := colour{sp: sp, alpha: alpha}
	col.missing[3] = missingAlpha
	for i, t := range toks {
		v, none, err := channelValue(t, info.pct[i]*scale, names, p.resolve)
		if err != nil {
			return colour{}, err
		}
		col.ch[i], col.missing[i] = v/scale, none || namesNone(t, nones)
	}
	if alphaTok != nil {
		v, none, err := channelValue(*alphaTok, 1, names, p.resolve)
		if err != nil {
			return colour{}, err
		}
		col.alpha, col.missing[3] = v, none || namesNone(*alphaTok, nones)
	}
	col.alpha = clamp01(col.alpha)
	col.clampChannels()
	if scale == rgbScale && origin == nil {
		col.clampGamut() // a relative colour keeps what its origin's gamut gives
	}
	return col, nil
}

// namesNone reports t a channel's name alone whose origin channel is
// none: the relative colour's channel is none too. In a math function the
// name stands for 0.
func namesNone(t Component, nones map[string]bool) bool {
	if t.Kind != Ident {
		return false
	}
	name := strings.ToLower(t.Text)
	return nones[name]
}

// alphaFunction reads alpha(): a colour after from, in its own space,
// with the alpha after the slash, which it must have, where alpha names
// the colour's own.
func (p colourParser) alphaFunction(args []Component) (colour, error) {
	toks := items(args)
	if len(toks) < 2 || !isWord(toks[0], "from") {
		return colour{}, fmt.Errorf("alpha() takes from and a colour")
	}
	origin, err := p.read(toks[1], true)
	if err != nil {
		return colour{}, fmt.Errorf("alpha(): %w", err)
	}
	rest := toks[2:]
	if len(rest) != 2 || !isSlash(rest[0]) {
		return colour{}, fmt.Errorf("alpha() takes a slash and an alpha after its colour")
	}
	names := map[string]float64{kwAlpha: origin.alpha}
	nones := map[string]bool{kwAlpha: origin.missing[3]}
	v, none, err := channelValue(rest[1], 1, names, p.resolve)
	if err != nil {
		return colour{}, fmt.Errorf("alpha(): %w", err)
	}
	col := origin
	col.alpha = clamp01(v)
	col.missing[3] = none || namesNone(rest[1], nones)
	return col, nil
}

// channelScale is how many times the space's own its function writes the
// channels: rgb()'s 0–255.
func channelScale(sp space) float64 {
	if sp == spaceSRGB {
		return rgbScale
	}
	return 1
}

// clampGamut clamps the channels of rgb(), which writes only colours of
// sRGB's gamut, where color(srgb) writes any.
func (c *colour) clampGamut() {
	for i := range c.ch {
		c.ch[i] = clamp01(c.ch[i])
	}
}

// clampChannels clamps what the space's function clamps when it reads
// its channels, and turns a hue into 0–360.
func (c *colour) clampChannels() {
	switch c.sp {
	case spaceLab:
		c.ch[0] = min(max(c.ch[0], 0), 100)
	case spaceLCH:
		c.ch[0] = min(max(c.ch[0], 0), 100)
		c.ch[1] = max(c.ch[1], 0)
	case spaceOklab:
		c.ch[0] = clamp01(c.ch[0])
	case spaceOklch:
		c.ch[0] = clamp01(c.ch[0])
		c.ch[1] = max(c.ch[1], 0)
	case spaceHSL:
		c.ch[1] = max(c.ch[1], 0)
	case spaceSRGB, spaceSRGBLinear, spaceDisplayP3, spaceDisplayP3Linear, spaceA98, spaceProPhoto, spaceRec2020,
		spaceXYZD50, spaceXYZD65,
		spaceHWB:
	}
	if c.polar() >= 0 {
		c.ch[c.polar()] = normalHue(c.ch[c.polar()])
	}
}

// normalHue is h in 0-360; an infinite hue, or one a math function left
// NaN, is 0, as CSS reads it.
func normalHue(h float64) float64 {
	if math.IsInf(h, 0) || math.IsNaN(h) {
		return 0
	}
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	return h
}

// channelValue reads one channel: a number, a percentage of pct, a hue
// (pct 0) in degrees, none, a channel's name where names has it, or a
// math function of them, resolved on the element by resolve where it
// holds font-relative units; with no resolve such a channel is 0.
func channelValue(c Component, pct float64, names map[string]float64, resolve func(Dim) Dim) (float64, bool, error) {
	switch c.Kind {
	case Number:
		return c.Num, false, nil
	case Percentage:
		if pct == 0 {
			return 0, false, fmt.Errorf("a hue takes no percentage")
		}
		return c.Num / 100 * pct, false, nil
	case Ident:
		if isWord(c, kwNone) {
			return 0, true, nil
		}
		if v, ok := names[strings.ToLower(c.Text)]; ok {
			return v, false, nil
		}
	case Dimension, Function:
		if c.Kind == Function {
			c = withChannels(c, names)
		}
		d, err := dimOf(c)
		if err != nil {
			return 0, false, fmt.Errorf("bad colour channel %q", c.String())
		}
		if resolve != nil {
			d = resolve(d)
		}
		if deferred(d) {
			return 0, false, nil
		}
		v, ok := d.constant()
		switch {
		case d.typ == typePercent && pct != 0:
			return notNaN(d.Resolve(100) / 100 * pct), false, nil
		case d.typ == typeNumber && !d.pct:
			return notNaN(v), false, okErr(ok, c)
		case d.typ == typeAngle && pct == 0 && !d.pct:
			return notNaN(v), false, okErr(ok, c)
		}
	case EOF, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Whitespace, CDO, CDC, Colon, Semicolon, Comma,
		LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}
	return 0, false, fmt.Errorf("bad colour channel %q", c.String())
}

// notNaN is v, 0 where a math function made it NaN, as a colour's
// channel takes it.
func notNaN(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return v
}

func okErr(ok bool, c Component) error {
	if ok {
		return nil
	}
	return fmt.Errorf("bad colour channel %q", c.String())
}

// withChannels is c with the channels' names in it, at any depth, made the
// numbers they stand for.
func withChannels(c Component, names map[string]float64) Component {
	if len(names) == 0 || len(c.Args) == 0 {
		return c
	}
	args := make([]Component, len(c.Args))
	for i, a := range c.Args {
		switch {
		case a.Kind == Ident:
			if v, ok := names[strings.ToLower(a.Text)]; ok {
				a = Component{Token: Token{Kind: Number, Num: v, Pos: a.Pos, Text: fmt.Sprint(v)}}
			}
		case len(a.Args) > 0:
			a = withChannels(a, names)
		}
		args[i] = a
	}
	c.Args = args
	return c
}

// legacy reads rgb()'s and hsl()'s channels separated by commas: rgb()'s
// all numbers or all percentages, hsl()'s a hue then percentages, and an
// optional alpha.
func (p colourParser) legacy(sp space, toks []Component) (colour, error) {
	if !commasBetweenItems(toks) || len(toks) != 5 && len(toks) != 7 {
		return colour{}, fmt.Errorf("bad commas in colour")
	}
	info := spaces[sp]
	col := colour{sp: sp, alpha: 1}
	var kinds [3]dimType
	for i := range 3 {
		t := toks[2*i]
		if isWord(t, kwNone) {
			return colour{}, fmt.Errorf("none can't be used with commas")
		}
		v, _, err := channelValue(t, info.pct[i]*channelScale(sp), nil, p.resolve)
		if err != nil {
			return colour{}, err
		}
		kinds[i] = typeNumber
		if d, derr := dimOf(t); derr == nil {
			kinds[i] = d.typ
		}
		col.ch[i] = v / channelScale(sp)
	}
	if sp == spaceSRGB && (kinds[1] != kinds[0] || kinds[2] != kinds[0]) {
		return colour{}, fmt.Errorf("legacy channels must all be numbers or all percentages")
	}
	if sp == spaceHSL && (kinds[1] != typePercent || kinds[2] != typePercent) {
		return colour{}, fmt.Errorf("legacy saturation and lightness are percentages")
	}
	if len(toks) == 7 {
		v, none, err := channelValue(toks[6], 1, nil, p.resolve)
		if err != nil || none {
			return colour{}, fmt.Errorf("bad alpha %q", toks[6].String())
		}
		col.alpha = v
	}
	col.alpha = clamp01(col.alpha)
	col.clampChannels()
	if sp == spaceSRGB {
		col.clampGamut()
	}
	return col, nil
}

func commasBetweenItems(toks []Component) bool {
	for i, t := range toks {
		if (i%2 == 1) != (t.Kind == Comma) {
			return false
		}
	}
	return true
}

// hueMethods are color-mix()'s ways round the hue circle.
//
//nolint:gochecknoglobals // lookup table
var hueMethods = []string{"shorter", "longer", "increasing", "decreasing"}

// mix reads color-mix(): an interpolation method, in oklab when it is
// left out, then one colour or more, each with a percentage or not.
func (p colourParser) mix(args []Component) (colour, error) {
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	sp, method := spaceOklab, 0
	head := items(parts[0])
	if len(head) > 0 && isWord(head[0], "in") {
		var err error
		sp, method, err = mixMethod(head)
		if err != nil {
			return colour{}, err
		}
		parts = parts[1:]
	}
	if len(parts) == 0 || len(items(parts[0])) == 0 {
		return colour{}, fmt.Errorf("color-mix() takes one colour or more")
	}
	cols := make([]colour, len(parts))
	pcts := make([]float64, len(parts))
	given := make([]bool, len(parts))
	for i, part := range parts {
		col, pct, has, err := p.mixed(part)
		if err != nil {
			return colour{}, fmt.Errorf("color-mix(): %w", err)
		}
		cols[i], pcts[i], given[i] = col, pct, has
	}
	pcts = mixPercents(pcts, given)
	return mixColours(cols, pcts, sp, method), nil
}

// mixMethod reads color-mix()'s interpolation method: in, a colour space
// and, for a polar one, a hue interpolation method.
func mixMethod(head []Component) (space, int, error) {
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
	probe := colour{sp: sp}
	if len(head) != 4 || probe.polar() < 0 || !isWord(head[3], "hue") || !isWord(head[2], hueMethods...) {
		return 0, 0, fmt.Errorf("color-mix(): %q is no hue interpolation of %s", join(head), name)
	}
	method := 0
	for i, m := range hueMethods {
		if isWord(head[2], m) {
			method = i
		}
	}
	return sp, method, nil
}

// mixed reads one colour of color-mix() and its percentage, given or not.
func (p colourParser) mixed(part []Component) (colour, float64, bool, error) {
	toks := items(part)
	switch len(toks) {
	case 1:
		col, err := p.read(toks[0], true)
		return col, 0, false, err
	case 2:
		c, pc := toks[0], toks[1]
		if isPercentage(c) {
			c, pc = pc, c
		}
		col, err := p.read(c, true)
		if err != nil {
			return colour{}, 0, false, err
		}
		pct, err := mixPercent(pc)
		return col, pct, true, err
	}
	return colour{}, 0, false, fmt.Errorf("expected a colour and a percentage, found %q", join(part))
}

// mixPercents gives each colour left without a percentage an equal share
// of what the given ones leave of 100%, none below 0.
func mixPercents(pcts []float64, given []bool) []float64 {
	sum := 0.0
	missing := 0
	for i, pct := range pcts {
		if given[i] {
			sum += pct
		} else {
			missing++
		}
	}
	if missing == 0 {
		return pcts
	}
	share := max(100-sum, 0) / float64(missing)
	out := make([]float64, len(pcts))
	for i, pct := range pcts {
		out[i] = pct
		if !given[i] {
			out[i] = share
		}
	}
	return out
}

func isPercentage(c Component) bool {
	if c.Kind == Percentage {
		return true
	}
	if c.Kind != Function {
		return false
	}
	d, err := dimOf(c)
	return err == nil && d.typ == typePercent
}

// mixPercent reads a color-mix() percentage, 0% to 100%.
func mixPercent(c Component) (float64, error) {
	d, err := dimOf(c)
	if err != nil || d.typ != typePercent {
		return 0, fmt.Errorf("expected a percentage, found %q", c.String())
	}
	v := d.Resolve(100)
	if c.Kind == Percentage && (v < 0 || v > 100) {
		return 0, fmt.Errorf("a percentage of color-mix() is 0%% to 100%%, found %q", c.String())
	}
	return min(max(v, 0), 100), nil
}

// mixColours mixes cols in sp, each by its percentage of their sum: the
// colours in turn into what the ones before make. A sum under 100% leaves
// the mix that much transparent.
func mixColours(cols []colour, pcts []float64, sp space, method int) colour {
	sum := 0.0
	for _, pct := range pcts {
		sum += pct
	}
	if sum == 0 {
		return colour{sp: sp}
	}
	out := cols[0].to(sp)
	weight := pcts[0]
	for i := 1; i < len(cols); i++ {
		weight += pcts[i]
		if weight == 0 {
			continue
		}
		t := pcts[i] / weight
		out = mixPair(out, cols[i], t, sp, method)
	}
	out.alpha *= min(sum, 100) / 100
	return out
}

// mixPair mixes a and b in sp, t of the way from a to b.
func mixPair(a, b colour, t float64, sp space, method int) colour {
	a, b = a.to(sp), b.to(sp)
	for i := range 4 {
		switch {
		case a.missing[i] && !b.missing[i]:
			a.set(i, b.get(i))
			a.missing[i] = false
		case b.missing[i] && !a.missing[i]:
			b.set(i, a.get(i))
			b.missing[i] = false
		}
	}
	out := colour{sp: sp}
	out.missing = a.missing
	out.alpha = a.alpha*(1-t) + b.alpha*t
	hue := a.polar()
	if hue >= 0 && !a.missing[hue] {
		a.ch[hue], b.ch[hue] = fixHues(normalHue(a.ch[hue]), normalHue(b.ch[hue]), method)
	}
	for i := range 3 {
		if i == hue {
			out.ch[i] = a.ch[i]*(1-t) + b.ch[i]*t
			continue
		}
		out.ch[i] = a.ch[i]*a.alpha*(1-t) + b.ch[i]*b.alpha*t
		if out.alpha != 0 {
			out.ch[i] /= out.alpha
		}
	}
	if hue >= 0 {
		out.ch[hue] = normalHue(out.ch[hue])
	}
	return out
}

func fixHues(h1, h2 float64, method int) (float64, float64) {
	d := h2 - h1
	switch hueMethods[method] {
	case "shorter":
		if d > 180 {
			h1 += 360
		} else if d < -180 {
			h2 += 360
		}
	case "longer":
		if d > 0 && d < 180 {
			h1 += 360
		} else if d > -180 && d <= 0 {
			h2 += 360
		}
	case "increasing":
		if d < 0 {
			h2 += 360
		}
	case "decreasing":
		if d > 0 {
			h1 += 360
		}
	}
	return h1, h2
}

func (c *colour) get(i int) float64 {
	if i == 3 {
		return c.alpha
	}
	return c.ch[i]
}

func (c *colour) set(i int, v float64) {
	if i == 3 {
		c.alpha = v
		return
	}
	c.ch[i] = v
}

// to is c in sp, its missing components carried to the analogous ones of
// sp, and a hue made missing where the colour has none.
func (c colour) to(sp space) colour {
	if c.sp == sp {
		return c
	}
	src := c
	for i := range 3 {
		if src.missing[i] {
			src.ch[i] = 0
		}
	}
	out := colour{sp: sp, alpha: c.alpha, ch: converted(src, sp)}
	out.missing[3] = c.missing[3]
	gone := missingKinds(c)
	for j, k := range spaces[sp].kind {
		out.missing[j] = k != 0 && gone[k] || gone[chanAll]
	}
	switch {
	case sp == spaceHWB && gone[chanColorfulness] && gone[chanLightness]:
		out.missing[1], out.missing[2] = true, true
	case (sp == spaceLab || sp == spaceOklab) && gone[chanColorfulness] && gone[chanHue]:
		out.missing[1], out.missing[2] = true, true
	}
	if h := out.polar(); h >= 0 && out.powerless() {
		out.missing[h] = true
	}
	return out
}

// chanAll stands, among missingKinds, for all three channels none.
const chanAll = chanOpposingB + 1

// missingKinds are the kinds of c's channels left none, as Chrome carries
// them into another space: hwb()'s whiteness and blackness both none as
// a saturation and a lightness, lab()'s a and b both none as a chroma
// and a hue, all three none as chanAll.
func missingKinds(c colour) [chanAll + 1]bool {
	var gone [chanAll + 1]bool
	if c.missing[0] && c.missing[1] && c.missing[2] {
		gone[chanAll] = true
	}
	for i, k := range spaces[c.sp].kind {
		if c.missing[i] && k != 0 {
			gone[k] = true
		}
	}
	if gone[chanColorfulness] {
		gone[chanHue] = true // no chroma, no hue
	}
	switch {
	case c.sp == spaceHWB && c.missing[1] && c.missing[2]:
		gone[chanColorfulness], gone[chanLightness] = true, true
	case gone[chanOpposingA] && gone[chanOpposingB]:
		gone[chanColorfulness], gone[chanHue] = true, true
	}
	return gone
}

// converted is c's channels in sp: lab() and lch(), and oklab() and
// oklch(), into each other directly, any other through XYZ.
func converted(c colour, sp space) [3]float64 {
	switch {
	case c.sp == spaceLab && sp == spaceLCH, c.sp == spaceOklab && sp == spaceOklch:
		return labToPolar(c.ch)
	case c.sp == spaceLCH && sp == spaceLab, c.sp == spaceOklch && sp == spaceOklab:
		return polarToLab(c.ch)
	}
	return fromXYZ(sp, c.xyz())
}

// powerless reports whether the colour, in a polar space, is grey, its
// hue meaning nothing.
func (c colour) powerless() bool {
	const eps = 1e-6
	switch c.sp {
	case spaceLCH:
		return c.ch[1] <= 0.0015*150/100
	case spaceOklch:
		return c.ch[1] <= 0.000004
	case spaceHSL:
		return math.Abs(c.ch[1]) <= eps
	case spaceHWB:
		return c.ch[1]+c.ch[2] >= 100-eps
	case spaceSRGB, spaceSRGBLinear, spaceDisplayP3, spaceDisplayP3Linear, spaceA98, spaceProPhoto, spaceRec2020,
		spaceXYZD50, spaceXYZD65,
		spaceLab, spaceOklab:
	}
	return false
}

// sRGB is c in sRGB, clipped to its gamut.
func (c colour) sRGB() Color {
	s := c.to(spaceSRGB)
	if c.sp == spaceSRGB {
		for i := range 3 {
			if s.missing[i] {
				s.ch[i] = 0
			}
		}
	}
	return Color{clamp01(s.ch[0]), clamp01(s.ch[1]), clamp01(s.ch[2]), clamp01(s.alpha)}
}

type mat3 [3][3]float64

func (m mat3) apply(v [3]float64) [3]float64 {
	var out [3]float64
	for i := range 3 {
		out[i] = m[i][0]*v[0] + m[i][1]*v[1] + m[i][2]*v[2]
	}
	return out
}

// The matrices of CSS Color 4's sample code.
//
//nolint:gochecknoglobals // constants
var (
	srgbToXYZ = mat3{{0.41239079926595934, 0.357584339383878, 0.1804807884018343},
		{0.21263900587151027, 0.715168678767756, 0.07219231536073371},
		{0.01933081871559182, 0.11919477979462598, 0.9505321522496607}}
	xyzToSRGB = mat3{{3.2409699419045226, -1.537383177570094, -0.4986107602930034},
		{-0.9692436362808796, 1.8759675015077202, 0.04155505740717559},
		{0.05563007969699366, -0.20397695888897652, 1.0569715142428786}}
	p3ToXYZ = mat3{{0.4865709486482162, 0.26566769316909306, 0.1982172852343625},
		{0.2289745640697488, 0.6917385218365064, 0.079286914093745},
		{0, 0.04511338185890264, 1.043944368900976}}
	xyzToP3 = mat3{{2.493496911941425, -0.9313836179191239, -0.40271078445071684},
		{-0.8294889695615747, 1.7626640603183463, 0.023624685841943577},
		{0.03584583024378447, -0.07617238926804182, 0.9568845240076872}}
	a98ToXYZ = mat3{{0.5766690429101305, 0.1855582379065463, 0.1882286462349947},
		{0.29734497525053605, 0.6273635662554661, 0.07529145849399788},
		{0.02703136138641234, 0.07068885253582723, 0.9913375368376388}}
	xyzToA98 = mat3{{2.0415879038107465, -0.5650069742788596, -0.34473135077832956},
		{-0.9692436362808795, 1.8759675015077202, 0.04155505740717557},
		{0.013444280632031142, -0.11836239223101838, 1.0151749943912054}}
	proPhotoToXYZD50 = mat3{{0.7977666449006423, 0.13518129740053308, 0.0313477341283922},
		{0.2880748288194013, 0.711835234241873, 0.00008993693872564},
		{0, 0, 0.8251046025104602}}
	xyzD50ToProPhoto = mat3{{1.3457868816471583, -0.25557208737979464, -0.05110186497554526},
		{-0.5446307051249019, 1.5082477428451468, 0.02052744743642139},
		{0, 0, 1.2119675456389452}}
	rec2020ToXYZ = mat3{{0.6369580483012914, 0.14461690358620832, 0.1688809751641721},
		{0.2627002120112671, 0.6779980715188708, 0.05930171646986196},
		{0, 0.028072693049087428, 1.060985057710791}}
	xyzToRec2020 = mat3{{1.7166511879712674, -0.35567078377639233, -0.25336628137365974},
		{-0.6666843518324892, 1.6164812366349395, 0.01576854581391113},
		{0.017639857445310783, -0.042770613257808524, 0.9421031212354738}}
	d65ToD50 = mat3{{1.0479297925449969, 0.022946870601609652, -0.05019226628920524},
		{0.02962780877005599, 0.9904344267538799, -0.017073799063418826},
		{-0.009243040646204504, 0.015055191490298152, 0.7518742814281371}}
	d50ToD65 = mat3{{0.955473421488075, -0.02309845494876471, 0.06325924320057072},
		{-0.0283697093338637, 1.0099953980813041, 0.021041441191917323},
		{0.012314014864481998, -0.020507649298898964, 1.330365926242124}}
	xyzToLMS = mat3{{0.8190224379967030, 0.3619062600528904, -0.1288737815209879},
		{0.0329836539323885, 0.9292868615863434, 0.0361446663506424},
		{0.0481771893596242, 0.2642395317527308, 0.6335478284694309}}
	lmsToOklab = mat3{{0.2104542683093140, 0.7936177747023054, -0.0040720430116193},
		{1.9779985324311684, -2.4285922420485799, 0.4505937096174110},
		{0.0259040424655478, 0.7827717124575296, -0.8086757660831043}}
	oklabToLMS = mat3{{1, 0.3963377773761749, 0.2158037573099136},
		{1, -0.1055613458156586, -0.0638541728258133},
		{1, -0.0894841775298119, -1.2914855480194092}}
	lmsToXYZ = mat3{{1.2268798758459243, -0.5578149944602171, 0.2813910456659647},
		{-0.0405757452148008, 1.1122868032803170, -0.0717110580655164},
		{-0.0763729366746601, -0.4214933324022432, 1.5869240198367816}}
	d50White = [3]float64{0.3457 / 0.3585, 1, (1 - 0.3457 - 0.3585) / 0.3585}
)

func each(v [3]float64, f func(float64) float64) [3]float64 {
	return [3]float64{f(v[0]), f(v[1]), f(v[2])}
}

// transfer is a signed power curve with a linear part near 0.
func signed(v float64, f func(float64) float64) float64 {
	if v < 0 {
		return -f(-v)
	}
	return f(v)
}

func srgbToLinear(v float64) float64 {
	return signed(v, func(a float64) float64 {
		if a <= 0.04045 {
			return a / 12.92
		}
		return math.Pow((a+0.055)/1.055, 2.4)
	})
}

func linearToSRGB(v float64) float64 {
	return signed(v, func(a float64) float64 {
		if a > 0.0031308 {
			return 1.055*math.Pow(a, 1/2.4) - 0.055
		}
		return 12.92 * a
	})
}

const (
	rec2020Alpha = 1.09929682680944
	rec2020Beta  = 0.018053968510807
	labEpsilon   = 216.0 / 24389
	labKappa     = 24389.0 / 27
)

// xyz is c in XYZ under D65.
func (c colour) xyz() [3]float64 {
	v := c.ch
	switch c.sp {
	case spaceSRGB:
		return srgbToXYZ.apply(each(v, srgbToLinear))
	case spaceSRGBLinear:
		return srgbToXYZ.apply(v)
	case spaceDisplayP3:
		return p3ToXYZ.apply(each(v, srgbToLinear))
	case spaceDisplayP3Linear:
		return p3ToXYZ.apply(v)
	case spaceA98:
		return a98ToXYZ.apply(each(v, func(x float64) float64 {
			return signed(x, func(a float64) float64 { return math.Pow(a, 563.0/256) })
		}))
	case spaceProPhoto:
		return d50ToD65.apply(proPhotoToXYZD50.apply(each(v, func(x float64) float64 {
			return signed(x, func(a float64) float64 {
				if a <= 16.0/512 {
					return a / 16
				}
				return math.Pow(a, 1.8)
			})
		})))
	case spaceRec2020:
		return rec2020ToXYZ.apply(each(v, func(x float64) float64 {
			return signed(x, func(a float64) float64 {
				if a < rec2020Beta*4.5 {
					return a / 4.5
				}
				return math.Pow((a+rec2020Alpha-1)/rec2020Alpha, 1/0.45)
			})
		}))
	case spaceXYZD50:
		return d50ToD65.apply(v)
	case spaceXYZD65:
		return v
	case spaceLab:
		return d50ToD65.apply(labToXYZD50(v))
	case spaceLCH:
		return d50ToD65.apply(labToXYZD50(polarToLab(v)))
	case spaceOklab:
		return oklabToXYZ(v)
	case spaceOklch:
		return oklabToXYZ(polarToLab(v))
	case spaceHSL:
		return colour{sp: spaceSRGB, ch: hslToSRGB(v)}.xyz()
	case spaceHWB:
		return colour{sp: spaceSRGB, ch: hwbToSRGB(v)}.xyz()
	}
	return v
}

// fromXYZ is v, in XYZ under D65, in sp.
func fromXYZ(sp space, v [3]float64) [3]float64 {
	switch sp {
	case spaceSRGB:
		return each(xyzToSRGB.apply(v), linearToSRGB)
	case spaceSRGBLinear:
		return xyzToSRGB.apply(v)
	case spaceDisplayP3:
		return each(xyzToP3.apply(v), linearToSRGB)
	case spaceDisplayP3Linear:
		return xyzToP3.apply(v)
	case spaceA98:
		return each(xyzToA98.apply(v), func(x float64) float64 {
			return signed(x, func(a float64) float64 { return math.Pow(a, 256.0/563) })
		})
	case spaceProPhoto:
		return each(xyzD50ToProPhoto.apply(d65ToD50.apply(v)), func(x float64) float64 {
			return signed(x, func(a float64) float64 {
				if a >= 1.0/512 {
					return math.Pow(a, 1/1.8)
				}
				return 16 * a
			})
		})
	case spaceRec2020:
		return each(xyzToRec2020.apply(v), func(x float64) float64 {
			return signed(x, func(a float64) float64 {
				if a > rec2020Beta {
					return rec2020Alpha*math.Pow(a, 0.45) - (rec2020Alpha - 1)
				}
				return 4.5 * a
			})
		})
	case spaceXYZD50:
		return d65ToD50.apply(v)
	case spaceXYZD65:
		return v
	case spaceLab:
		return xyzD50ToLab(d65ToD50.apply(v))
	case spaceLCH:
		return labToPolar(xyzD50ToLab(d65ToD50.apply(v)))
	case spaceOklab:
		return xyzToOklab(v)
	case spaceOklch:
		return labToPolar(xyzToOklab(v))
	case spaceHSL:
		return srgbToHSL(fromXYZ(spaceSRGB, v))
	case spaceHWB:
		return srgbToHWB(fromXYZ(spaceSRGB, v))
	}
	return v
}

func labToXYZD50(lab [3]float64) [3]float64 {
	f1 := (lab[0] + 16) / 116
	f0, f2 := lab[1]/500+f1, f1-lab[2]/200
	inv := func(f float64) float64 {
		if f*f*f > labEpsilon {
			return f * f * f
		}
		return (116*f - 16) / labKappa
	}
	y := lab[0] / labKappa
	if lab[0] > labKappa*labEpsilon {
		y = f1 * f1 * f1
	}
	return [3]float64{inv(f0) * d50White[0], y * d50White[1], inv(f2) * d50White[2]}
}

func xyzD50ToLab(v [3]float64) [3]float64 {
	var f [3]float64
	for i := range 3 {
		x := v[i] / d50White[i]
		if x > labEpsilon {
			f[i] = math.Cbrt(x)
		} else {
			f[i] = (labKappa*x + 16) / 116
		}
	}
	return [3]float64{116*f[1] - 16, 500 * (f[0] - f[1]), 200 * (f[1] - f[2])}
}

func oklabToXYZ(v [3]float64) [3]float64 {
	return lmsToXYZ.apply(each(oklabToLMS.apply(v), func(x float64) float64 { return x * x * x }))
}

func xyzToOklab(v [3]float64) [3]float64 {
	return lmsToOklab.apply(each(xyzToLMS.apply(v), math.Cbrt))
}

func polarToLab(v [3]float64) [3]float64 {
	h := v[2] * math.Pi / 180
	return [3]float64{v[0], v[1] * math.Cos(h), v[1] * math.Sin(h)}
}

func labToPolar(v [3]float64) [3]float64 {
	return [3]float64{v[0], math.Hypot(v[1], v[2]), normalHue(math.Atan2(v[2], v[1]) * 180 / math.Pi)}
}

// hslToSRGB is hsl(), its saturation and lightness 0–100, in sRGB.
func hslToSRGB(v [3]float64) [3]float64 {
	h, s, l := normalHue(v[0]), v[1]/100, v[2]/100
	f := func(n float64) float64 {
		k := math.Mod(n+h/30, 12)
		a := s * min(l, 1-l)
		return l - a*max(-1, min(k-3, 9-k, 1))
	}
	return [3]float64{f(0), f(8), f(4)}
}

func hwbToSRGB(v [3]float64) [3]float64 {
	w, b := v[1]/100, v[2]/100
	if w+b >= 1 {
		g := w / (w + b)
		return [3]float64{g, g, g}
	}
	rgb := hslToSRGB([3]float64{v[0], 100, 50})
	return each(rgb, func(x float64) float64 { return x*(1-w-b) + w })
}

func srgbToHSL(v [3]float64) [3]float64 {
	hsl := srgbHue(v)
	if hsl[1] < 0 {
		hsl[0] += 180
		hsl[1] = -hsl[1]
	}
	return [3]float64{normalHue(hsl[0]), hsl[1] * 100, hsl[2] * 100}
}

// srgbHue is v's hue in degrees, its saturation (negative out of sRGB's
// gamut) and lightness from 0 to 1, as CSS Color 4 works them out before
// hsl() turns a negative saturation around.
func srgbHue(v [3]float64) [3]float64 {
	r, g, b := v[0], v[1], v[2]
	hi, lo := max(r, g, b), min(r, g, b)
	h, s, l := 0.0, 0.0, (hi+lo)/2
	if d := hi - lo; d != 0 {
		if l != 0 && l != 1 {
			s = (hi - l) / min(l, 1-l)
		}
		switch hi {
		case r:
			h = (g - b) / d
			if g < b {
				h += 6
			}
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
		h *= 60
	}
	return [3]float64{h, s, l}
}

// srgbToHWB is v in hwb(): its hue as sRGB gives it, never turned around
// for a colour out of sRGB's gamut, as Chrome works it out.
func srgbToHWB(v [3]float64) [3]float64 {
	h := normalHue(srgbHue(v)[0])
	return [3]float64{h, min(v[0], v[1], v[2]) * 100, (1 - max(v[0], v[1], v[2])) * 100}
}

//nolint:gochecknoglobals // color()'s spaces by their canonical names
var colorSpaceNames = [...]string{
	spaceSRGB: "srgb", spaceSRGBLinear: "srgb-linear", spaceDisplayP3: "display-p3",
	spaceDisplayP3Linear: "display-p3-linear",
	spaceA98:             "a98-rgb",
	spaceProPhoto:        "prophoto-rgb", spaceRec2020: "rec2020", spaceXYZD50: "xyz-d50", spaceXYZD65: "xyz-d65",
}

// computed writes c as its space's function does a computed colour: its
// channels as numbers, none where missing, its alpha only when it is not
// 1. A space of color() is written in color().
func (c colour) computed() string {
	parts := make([]string, 0, 5)
	fn := spaces[c.sp].fn
	if fn == "" {
		fn = fnColor
		parts = append(parts, colorSpaceNames[c.sp])
	}
	for i, v := range c.ch {
		parts = append(parts, computedChannel(v, c.missing[i]))
	}
	switch {
	case c.missing[3]:
		parts = append(parts, "/", kwNone)
	case c.alpha < 1:
		parts = append(parts, "/", computedChannel(c.alpha, false))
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
func (c colour) legacyComputed() string {
	missing := c.missing[0] || c.missing[1] || c.missing[2] || c.missing[3]
	if !missing || c.sp == spaceSRGB {
		srgb := c.to(spaceSRGB)
		return srgb.computed()
	}
	return c.ownFunction()
}

// specifiedLegacy writes c, a colour of rgb(), hsl() or hwb(), as the
// CSSOM serializes it specified: in rgb() with its channels in 0-255,
// unless a channel or the alpha is none, which hsl() and hwb() say in
// their own function and rgb() in color(srgb).
func specifiedLegacy(c Component) (string, bool) {
	col, err := colourParser{}.read(c, false)
	if err != nil {
		return "", false
	}
	none := col.missing[0] || col.missing[1] || col.missing[2] || col.missing[3]
	switch {
	case !none:
		return col.sRGB().String(), true
	case col.sp == spaceSRGB:
		return col.computed(), true
	}
	return col.ownFunction(), true
}

// ownFunction writes c in its legacy function, rgb(), hsl() or hwb(),
// none where a channel is missing.
func (c colour) ownFunction() string {
	fn := spaces[c.sp].fn
	if c.sp == spaceSRGB {
		fn = fnRGB
	}
	parts := make([]string, 0, 5)
	for i, v := range c.ch {
		parts = append(parts, legacyChannel(c.sp, i, v, c.missing[i]))
	}
	switch {
	case c.missing[3]:
		parts = append(parts, "/", kwNone)
	case c.alpha < 1:
		parts = append(parts, "/", computedChannel(c.alpha, false))
	}
	return fn + "(" + strings.Join(parts, " ") + ")"
}

// legacyChannel writes channel i of a legacy function: rgb()'s 0-255,
// hsl()'s and hwb()'s hue, then percentages.
func legacyChannel(sp space, i int, v float64, missing bool) string {
	if missing {
		return kwNone
	}
	if sp == spaceSRGB {
		return computedChannel(v*rgbScale, false)
	}
	if i == 0 {
		return computedChannel(v, false)
	}
	return computedChannel(v, false) + "%"
}
