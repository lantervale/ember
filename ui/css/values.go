package css

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// Dim is a length, percentage, number, angle or flex value as a sum of
// parts, the form a math function resolves to before layout:
// calc(100% - 2rem + 4px) is Pct 100, Rem -2, Px 4. A plain value has
// one part. Rel are the parts in the units a font or the viewport
// measures, and terms the math functions no sum of parts says, as min()
// or round() over a percentage. Angles are in degrees.
type Dim struct {
	Num, Px, Pct, Em, Rem, Fr, Deg float64
	Rel                            [relUnits]float64
	terms                          []mathTerm
	rel                            uint32
	typ                            dimType
	pct                            bool
}

// dimType is the type of a value as CSS Values 4 types math: the powers
// of its length, angle, time and percentage, all 0 for a number, or a
// flex value. A percentage added to a length or an angle takes its type.
// Times are in seconds, in Num.
type dimType struct {
	length, angle, time, percent int8
	flex                         bool
}

//nolint:gochecknoglobals // the types of the values a Dim may end as
var (
	typeNumber  = dimType{}
	typeLength  = dimType{length: 1}
	typeAngle   = dimType{angle: 1}
	typeTime    = dimType{time: 1}
	typePercent = dimType{percent: 1}
	typeFlex    = dimType{flex: true}
)

func (t dimType) times(o dimType, sign int8) dimType {
	return dimType{length: t.length + sign*o.length, angle: t.angle + sign*o.angle, time: t.time + sign*o.time,
		percent: t.percent + sign*o.percent}
}

// unify is the type of a sum of t and o, false when they can't be added.
func unify(t, o dimType) (dimType, bool) {
	switch {
	case t.flex || o.flex:
		return dimType{}, false
	case t == o:
		return t, true
	case t == typePercent && (o == typeLength || o == typeAngle):
		return o, true
	case o == typePercent && (t == typeLength || t == typeAngle):
		return t, true
	}
	return dimType{}, false
}

func (t dimType) String() string {
	switch t {
	case typeNumber:
		return "a number"
	case typeLength:
		return "a length"
	case typeAngle:
		return "an angle"
	case typeTime:
		return "a time"
	case typePercent:
		return "a percentage"
	case typeFlex:
		return "a flex value"
	}
	return "a product of units"
}

// mathTerm is factor times what op makes of args.
type mathTerm struct {
	factor float64
	op     computed.CalcOp
	args   []Dim
	// anchor is an anchor() or anchor-size() term's, whose args are its
	// fallback, if any.
	anchor computed.AnchorFn
	// name is the channel of a relative colour the term stands for, a
	// number bound when the colour is worked out (bind); "" for a function.
	name string
}

// channelName is a relative colour's channel, name, in a math function: a
// number bound when the colour is worked out on its origin.
func channelName(name string) Dim {
	return Dim{terms: []mathTerm{{factor: 1, name: name}}}
}

// bind is d with each channel's name made the number names gives it, at
// any depth, and the terms this leaves with every argument known worked
// out.
func (d Dim) bind(names map[string]float64) Dim {
	if len(d.terms) == 0 {
		return d
	}
	bound := d
	bound.terms = nil
	for _, t := range d.terms {
		if t.name != "" {
			bound.addValue(t.factor * names[t.name])
			continue
		}
		bound.terms = append(bound.terms, t)
	}

	return bound.folded(func(a Dim) Dim { return a.bind(names) })
}

// folded is d with each term's arguments made by f, and the terms this
// leaves with every argument known worked out; an anchor and a channel's
// name wait.
func (d Dim) folded(f func(Dim) Dim) Dim {
	terms := d.terms
	d.terms = nil
	for _, t := range terms {
		args := make([]Dim, len(t.args))
		vals := make([]float64, len(t.args))
		known := !isAnchor(t.op) && t.name == ""
		for i, a := range t.args {
			args[i] = f(a)
			var ok bool
			vals[i], ok = args[i].constant()
			known = known && ok
		}
		if !known {
			d.terms = append(d.terms, mathTerm{factor: t.factor, op: t.op, args: args, anchor: t.anchor, name: t.name})
			continue
		}
		d.addValue(t.factor * t.op.Apply(vals))
	}

	return d
}

// relUnit is a unit a font or the viewport measures.
type relUnit uint8

const (
	unitEx relUnit = iota
	unitCh
	unitCap
	unitIc
	unitLh
	unitRex
	unitRch
	unitRcap
	unitRic
	unitRlh
	unitVw
	unitVh
	unitVmin
	unitVmax
	unitCqw
	unitCqh
	unitCqmin
	unitCqmax
	relUnits
)

