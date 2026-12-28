package css

import (
	"github.com/lantervale/ember/internal/values"

	"fmt"
	"math"
	"strings"

	"github.com/lantervale/ember/internal/blend"
)

// oneWalk is the reading of a colour before decision 0299's split of it
// into readColour and values.Expr's Eval: one walk over the components that
// parsed and worked the colour out at once, kept here as it was, as the
// oracle of TestTheColourTreeEvaluatesAsTheOneWalkRead. cur is what
// currentcolor stands for, nil where it is not known yet, and taken as
// black; resolve works out a channel's math on the element.
type oneWalk struct {
	cur     *Color
	resolve func(Dim) Dim
}

// read reads c as a colour, currentcolor among them when inner.
func (p oneWalk) read(c Component, inner bool) (values.Colour, error) {
	if inner && isWord(c, kwCurrentColor) {
		if p.cur == nil {
			return values.Colour{Alpha: 1}, nil
		}
		return values.Colour{Ch: [3]float64{p.cur.R, p.cur.G, p.cur.B}, Alpha: p.cur.A}, nil
	}
	if c.Kind == Function {
		name := strings.ToLower(c.Text)
		if sp, ok := values.FunctionSpaces[name]; ok {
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
				return values.Colour{}, fmt.Errorf("light-dark() takes two colours, separated by a comma")
			}
			if _, err := p.read(dark, true); err != nil {
				return values.Colour{}, fmt.Errorf("light-dark(): %w", err)
			}
			col, err := p.read(light, true)
			if err != nil {
				return values.Colour{}, fmt.Errorf("light-dark(): %w", err)
			}
			return col, nil
		}
	}
	s, err := plainColor(c)
	if err != nil {
		return values.Colour{}, err
	}
	return values.Colour{Ch: [3]float64{s.R, s.G, s.B}, Alpha: s.A}, nil
}

// function reads name(), a function of space sp: its channels in the
// modern form, rgb() and hsl() in the legacy one too, or relative to an
// origin colour after from.
func (p oneWalk) function(name string, sp values.Space, args []Component) (values.Colour, error) {
	toks := items(args)
	if len(toks) > 0 && isWord(toks[0], "from") {
		if len(toks) < 2 {
			return values.Colour{}, fmt.Errorf("%s(): from needs a colour", name)
		}
		origin, err := p.read(toks[1], true)
		if err != nil {
			return values.Colour{}, fmt.Errorf("%s(): %w", name, err)
		}
		col, err := p.channels(sp, values.ChannelScale(sp), toks[2:], &origin)
		if err != nil {
			return values.Colour{}, fmt.Errorf("%s(): %w", name, err)
		}
		return col, nil
	}
	var col values.Colour
	var err error
	if (sp == values.SRGB || sp == values.HSL) && containsComma(toks) {
		col, err = p.legacy(sp, toks)
	} else {
		col, err = p.channels(sp, values.ChannelScale(sp), toks, nil)
	}
	if err != nil {
		return values.Colour{}, fmt.Errorf("%s(): %w", name, err)
	}
	return col, nil
}

// colorFunction reads color(): a values.PredefinedSpaces space and its channels,
// relative to an origin colour after from or not.
func (p oneWalk) colorFunction(args []Component) (values.Colour, error) {
	toks := items(args)
	var origin *values.Colour
	if len(toks) > 0 && isWord(toks[0], "from") {
		if len(toks) < 2 {
			return values.Colour{}, fmt.Errorf("color(): from needs a colour")
		}
		o, err := p.read(toks[1], true)
		if err != nil {
			return values.Colour{}, fmt.Errorf("color(): %w", err)
		}
		origin, toks = &o, toks[2:]
	}
	if len(toks) == 0 || toks[0].Kind != Ident {
		return values.Colour{}, fmt.Errorf("color() takes a colour space first")
	}
	sp, ok := values.PredefinedSpaces[strings.ToLower(toks[0].Text)]
	if !ok {
		return values.Colour{}, fmt.Errorf("color(): unknown colour space %q", toks[0].Text)
	}
	col, err := p.channels(sp, 1, toks[1:], origin)
	if err != nil {
		return values.Colour{}, fmt.Errorf("color(): %w", err)
	}
	return col, nil
}

