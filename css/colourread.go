package css

import (
	"github.com/lantervale/ember/internal/values"

	"fmt"
	"strings"
)

// readColour reads c, a colour as written, into its expression, with
// nothing of the element: a colour that needs nothing of it is read as its
// colour, the rest of the tree holds what waits for the element.
// currentcolor is among the colours when inner, within a function.
func readColour(c Component, inner bool) (values.Expr, error) {
	x, err := exprOf(c, inner)
	if err != nil {
		return nil, err
	}
	if plain, already := x.(values.Plain); already {
		return plain, nil
	}
	if x.Fixed() {
		return values.Plain{C: x.Eval(values.Env{})}, nil
	}

	return x, nil
}

// exprOf is readColour before the fold: currentcolor when inner, a
// function, a system colour in each scheme, or a plain colour.
func exprOf(c Component, inner bool) (values.Expr, error) {
	if inner && isWord(c, kwCurrentColor) {
		return values.Current{}, nil
	}
	if c.Kind == Function {
		return readColourFunction(c)
	}
	if named, ok := systemColourOf(c); ok {
		return named, nil
	}

	plain, err := plainColourOf(c)
	if err != nil {
		return nil, err
	}

	return values.Plain{Name: colourNameOf(c), C: plain}, nil
}

// readColourFunction reads a function colour by its name.
func readColourFunction(c Component) (values.Expr, error) {
	name := strings.ToLower(c.Text)
	if sp, ok := values.FunctionSpaces[name]; ok {
		return readFunction(name, sp, c.Args)
	}
	switch name {
	case fnColor:
		return readColorFunction(c.Args)
	case fnColorMix:
		return readMix(c.Args)
	case fnContrastColor:
		return readContrast(c.Args)
	case kwAlpha:
		return readAlpha(c.Args)
	case fnColorLayers:
		return readLayers(c.Args)
	case "light-dark":
		return readLightDark(c.Args)
	}

	return nil, fmt.Errorf("%s() colours are not supported", c.Text)
}

// readLightDark reads light-dark(): a colour for the light scheme and one
// for the dark.
func readLightDark(args []Component) (values.Expr, error) {
	light, dark, ok := lightDark(args)
	if !ok {
		return nil, fmt.Errorf("light-dark() takes two colours, separated by a comma")
	}
	d, err := readColour(dark, true)
	if err != nil {
		return nil, fmt.Errorf("light-dark(): %w", err)
	}
	l, err := readColour(light, true)
	if err != nil {
		return nil, fmt.Errorf("light-dark(): %w", err)
	}

	return values.LightDark{Light: l, Dark: d}, nil
}

// readFunction reads name(), a function of space sp: its channels in the
// modern form, rgb() and hsl() in the legacy one too, or relative to an
// origin colour after from.
func readFunction(name string, sp values.Space, args []Component) (values.Expr, error) {
	toks := items(args)
	if len(toks) > 0 && isWord(toks[0], "from") {
		if len(toks) < 2 {
			return nil, fmt.Errorf("%s(): from needs a colour", name)
		}
		origin, err := readColour(toks[1], true)
		if err != nil {
			return nil, fmt.Errorf("%s(): %w", name, err)
		}
		f, err := readChannels(sp, values.ChannelScale(sp), toks[2:], origin)
		if err != nil {
			return nil, fmt.Errorf("%s(): %w", name, err)
		}

		return f, nil
	}

	var f values.Function
	var err error
	if (sp == values.SRGB || sp == values.HSL) && containsComma(toks) {
		f, err = readLegacy(sp, toks)
	} else {
		f, err = readChannels(sp, values.ChannelScale(sp), toks, nil)
	}
	if err != nil {
		return nil, fmt.Errorf("%s(): %w", name, err)
	}

	return f, nil
}

// readColorFunction reads color(): a values.PredefinedSpaces space and its
// channels, relative to an origin colour after from or not.
func readColorFunction(args []Component) (values.Expr, error) {
	toks := items(args)
	var origin values.Expr
	if len(toks) > 0 && isWord(toks[0], "from") {
		if len(toks) < 2 {
			return nil, fmt.Errorf("color(): from needs a colour")
		}
		o, err := readColour(toks[1], true)
		if err != nil {
			return nil, fmt.Errorf("color(): %w", err)
		}
		origin, toks = o, toks[2:]
	}
	if len(toks) == 0 || toks[0].Kind != Ident {
		return nil, fmt.Errorf("color() takes a colour space first")
	}
	sp, ok := values.PredefinedSpaces[strings.ToLower(toks[0].Text)]
	if !ok {
		return nil, fmt.Errorf("color(): unknown colour space %q", toks[0].Text)
	}

	f, err := readChannels(sp, 1, toks[1:], origin)
	if err != nil {
		return nil, fmt.Errorf("color(): %w", err)
	}

	return f, nil
}