const (
	fontUnits      = 1<<(unitRlh+1) - 1
	viewportUnits  = 1<<unitVw | 1<<unitVh | 1<<unitVmin | 1<<unitVmax
	containerUnits = 1<<unitCqw | 1<<unitCqh | 1<<unitCqmin | 1<<unitCqmax
)

// relativeUnits are the units of Rel by name: the small, large and
// dynamic viewports are the one viewport, and the inline and block axes
// the horizontal and the vertical, a container's as the viewport's.
//
//nolint:gochecknoglobals // lookup table
var relativeUnits = func() map[string]relUnit {
	units := map[string]relUnit{"ex": unitEx, "ch": unitCh, "cap": unitCap, "ic": unitIc, "lh": unitLh,
		"rex": unitRex, "rch": unitRch, "rcap": unitRcap, "ric": unitRic, "rlh": unitRlh}
	for name, u := range map[string]relUnit{"vw": unitVw, "vh": unitVh, "vi": unitVw, "vb": unitVh,
		nameVmin: unitVmin, nameVmax: unitVmax} {
		for _, size := range []string{"", "s", "l", "d"} {
			units[size+name] = u
		}
	}
	for name, u := range map[string]relUnit{"cqw": unitCqw, "cqh": unitCqh, "cqi": unitCqw, "cqb": unitCqh,
		"cqmin": unitCqmin, "cqmax": unitCqmax} {
		units[name] = u
	}
	return units
}()

// Units are what the relative units of a Dim stand for, in points.
type Units struct {
	Em, Rem float64
	Rel     [relUnits]float64
}

// IsNumber reports whether d is a number no percentage is in.
func (d Dim) IsNumber() bool { return d.typ == typeNumber && !d.pct }

// HasPercent reports whether d depends on a percentage.
func (d Dim) HasPercent() bool { return d.pct }

// IsFlex reports whether d is a fr value.
func (d Dim) IsFlex() bool { return d.typ.flex }

// IsAngle reports whether d is an angle, a percentage in it or not.
func (d Dim) IsAngle() bool { return d.typ == typeAngle }

// value is d's part in the unit of its type: Px of a length, Deg of an
// angle, Num of the rest.
func (d Dim) value() float64 {
	switch d.typ {
	case typeLength:
		return d.Px
	case typeAngle:
		return d.Deg
	}
	return d.Num
}

func (d *Dim) addValue(v float64) {
	switch d.typ {
	case typeLength:
		d.Px += v
	case typeAngle:
		d.Deg += v
	default:
		d.Num += v
	}
}

// constant is d's value when nothing is left to resolve.
func (d Dim) constant() (float64, bool) {
	if d.pct || d.typ.flex || d.Em != 0 || d.Rem != 0 || d.rel != 0 || len(d.terms) > 0 {
		return 0, false
	}
	return d.value(), true
}

func dimValue(typ dimType, v float64) Dim {
	switch typ {
	case typeLength:
		return Dim{Px: v, typ: typ}
	case typeAngle:
		return Dim{Deg: v, typ: typ}
	}
	return Dim{Num: v, typ: typ}
}

func (d Dim) add(o Dim, sign float64) (Dim, error) {
	typ, ok := unify(d.typ, o.typ)
	if !ok {
		if d.typ.flex || o.typ.flex {
			return Dim{}, fmt.Errorf("fr can't be used in calc()")
		}
		return Dim{}, fmt.Errorf("calc() can't add %s to %s", o.typ, d.typ)
	}
	sum := Dim{
		Num: d.Num + sign*o.Num, Px: d.Px + sign*o.Px, Pct: d.Pct + sign*o.Pct,
		Em: d.Em + sign*o.Em, Rem: d.Rem + sign*o.Rem, Deg: d.Deg + sign*o.Deg,
		rel: d.rel | o.rel, typ: typ, pct: d.pct || o.pct,
	}
	if sum.rel != 0 {
		for i := range sum.Rel {
			sum.Rel[i] = d.Rel[i] + sign*o.Rel[i]
		}
	}
	if len(d.terms)+len(o.terms) > 0 {
		sum.terms = append(slices.Clone(d.terms), o.scale(sign).terms...)
	}
	return sum, nil
}