// channels reads three channels and an optional alpha after '/', in the
// modern form, each a number, a percentage, none, a hue's angle or a
// math function of them, written scale times the space's own; relative
// to origin, the channels' names stand for its channels in sp, as
// numbers.
func (p oneWalk) channels(
	sp values.Space,
	scale float64,
	toks []Component,
	origin *values.Colour,
) (values.Colour, error) {
	info := values.Spaces[sp]
	var names map[string]float64
	nones := map[string]bool{}
	alpha := 1.0
	if origin != nil {
		o := origin.To(sp)
		names = map[string]float64{kwAlpha: o.Alpha}
		nones[kwAlpha] = o.Missing[3]
		for i, n := range info.Names {
			v := o.Ch[i]
			if o.Missing[i] || math.IsNaN(v) {
				v = 0
			}
			names[n] = v * scale
			nones[n] = o.Missing[i]
		}
		alpha = o.Alpha
	}
	missingAlpha := origin != nil && nones[kwAlpha]
	n := len(toks)
	var alphaTok *Component
	if n >= 2 && isSlash(toks[n-2]) {
		alphaTok, toks = &toks[n-1], toks[:n-2]
	}
	if len(toks) != 3 {
		return values.Colour{}, fmt.Errorf("expected three channels, found %d", len(toks))
	}
	col := values.Colour{Space: sp, Alpha: alpha}
	col.Missing[3] = missingAlpha
	for i, t := range toks {
		v, none, err := walkChannelValue(t, info.Pct[i]*scale, names, p.resolve)
		if err != nil {
			return values.Colour{}, err
		}
		col.Ch[i], col.Missing[i] = v/scale, none || walkNamesNone(t, nones)
	}
	if alphaTok != nil {
		v, none, err := walkChannelValue(*alphaTok, 1, names, p.resolve)
		if err != nil {
			return values.Colour{}, err
		}
		col.Alpha, col.Missing[3] = v, none || walkNamesNone(*alphaTok, nones)
	}
	col.Alpha = clamp01(col.Alpha)
	col.ClampChannels()
	if scale == values.RGBScale && origin == nil {
		col.ClampGamut() // a relative colour keeps what its origin's gamut gives
	}
	return col, nil
}

// namesNone reports t a channel's name alone whose origin channel is
// none: the relative colour's channel is none too. In a math function the
// name stands for 0.
func walkNamesNone(t Component, nones map[string]bool) bool {
	if t.Kind != Ident {
		return false
	}
	name := strings.ToLower(t.Text)
	return nones[name]
}

// alphaFunction reads alpha(): a colour after from, in its own space,
// with the alpha after the slash, which it must have, where alpha names
// the colour's own.
func (p oneWalk) alphaFunction(args []Component) (values.Colour, error) {
	toks := items(args)
	if len(toks) < 2 || !isWord(toks[0], "from") {
		return values.Colour{}, fmt.Errorf("alpha() takes from and a colour")
	}
	origin, err := p.read(toks[1], true)
	if err != nil {
		return values.Colour{}, fmt.Errorf("alpha(): %w", err)
	}
	rest := toks[2:]
	if len(rest) != 2 || !isSlash(rest[0]) {
		return values.Colour{}, fmt.Errorf("alpha() takes a slash and an alpha after its colour")
	}
	names := map[string]float64{kwAlpha: origin.Alpha}
	nones := map[string]bool{kwAlpha: origin.Missing[3]}
	v, none, err := walkChannelValue(rest[1], 1, names, p.resolve)
	if err != nil {
		return values.Colour{}, fmt.Errorf("alpha(): %w", err)
	}
	col := origin
	col.Alpha = clamp01(v)
	col.Missing[3] = none || walkNamesNone(rest[1], nones)
	return col, nil
}

// channelValue reads one channel: a number, a percentage of pct, a hue
// (pct 0) in degrees, none, a channel's name where names has it, or a
// math function of them, resolved on the element by resolve where it
// holds font-relative units; with no resolve such a channel is 0.
func walkChannelValue(
	c Component, pct float64, names map[string]float64, resolve func(Dim) Dim,
) (float64, bool, error) {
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
			c = walkWithChannels(c, names)
		}
		d, err := dimOf(c)
		if err != nil {
			return 0, false, fmt.Errorf("bad colour channel %q", c.String())
		}
		if resolve != nil {
			d = resolve(d)
		}
		if d.Deferred() {
			return 0, false, nil
		}
		v, ok := d.Constant()
		switch {
		case d.Type() == typePercent && pct != 0:
			return values.NotNaN(d.Resolve(100) / 100 * pct), false, nil
		case d.Type() == typeNumber && !d.HasPercent():
			return values.NotNaN(v), false, walkOkErr(ok, c)
		case d.Type() == typeAngle && pct == 0 && !d.HasPercent():
			return values.NotNaN(v), false, walkOkErr(ok, c)
		}
	case EOF, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Whitespace, CDO, CDC, Colon, Semicolon, Comma,
		LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}
	return 0, false, fmt.Errorf("bad colour channel %q", c.String())
}

func walkOkErr(ok bool, c Component) error {
	if ok {
		return nil
	}
	return fmt.Errorf("bad colour channel %q", c.String())
}

// withChannels is c with the channels' names in it, at any depth, made the
// numbers they stand for.
func walkWithChannels(c Component, names map[string]float64) Component {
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
			a = walkWithChannels(a, names)
		}
		args[i] = a
	}
	c.Args = args
	return c
}