// readChannels reads three channels and an optional alpha after '/', in
// the modern form, each a number, a percentage, none, a hue's angle or a
// math function of them, written scale times the space's own; relative
// to origin, the channels' names stand for its channels in sp.
func readChannels(sp values.Space, scale float64, toks []Component, origin values.Expr) (values.Function, error) {
	info := values.Spaces[sp]
	var allowed map[string]bool
	if origin != nil {
		allowed = channelNames(sp)
	}
	n := len(toks)
	var alphaTok *Component
	if n >= 2 && isSlash(toks[n-2]) {
		alphaTok, toks = &toks[n-1], toks[:n-2]
	}
	if len(toks) != 3 {
		return values.Function{}, fmt.Errorf("expected three channels, found %d", len(toks))
	}

	f := values.Function{Space: sp, Scale: scale, Origin: origin}
	for i, t := range toks {
		ch, err := readChannel(t, info.Pct[i]*scale, allowed)
		if err != nil {
			return values.Function{}, err
		}
		f.Channels[i] = ch
	}
	if alphaTok != nil {
		ch, err := readChannel(*alphaTok, 1, allowed)
		if err != nil {
			return values.Function{}, err
		}
		f.Alpha = &ch
	}

	return f, nil
}

// channelNames are the names a relative colour's channels may use in sp:
// the space's own and alpha.
func channelNames(sp values.Space) map[string]bool {
	allowed := map[string]bool{kwAlpha: true}
	for _, n := range values.Spaces[sp].Names {
		allowed[n] = true
	}

	return allowed
}

// readChannel reads one channel: a number, a percentage of pct, a hue
// (pct 0) in degrees, none, a channel's name among allowed, or a math
// function of them.
func readChannel(c Component, pct float64, allowed map[string]bool) (values.Channel, error) {
	switch c.Kind {
	case Number:
		return values.Channel{Form: values.ChannelNumber, Number: c.Num}, nil
	case Percentage:
		if pct == 0 {
			return values.Channel{}, fmt.Errorf("a hue takes no percentage")
		}
		return values.Channel{Form: values.ChannelNumber, Number: c.Num / 100 * pct}, nil
	case Ident:
		if isWord(c, kwNone) {
			return values.Channel{Form: values.ChannelNone}, nil
		}
		if name := strings.ToLower(c.Text); allowed[name] {
			return values.Channel{Form: values.ChannelNamed, Name: name}, nil
		}
	case Dimension, Function:
		return readChannelMath(c, pct, allowed)
	case EOF, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Whitespace, CDO, CDC, Colon, Semicolon, Comma,
		LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}

	return values.Channel{}, fmt.Errorf("bad colour channel %q", c.String())
}

// readChannelMath reads a channel written as a dimension or a math
// function: a number, a percentage of pct where pct is not a hue's 0, or
// an angle for a hue; the channels' names among allowed in it are bound
// when the colour is worked out, and the math must then work out to one
// value.
func readChannelMath(c Component, pct float64, allowed map[string]bool) (values.Channel, error) {
	if c.Kind == Function {
		c = withChannelNames(c, allowed)
	}
	d, err := dimOf(c)
	if err != nil {
		return values.Channel{}, fmt.Errorf("bad colour channel %q", c.String())
	}

	ch := values.Channel{Math: d, Pct: pct}
	switch {
	case d.Type() == typePercent && pct != 0:
		ch.Form = values.ChannelMathPct
		return ch, nil
	case d.Type() == typeNumber && !d.HasPercent():
		ch.Form = values.ChannelMath
	case d.Type() == typeAngle && pct == 0 && !d.HasPercent():
		ch.Form = values.ChannelMathAngle
	default:
		return values.Channel{}, fmt.Errorf("bad colour channel %q", c.String())
	}
	if !worksOut(d) {
		return values.Channel{}, fmt.Errorf("bad colour channel %q", c.String())
	}

	return ch, nil
}

// worksOut reports whether d, its channels' names bound and its units
// known, is one number: an anchor() in it is not.
func worksOut(d Dim) bool {
	probe := d.Bind(nil).Absolute(&Units{}) // a name unbound stands for 0
	_, ok := probe.Constant()

	return ok
}