// scale is d times f. A part d doesn't have stays 0 when f is infinite,
// but a d that is 0 throughout is NaN times infinity or NaN.
func (d Dim) scale(f float64) Dim {
	finite := !math.IsInf(f, 0) && !math.IsNaN(f)
	if v, known := d.constant(); known && v == 0 && !finite {
		return dimValue(d.typ, math.NaN())
	}
	mul := func(v float64) float64 {
		if v == 0 && !finite {
			return v
		}
		return v * f
	}
	out := Dim{Num: mul(d.Num), Px: mul(d.Px), Pct: mul(d.Pct), Em: mul(d.Em), Rem: mul(d.Rem), Fr: mul(d.Fr),
		Deg: mul(d.Deg), rel: d.rel, typ: d.typ, pct: d.pct}
	if d.rel != 0 {
		for i := range d.Rel {
			out.Rel[i] = mul(d.Rel[i])
		}
	}
	if len(d.terms) > 0 {
		out.terms = slices.Clone(d.terms)
		for i := range out.terms {
			out.terms[i].factor *= f
		}
	}
	return out
}

// multiply is d times o, or divided by o, worked out at once when it can
// be.
func (d Dim) multiply(o Dim, divide bool) (Dim, error) {
	if d.typ.flex || o.typ.flex {
		return Dim{}, fmt.Errorf("fr can't be used in calc()")
	}
	sign, op := int8(1), computed.CalcMul
	if divide {
		sign, op = -1, computed.CalcDiv
	}
	typ := d.typ.times(o.typ, sign)
	ov, oc := o.constant()
	switch {
	case oc && o.typ == typeNumber && divide:
		return d.scale(1 / ov), nil
	case oc && o.typ == typeNumber:
		return d.scale(ov), nil
	}
	if dv, dc := d.constant(); dc && d.typ == typeNumber && !divide {
		return o.scale(dv), nil
	}
	return node(op, typ, d, o), nil
}

// node is op over args, of type typ: worked out at once when every
// argument is known, a term otherwise.
func node(op computed.CalcOp, typ dimType, args ...Dim) Dim {
	vals := make([]float64, len(args))
	known := true
	for i, a := range args {
		vals[i], known = a.constant()
		if !known {
			break
		}
	}
	if known {
		return dimValue(typ, op.Apply(vals))
	}
	out := Dim{terms: []mathTerm{{factor: 1, op: op, args: args}}, typ: typ}
	for _, a := range args {
		out.rel |= a.rel
		out.pct = out.pct || a.pct
	}
	return out
}

// Absolute resolves the relative units against u, leaving Px and Pct,
// and works out each math function no percentage is in.
func (d Dim) Absolute(u *Units) Dim {
	if d.Em != 0 || d.Rem != 0 {
		d.Px += d.Em*u.Em + d.Rem*u.Rem
		d.Em, d.Rem = 0, 0
	}
	if d.rel != 0 {
		for i, n := range d.Rel {
			if n != 0 {
				d.Px += n * u.Rel[i]
			}
		}
		d.Rel, d.rel = [relUnits]float64{}, 0
	}
	if len(d.terms) == 0 {
		return d
	}

	return d.folded(func(a Dim) Dim { return a.Absolute(u) })
}

// Resolve returns d against basis, what 100% stands for, NaN and
// infinities left as they are. The relative units must be resolved
// first (Absolute).
func (d Dim) Resolve(basis float64) float64 {
	v := d.value()
	if d.Pct != 0 {
		v += d.Pct * basis / 100
	}
	for _, t := range d.terms {
		if t.name != "" {
			continue // a channel's name not bound stands for 0
		}
		vals := make([]float64, len(t.args))
		for i, a := range t.args {
			vals[i] = a.Resolve(basis)
		}
		if isAnchor(t.op) {
			if len(vals) > 0 {
				v += t.factor * vals[0]
			}
			continue
		}
		v += t.factor * t.op.Apply(vals)
	}
	return v
}

func isAnchor(op computed.CalcOp) bool {
	return op == computed.CalcAnchor || op == computed.CalcAnchorSize
}

// anchors reports whether d holds an anchor() and an anchor-size().
func (d Dim) anchors() (bool, bool) {
	anchor, size := false, false
	for _, t := range d.terms {
		anchor = anchor || t.op == computed.CalcAnchor
		size = size || t.op == computed.CalcAnchorSize
		for _, a := range t.args {
			x, y := a.anchors()
			anchor, size = anchor || x, size || y
		}
	}
	return anchor, size
}

// absoluteUnits are the absolute lengths in CSS pixels.
//
//nolint:gochecknoglobals // lookup table
var absoluteUnits = map[string]float64{"px": 1, "in": 96, "cm": 96 / 2.54, "mm": 96 / 25.4, "q": 96 / 101.6,
	"pt": 96.0 / 72, "pc": 16}