// legacy reads rgb()'s and hsl()'s channels separated by commas: rgb()'s
// all numbers or all percentages, hsl()'s a hue then percentages, and an
// optional alpha.
func (p oneWalk) legacy(sp values.Space, toks []Component) (values.Colour, error) {
	if !commasBetweenItems(toks) || len(toks) != 5 && len(toks) != 7 {
		return values.Colour{}, fmt.Errorf("bad commas in colour")
	}
	info := values.Spaces[sp]
	col := values.Colour{Space: sp, Alpha: 1}
	var kinds [3]dimType
	for i := range 3 {
		t := toks[2*i]
		if isWord(t, kwNone) {
			return values.Colour{}, fmt.Errorf("none can't be used with commas")
		}
		v, _, err := walkChannelValue(t, info.Pct[i]*values.ChannelScale(sp), nil, p.resolve)
		if err != nil {
			return values.Colour{}, err
		}
		kinds[i] = typeNumber
		if d, derr := dimOf(t); derr == nil {
			kinds[i] = d.Type()
		}
		col.Ch[i] = v / values.ChannelScale(sp)
	}
	if sp == values.SRGB && (kinds[1] != kinds[0] || kinds[2] != kinds[0]) {
		return values.Colour{}, fmt.Errorf("legacy channels must all be numbers or all percentages")
	}
	if sp == values.HSL && (kinds[1] != typePercent || kinds[2] != typePercent) {
		return values.Colour{}, fmt.Errorf("legacy saturation and lightness are percentages")
	}
	if len(toks) == 7 {
		v, none, err := walkChannelValue(toks[6], 1, nil, p.resolve)
		if err != nil || none {
			return values.Colour{}, fmt.Errorf("bad alpha %q", toks[6].String())
		}
		col.Alpha = v
	}
	col.Alpha = clamp01(col.Alpha)
	col.ClampChannels()
	if sp == values.SRGB {
		col.ClampGamut()
	}
	return col, nil
}

// mix reads color-mix(): an interpolation method, in oklab when it is
// left out, then one colour or more, each with a percentage or not.
func (p oneWalk) mix(args []Component) (values.Colour, error) {
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	sp, method := values.Oklab, 0
	head := items(parts[0])
	if len(head) > 0 && isWord(head[0], "in") {
		var err error
		sp, method, err = mixMethod(head)
		if err != nil {
			return values.Colour{}, err
		}
		parts = parts[1:]
	}
	if len(parts) == 0 || len(items(parts[0])) == 0 {
		return values.Colour{}, fmt.Errorf("color-mix() takes one colour or more")
	}
	cols := make([]values.Colour, len(parts))
	pcts := make([]float64, len(parts))
	given := make([]bool, len(parts))
	for i, part := range parts {
		col, pct, has, err := p.mixed(part)
		if err != nil {
			return values.Colour{}, fmt.Errorf("color-mix(): %w", err)
		}
		cols[i], pcts[i], given[i] = col, pct, has
	}
	pcts = values.MixPercents(pcts, given)
	return values.MixColours(cols, pcts, sp, method), nil
}

// mixed reads one colour of color-mix() and its percentage, given or not.
func (p oneWalk) mixed(part []Component) (values.Colour, float64, bool, error) {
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
			return values.Colour{}, 0, false, err
		}
		pct, err := mixPercent(pc)
		return col, pct, true, err
	}
	return values.Colour{}, 0, false, fmt.Errorf("expected a colour and a percentage, found %q", join(part))
}

// contrast reads contrast-color(): white or black, whichever contrasts
// more with its colour by WCAG's luminance, white on a tie.
func (p oneWalk) contrast(args []Component) (values.Colour, error) {
	toks := items(args)
	if len(toks) != 1 {
		return values.Colour{}, fmt.Errorf("contrast-color() takes one colour")
	}
	col, err := p.read(toks[0], true)
	if err != nil {
		return values.Colour{}, fmt.Errorf("contrast-color(): %w", err)
	}

	lum := values.Luminance(col.SRGB())
	againstWhite := 1.05 / (lum + 0.05)
	againstBlack := (lum + 0.05) / 0.05

	out := values.Colour{Space: values.SRGB, Alpha: 1}
	if againstWhite >= againstBlack {
		out.Ch = [3]float64{1, 1, 1}
	}
	return out, nil
}

// layers reads color-layers(): a blend mode or none, normal, then one
// colour or more, the first on top, as background layers are; each is
// blended onto the ones under it, in sRGB.
func (p oneWalk) layers(args []Component) (values.Colour, error) {
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	mode := blend.Normal
	first := items(parts[0])
	if len(first) == 1 && first[0].Kind == Ident {
		if m, ok := layerModes[strings.ToLower(first[0].Text)]; ok {
			mode = m
			parts = parts[1:]
		}
	}
	if len(parts) == 0 {
		return values.Colour{}, fmt.Errorf("color-layers() takes one colour or more")
	}

	var under [4]float32
	for i := len(parts) - 1; i >= 0; i-- {
		toks := items(parts[i])
		if len(toks) != 1 {
			return values.Colour{}, fmt.Errorf("color-layers() takes colours, found %q", join(parts[i]))
		}
		layer, err := p.read(toks[0], true)
		if err != nil {
			return values.Colour{}, fmt.Errorf("color-layers(): %w", err)
		}
		over := values.Premultiplied(layer.SRGB())
		under = blend.Pixel(over, under, mode)
	}

	return values.Straight(under), nil
}