// withChannelNames is c with the channels' names among allowed in it, at
// any depth, made the terms that stand for them (fnChannel); c itself
// where no name is allowed.
func withChannelNames(c Component, allowed map[string]bool) Component {
	if len(allowed) == 0 || len(c.Args) == 0 {
		return c
	}
	args := make([]Component, len(c.Args))
	for i, a := range c.Args {
		switch {
		case a.Kind == Ident:
			if name := strings.ToLower(a.Text); allowed[name] {
				named := Component{Token: Token{Kind: Ident, Pos: a.Pos, Text: name}}
				a = Component{Token: Token{Kind: Function, Pos: a.Pos, Text: fnChannel}, Args: []Component{named}}
			}
		case len(a.Args) > 0:
			a = withChannelNames(a, allowed)
		}
		args[i] = a
	}
	c.Args = args

	return c
}

// readLegacy reads rgb()'s and hsl()'s channels separated by commas:
// rgb()'s all numbers or all percentages, hsl()'s a hue then percentages,
// and an optional alpha.
func readLegacy(sp values.Space, toks []Component) (values.Function, error) {
	if !commasBetweenItems(toks) || len(toks) != 5 && len(toks) != 7 {
		return values.Function{}, fmt.Errorf("bad commas in colour")
	}
	info := values.Spaces[sp]
	f := values.Function{Space: sp, Scale: values.ChannelScale(sp)}
	var kinds [3]dimType
	for i := range 3 {
		t := toks[2*i]
		if isWord(t, kwNone) {
			return values.Function{}, fmt.Errorf("none can't be used with commas")
		}
		ch, err := readChannel(t, info.Pct[i]*f.Scale, nil)
		if err != nil {
			return values.Function{}, err
		}
		kinds[i] = typeNumber
		if d, derr := dimOf(t); derr == nil {
			kinds[i] = d.Type()
		}
		f.Channels[i] = ch
	}
	if sp == values.SRGB && (kinds[1] != kinds[0] || kinds[2] != kinds[0]) {
		return values.Function{}, fmt.Errorf("legacy channels must all be numbers or all percentages")
	}
	if sp == values.HSL && (kinds[1] != typePercent || kinds[2] != typePercent) {
		return values.Function{}, fmt.Errorf("legacy saturation and lightness are percentages")
	}
	if len(toks) == 7 {
		ch, err := readChannel(toks[6], 1, nil)
		if err != nil || ch.Form == values.ChannelNone {
			return values.Function{}, fmt.Errorf("bad alpha %q", toks[6].String())
		}
		f.Alpha = &ch
	}

	return f, nil
}

// readAlpha reads alpha(): a colour after from, in its own space, with
// the alpha after the slash, which it must have, where alpha names the
// colour's own.
func readAlpha(args []Component) (values.Expr, error) {
	toks := items(args)
	if len(toks) < 2 || !isWord(toks[0], "from") {
		return nil, fmt.Errorf("alpha() takes from and a colour")
	}
	origin, err := readColour(toks[1], true)
	if err != nil {
		return nil, fmt.Errorf("alpha(): %w", err)
	}
	rest := toks[2:]
	if len(rest) != 2 || !isSlash(rest[0]) {
		return nil, fmt.Errorf("alpha() takes a slash and an alpha after its colour")
	}
	ch, err := readChannel(rest[1], 1, map[string]bool{kwAlpha: true})
	if err != nil {
		return nil, fmt.Errorf("alpha(): %w", err)
	}

	return values.WithAlpha{Origin: origin, Alpha: ch}, nil
}

// readMix reads color-mix(): an interpolation method, in oklab when it is
// left out, then one colour or more, each with a percentage or not.
func readMix(args []Component) (values.Expr, error) {
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	sp, method := values.Oklab, 0
	head := items(parts[0])
	if len(head) > 0 && isWord(head[0], "in") {
		var err error
		sp, method, err = mixMethod(head)
		if err != nil {
			return nil, err
		}
		parts = parts[1:]
	}
	if len(parts) == 0 || len(items(parts[0])) == 0 {
		return nil, fmt.Errorf("color-mix() takes one colour or more")
	}

	m := values.Mix{Space: sp, Method: method, Parts: make([]values.Expr, len(parts))}
	pcts := make([]float64, len(parts))
	given := make([]bool, len(parts))
	for i, part := range parts {
		x, pct, has, err := readMixed(part)
		if err != nil {
			return nil, fmt.Errorf("color-mix(): %w", err)
		}
		m.Parts[i], pcts[i], given[i] = x, pct, has
	}
	m.Pcts = values.MixPercents(pcts, given)

	return m, nil
}

