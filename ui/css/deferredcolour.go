package css

import (
	"sort"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// deferred reports whether d holds math that waits for the element: a
// font-relative unit, in it or in a function it holds.
func deferred(d Dim) bool {
	if d.Em != 0 || d.Rem != 0 || d.rel != 0 {
		return true
	}
	for _, t := range d.terms {
		for _, a := range t.args {
			if deferred(a) {
				return true
			}
		}
	}
	return false
}

// legacySpaces are the legacy colour functions' spaces by name.
//
//nolint:gochecknoglobals // lookup table
var legacySpaces = map[string]space{
	fnRGB: spaceSRGB, fnRGBA: spaceSRGB, fnHSL: spaceHSL, fnHSLA: spaceHSL, fnHWB: spaceHWB,
}

// specifiedDeferred writes c, an rgb(), hsl() or hwb() colour whose
// channel holds math the element alone resolves, as the CSSOM serializes
// it specified: the modern form, every other channel a number as the
// function reads it, the alpha after a slash, the math as calc() of its
// terms in Chrome's order. False for a colour with nothing deferred.
func specifiedDeferred(c Component) (string, bool) {
	sp, ok := legacySpaces[strings.ToLower(c.Text)]
	if !ok {
		return "", false
	}
	channels, alpha, ok := legacyArgs(items(c.Args))
	if !ok {
		return "", false
	}

	parts := make([]string, 0, 3)
	waits := false
	for i, ch := range channels {
		text, waiting, readable := deferredChannel(ch, sp, i)
		if !readable {
			return "", false
		}
		waits = waits || waiting
		parts = append(parts, text)
	}
	written := legacyName(sp) + "(" + strings.Join(parts, " ")
	if alpha != nil {
		text, waiting, readable := deferredAlpha(*alpha)
		if !readable {
			return "", false
		}
		waits = waits || waiting
		if text != "" {
			written += " / " + text
		}
	}
	if !waits {
		return "", false
	}

	return written + ")", true
}

// legacyArgs splits a legacy colour function's arguments into its three
// channels and its alpha, nil without one: commas between them, or
// spaces with a slash before the alpha.
func legacyArgs(toks []Component) ([]Component, *Component, bool) {
	var parts [][]Component
	for _, part := range splitOn(toks, func(c Component) bool { return c.Kind == Comma }) {
		parts = append(parts, items(part))
	}
	if len(parts) > 1 {
		for _, part := range parts {
			if len(part) != 1 {
				return nil, nil, false
			}
		}
		channels := []Component{parts[0][0], parts[1][0], parts[2][0]}
		if len(parts) == 3 {
			return channels, nil, true
		}
		if len(parts) == 4 {
			return channels, &parts[3][0], true
		}
		return nil, nil, false
	}
	var alpha *Component
	n := len(toks)
	if n >= 2 && isSlash(toks[n-2]) {
		alpha = &toks[n-1]
		toks = toks[:n-2]
	}
	if len(toks) != 3 {
		return nil, nil, false
	}
	return toks, alpha, true
}

func legacyName(sp space) string {
	if sp == spaceSRGB {
		return fnRGB
	}
	return spaces[sp].fn
}

// deferredChannel writes channel i of a colour in sp: its math as calc()
// where it waits for the element, else the number the function reads,
// rgb()'s 0-255 and hsl()'s saturation held in their range.
func deferredChannel(c Component, sp space, i int) (string, bool, bool) {
	d, ok := channelDim(c)
	if !ok {
		return "", false, false
	}
	if deferred(d) {
		return "calc(" + mathText(d) + ")", true, true
	}
	v := d.value()
	if d.typ == typePercent {
		v = d.Resolve(100)
	}
	hue := sp != spaceSRGB && i == 0
	switch {
	case hue:
	case sp == spaceSRGB && d.typ == typePercent:
		v = min(max(v*255/100, 0), 255)
	case sp == spaceSRGB:
		v = min(max(v, 0), 255)
	case sp == spaceHSL && i == 1:
		v = max(v, 0)
	}
	return computedChannel(v, false), false, true
}

// deferredAlpha writes an alpha: its math as calc() where it waits for
// the element, else a number 0-1, "" for 1, as the CSSOM leaves it out.
func deferredAlpha(c Component) (string, bool, bool) {
	d, ok := channelDim(c)
	if !ok {
		return "", false, false
	}
	if deferred(d) {
		return "calc(" + mathText(d) + ")", true, true
	}
	v := d.value()
	if d.typ == typePercent {
		v = d.Resolve(100) / 100
	}
	v = min(max(v, 0), 1)
	if v == 1 {
		return "", false, true
	}
	return computedChannel(v, false), false, true
}

// channelDim is a channel as a dimension: a number, a percentage, an
// angle or a math function of them; false for anything else.
func channelDim(c Component) (Dim, bool) {
	switch c.Kind {
	case Number, Percentage, Dimension, Function:
		d, err := dimOf(c)
		return d, err == nil
	case EOF, Ident, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Whitespace, CDO, CDC, Colon, Semicolon,
		Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
	}
	return Dim{}, false
}

// mathText writes d as the terms of a calc(), in Chrome's order: its
// numbers, then its percentages, then its dimensions by unit, then its
// functions; a negative term subtracted.
func mathText(d Dim) string {
	parts := constantTexts(d)
	for _, t := range d.terms {
		parts = append(parts, deferredTermText(t))
	}
	if len(parts) == 0 {
		return "0"
	}

	var b strings.Builder
	for i, part := range parts {
		switch {
		case i == 0:
			b.WriteString(part)
		case strings.HasPrefix(part, "-"):
			b.WriteString(" - " + part[1:])
		default:
			b.WriteString(" + " + part)
		}
	}
	return b.String()
}

// constantTexts are d's constants as written in a calc(): a number, a
// percentage, then each dimension with its unit, alphabetically.
func constantTexts(d Dim) []string {
	var parts []string
	if d.Num != 0 {
		parts = append(parts, calcNumber(d.Num))
	}
	if d.Pct != 0 {
		parts = append(parts, calcNumber(d.Pct)+"%")
	}
	type unit struct {
		name string
		v    float64
	}
	units := []unit{{"deg", d.Deg}, {"em", d.Em}, {"px", d.Px}, {"rem", d.Rem}}
	for i, v := range d.Rel {
		units = append(units, unit{relUnitNames[i], v})
	}
	sort.Slice(units, func(i, j int) bool { return units[i].name < units[j].name })
	for _, u := range units {
		if u.v != 0 {
			parts = append(parts, calcNumber(u.v)+u.name)
		}
	}
	return parts
}

// deferredTermText writes one term of a calc() that waits for the
// element: a product in parentheses, its constant first; a function by
// its name, times its factor in parentheses where that is not 1.
func deferredTermText(t mathTerm) string {
	if t.op == computed.CalcMul {
		args := make([]string, 0, len(t.args))
		for _, a := range sortedFactors(t.args) {
			args = append(args, mathText(a))
		}
		return "(" + strings.Join(args, " * ") + ")"
	}
	name := mathOpName(t.op)
	args := make([]string, 0, len(t.args))
	for _, a := range t.args {
		args = append(args, mathText(a))
	}
	fn := name + "(" + strings.Join(args, ", ") + ")"
	if t.factor == 1 {
		return fn
	}
	return "(" + calcNumber(t.factor) + " * " + fn + ")"
}

// sortedFactors are a product's factors with the constants first, then
// those holding a function, as Chrome writes them.
func sortedFactors(args []Dim) []Dim {
	out := make([]Dim, len(args))
	copy(out, args)
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].terms) == 0 && len(out[j].terms) > 0 })
	return out
}

// mathOpName is the name of a math function, "calc" for an operation
// that is none.
func mathOpName(op computed.CalcOp) string {
	for name, candidate := range mathOps {
		if candidate == op {
			return name
		}
	}
	return fnCalc
}

// relUnitNames are the font and viewport units by their place in Dim.Rel.
//
//nolint:gochecknoglobals // fixed names
var relUnitNames = func() [relUnits]string {
	var names [relUnits]string
	for name, u := range relativeUnits {
		if names[u] == "" || len(name) < len(names[u]) || len(name) == len(names[u]) && name < names[u] {
			names[u] = name
		}
	}
	return names
}()