// parseDim reads one component as a length, percentage, number, angle or
// flex value, math functions included.
func parseDim(c Component) (Dim, error) {
	d, err := dimOf(c)
	if err != nil {
		return Dim{}, err
	}
	switch d.typ {
	case typeNumber, typeLength, typeAngle, typePercent, typeFlex:
		return d, nil
	}
	return Dim{}, fmt.Errorf("%s() makes %s", c.Text, d.typ)
}

// dimOf is parseDim without the check that the value ends as one type, a
// part of a math function.
func dimOf(c Component) (Dim, error) {
	switch c.Kind {
	case Number:
		return Dim{Num: c.Num}, nil
	case Percentage:
		return Dim{Pct: c.Num, typ: typePercent, pct: true}, nil
	case Dimension:
		unit := strings.ToLower(c.Unit)
		if px, ok := absoluteUnits[unit]; ok {
			return Dim{Px: c.Num * px, typ: typeLength}, nil
		}
		if deg, ok := angleUnits[unit]; ok {
			return Dim{Deg: c.Num * deg, typ: typeAngle}, nil
		}
		switch unit {
		case "s":
			return Dim{Num: c.Num, typ: typeTime}, nil
		case "ms":
			return Dim{Num: c.Num / 1000, typ: typeTime}, nil
		case "em":
			return Dim{Em: c.Num, typ: typeLength}, nil
		case unitRem:
			return Dim{Rem: c.Num, typ: typeLength}, nil
		case "fr":
			return Dim{Fr: c.Num, typ: typeFlex}, nil
		}
		if u, ok := relativeUnits[unit]; ok {
			d := Dim{rel: 1 << u, typ: typeLength}
			d.Rel[u] = c.Num
			return d, nil
		}
		return Dim{}, fmt.Errorf("unit %q is not supported", c.Unit)
	case Function:
		return parseMath(strings.ToLower(c.Text), c.Args)
	case EOF, Ident, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Whitespace, CDO, CDC, Colon, Semicolon,
		Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}
	return Dim{}, fmt.Errorf("expected a length, found %q", c.String())
}

func parseCalc(args []Component) (Dim, error) {
	cp := calcParser{cs: trim(args)}
	if len(cp.cs) == 0 {
		return Dim{}, fmt.Errorf("calc() is empty")
	}
	d, err := cp.sum()
	if err != nil {
		return Dim{}, err
	}
	if cp.i < len(cp.cs) {
		return Dim{}, fmt.Errorf("unexpected %q in calc()", cp.cs[cp.i].String())
	}
	return d, nil
}

type calcParser struct {
	cs []Component
	i  int
}

func (p *calcParser) space() bool {
	saw := false
	for p.i < len(p.cs) && p.cs[p.i].Kind == Whitespace {
		p.i++
		saw = true
	}
	return saw
}

func (p *calcParser) sum() (Dim, error) {
	d, err := p.product()
	if err != nil {
		return Dim{}, err
	}
	for {
		start := p.i
		before := p.space()
		if p.i >= len(p.cs) || p.cs[p.i].Kind != Delim || p.cs[p.i].Text != "+" && p.cs[p.i].Text != "-" {
			p.i = start
			return d, nil
		}
		op := p.cs[p.i].Text
		p.i++
		if !before || !p.space() {
			return Dim{}, fmt.Errorf("calc() needs spaces around %q", op)
		}
		var o Dim
		if o, err = p.product(); err != nil {
			return Dim{}, err
		}
		sign := 1.0
		if op == "-" {
			sign = -1
		}
		if d, err = d.add(o, sign); err != nil {
			return Dim{}, err
		}
	}
}

func (p *calcParser) product() (Dim, error) {
	d, err := p.value()
	if err != nil {
		return Dim{}, err
	}
	for {
		start := p.i
		p.space()
		if p.i >= len(p.cs) || p.cs[p.i].Kind != Delim || p.cs[p.i].Text != "*" && p.cs[p.i].Text != "/" {
			p.i = start
			return d, nil
		}
		op := p.cs[p.i].Text
		p.i++
		p.space()
		var o Dim
		if o, err = p.value(); err != nil {
			return Dim{}, err
		}
		if d, err = d.multiply(o, op == "/"); err != nil {
			return Dim{}, err
		}
	}
}