// readMixed reads one colour of color-mix() and its percentage, given or
// not.
func readMixed(part []Component) (values.Expr, float64, bool, error) {
	toks := items(part)
	switch len(toks) {
	case 1:
		x, err := readColour(toks[0], true)
		return x, 0, false, err
	case 2:
		c, pc := toks[0], toks[1]
		if isPercentage(c) {
			c, pc = pc, c
		}
		x, err := readColour(c, true)
		if err != nil {
			return nil, 0, false, err
		}
		pct, err := mixPercent(pc)
		return x, pct, true, err
	}

	return nil, 0, false, fmt.Errorf("expected a colour and a percentage, found %q", join(part))
}

// readContrast reads contrast-color(): one colour.
func readContrast(args []Component) (values.Expr, error) {
	toks := items(args)
	if len(toks) != 1 {
		return nil, fmt.Errorf("contrast-color() takes one colour")
	}
	x, err := readColour(toks[0], true)
	if err != nil {
		return nil, fmt.Errorf("contrast-color(): %w", err)
	}

	return values.Contrast{Of: x}, nil
}

// readLayers reads color-layers(): a blend mode or none, normal, then one
// colour or more, the first on top.
func readLayers(args []Component) (values.Expr, error) {
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	l := values.Layers{Mode: layerModes[kwNormal]}
	first := items(parts[0])
	if len(first) == 1 && first[0].Kind == Ident {
		if m, ok := layerModes[strings.ToLower(first[0].Text)]; ok {
			l.Mode = m
			parts = parts[1:]
		}
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("color-layers() takes one colour or more")
	}

	l.Parts = make([]values.Expr, len(parts))
	for i, part := range parts {
		toks := items(part)
		if len(toks) != 1 {
			return nil, fmt.Errorf("color-layers() takes colours, found %q", join(part))
		}
		x, err := readColour(toks[0], true)
		if err != nil {
			return nil, fmt.Errorf("color-layers(): %w", err)
		}
		l.Parts[i] = x
	}

	return l, nil
}

// legacyColourSyntax reports c, a colour function, written in a legacy
// syntax, rgb(), hsl() or hwb() with every channel and no origin, which
// computes in hexadecimal, as contrast-color() does.
func legacyColourSyntax(c Component) bool {
	return legacyColorFunction(strings.ToLower(c.Text)) && !hasWord(c.Args, kwNone, "from")
}

// readColourValue reads a colour longhand's value: currentcolor, auto
// where the longhand takes it, or a colour, read with nothing of the
// element; a colour written plain, a name or a hex, takes no tree. A
// value that is no colour reads as nothing, and computes as the
// transparent black an unreadable colour always did.
func readColourValue(auto bool) func(c Component) (values.ColourValue, bool) {
	return func(c Component) (values.ColourValue, bool) {
		switch {
		case isWord(c, kwCurrentColor):
			return values.ColourValue{Kind: values.ColourCurrent}, true
		case auto && isWord(c, "auto"):
			return values.ColourValue{Kind: values.ColourAuto}, true
		case c.Kind != Function && !isSystemColor(c):
			plain, err := plainColourOf(c)
			if err != nil {
				return values.ColourValue{}, false
			}
			return values.ColourValue{Kind: values.ColourPlain, Plain: plain, Name: colourNameOf(c)}, true
		}

		x, err := readColour(c, false)
		if err != nil {
			return values.ColourValue{}, false
		}
		modern := c.Kind == Function && !legacyColourSyntax(c) && !strings.EqualFold(c.Text, fnContrastColor)
		if p, fixed := x.(values.Plain); fixed {
			return values.ColourValue{Kind: values.ColourPlain, Plain: p.C, Modern: modern}, true
		}

		return values.ColourValue{Kind: values.ColourWritten, Expr: x, Modern: modern}, true
	}
}

// colourNameOf is the name c, a plain colour, gives it by, "" for none.
func colourNameOf(c Component) string {
	if c.Kind != Ident {
		return ""
	}

	return strings.ToLower(c.Text)
}

// isSystemColor reports whether c names a system colour, which the
// element's scheme decides.
func isSystemColor(c Component) bool {
	_, ok := systemColor(c, false)

	return ok
}

// colourLanguage is the language of a colour longhand: a colour read with
// nothing of the element, auto among its words when auto says so, written
// by its type.
func colourLanguage(auto bool) language[values.ColourValue] {
	return reads(one(readColourValue(auto)))
}