func (p *calcParser) value() (Dim, error) {
	if p.i >= len(p.cs) {
		return Dim{}, fmt.Errorf("calc() ends too early")
	}
	c := p.cs[p.i]
	p.i++
	if c.Kind == LParen {
		return parseCalc(c.Args)
	}
	if v, ok := mathConstants[strings.ToLower(c.Text)]; ok && c.Kind == Ident {
		return Dim{Num: v}, nil
	}
	d, err := dimOf(c)
	if err == nil && d.IsFlex() {
		return Dim{}, fmt.Errorf("fr can't be used in calc()")
	}
	return d, err
}

// Color is a colour in sRGB, each channel 0–1, alpha not premultiplied.
type Color struct {
	R, G, B, A float64
}

func (c Color) String() string {
	if c.A >= 1 {
		return fmt.Sprintf("rgb(%d, %d, %d)", eightBit(c.R), eightBit(c.G), eightBit(c.B))
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", eightBit(c.R), eightBit(c.G), eightBit(c.B), trimFloat(c.A))
}

// eightBit is the channel v, 0 to 1, in 0 to 255, a half rounded up as
// Chrome rounds it, even when float arithmetic left it a hair under: a
// turn through hsl() or hwb() leaves 127.5 at 127.4999999.
func eightBit(v float64) int {
	scaled := v * 255
	settled := math.Round(scaled*1e6) / 1e6

	return int(math.Round(settled))
}

func trimFloat(v float64) string {
	s := fmt.Sprintf("%.3f", v)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// parseColor reads a colour: hex, a named colour, transparent, a colour
// function of any space (rgb(), hsl(), hwb(), lab(), lch(), oklab(),
// oklch(), color()), relative to another colour or not, color-mix(), or
// a system colour or light-dark(), both as in the light scheme: the
// cascade resolves them in the element's first (inScheme). currentcolor
// alone is the caller's to handle; inside a function it is black here,
// the element's colour where the cascade reads it (colorIn).
func parseColor(c Component) (Color, error) { return colorIn(c, nil) }

// plainColor reads a colour that is no function.
func plainColor(c Component) (Color, error) {
	switch c.Kind {
	case Hash:
		return parseHex(c.Text)
	case Ident:
		if strings.EqualFold(c.Text, "transparent") {
			return Color{}, nil
		}
		if v, ok := named[strings.ToLower(c.Text)]; ok {
			return Color{float64(v>>16) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255, 1}, nil
		}
		if sys, ok := systemColor(c, false); ok {
			return sys, nil
		}
		return Color{}, fmt.Errorf("unknown colour %q", c.Text)
	case Function:
		return Color{}, fmt.Errorf("%s() colours are not supported", c.Text)
	case EOF, AtKeyword, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace, CDO, CDC,
		Colon, Semicolon, Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}
	return Color{}, fmt.Errorf("expected a colour, found %q", c.String())
}

func parseHex(s string) (Color, error) {
	v := [4]float64{3: 1}
	switch len(s) {
	case 3, 4:
		for i, r := range s {
			if !isHex(r) {
				return Color{}, fmt.Errorf("bad hex colour #%s", s)
			}
			v[i] = float64(hexVal(r)*17) / 255
		}
	case 6, 8:
		for i := 0; i < len(s); i += 2 {
			a, b := rune(s[i]), rune(s[i+1])
			if !isHex(a) || !isHex(b) {
				return Color{}, fmt.Errorf("bad hex colour #%s", s)
			}
			v[i/2] = float64(hexVal(a)*16+hexVal(b)) / 255
		}
	default:
		return Color{}, fmt.Errorf("bad hex colour #%s", s)
	}
	return Color{v[0], v[1], v[2], v[3]}, nil
}

// angle reads an angle in degrees: 0, an angle or a math function of
// angles, its relative units, if any, of nothing.
func angle(c Component) (float64, error) {
	if c.Kind == Number && c.Num == 0 {
		return 0, nil
	}
	d, err := parseDim(c)
	if err != nil || d.typ != typeAngle || d.pct {
		return 0, fmt.Errorf("expected an angle, found %q", c.String())
	}
	return float64(computed.Finite(d.Absolute(&Units{}).Resolve(0), math.MaxFloat32)), nil
}

// duration reads a time in seconds: a time in s or ms, or a math
// function of times.
func duration(c Component) (float64, error) {
	if c.Kind == Dimension || c.Kind == Function {
		if d, err := dimOf(c); err == nil && d.typ == typeTime && !d.pct {
			if v, ok := d.constant(); ok {
				return v, nil
			}
		}
	}
	return 0, fmt.Errorf("expected a time in s or ms, found %q", c.String())
}

func clamp01(v float64) float64 { return min(max(v, 0), 1) }
