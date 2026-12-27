// Package values is the maths of a style value: Dim, a length,
// percentage, number, angle, time or flex value as a sum of parts and
// the math functions left on them, the units of an element it is worked
// out in, and the code layout evaluates; Colour, a colour in a space, the
// spaces, their conversions and the mixing; and Expr, the tree a written
// colour is read into once and worked out on each element. It holds no
// token and writes no text: the language reads a value out of its text
// and writes it back (decision 0299).
package values

import (
	"math"
	"slices"

	"github.com/lantervale/ember/internal/computed"
)

// Dim is a length, percentage, number, angle or flex value as a sum of
// parts, the form a math function resolves to before layout:
// calc(100% - 2rem + 4px) is Pct 100, Rem -2, Px 4. A plain value has
// one part. Rel are the parts in the units a font or the viewport
// measures, and the terms the math functions no sum of parts says, as
// min() or round() over a percentage. Angles are in degrees.
type Dim struct {
	Num, Px, Pct, Em, Rem, Fr, Deg float64
	Rel                            [RelUnits]float64
	terms                          []term
	rel                            uint32
	typ                            Type
	pct                            bool
}

// Type is the type of a value as CSS Values 4 types math: the powers of
// its length, angle, time, resolution and percentage, all 0 for a number,
// or a flex value. A percentage added to a length or an angle takes its
// type. Times are in seconds and resolutions in dppx, in Num.
type Type struct {
	length, angle, time, resolution, percent int8
	flex                                     bool
}

// The types a Dim may end as.
//
//nolint:gochecknoglobals // the types, fixed
var (
	Number     = Type{}
	Length     = Type{length: 1}
	Angle      = Type{angle: 1}
	Time       = Type{time: 1}
	Resolution = Type{resolution: 1}
	Percent    = Type{percent: 1}
	Flex       = Type{flex: true}
)

// Times is the type of a product of t and o, or of a quotient for sign
// -1.
func (t Type) Times(o Type, sign int8) Type {
	return Type{
		length:     t.length + sign*o.length,
		angle:      t.angle + sign*o.angle,
		time:       t.time + sign*o.time,
		resolution: t.resolution + sign*o.resolution,
		percent:    t.percent + sign*o.percent,
	}
}

// Unify is the type of a sum of t and o, false when they can't be added.
func Unify(t, o Type) (Type, bool) {
	switch {
	case t.flex || o.flex:
		return Type{}, false
	case t == o:
		return t, true
	case t == Percent && (o == Length || o == Angle):
		return o, true
	case o == Percent && (t == Length || t == Angle):
		return t, true
	}

	return Type{}, false
}

func (t Type) String() string {
	switch t {
	case Number:
		return "a number"
	case Length:
		return "a length"
	case Angle:
		return "an angle"
	case Time:
		return "a time"
	case Resolution:
		return "a resolution"
	case Percent:
		return "a percentage"
	case Flex:
		return "a flex value"
	}

	return "a product of units"
}

// term is factor times what op makes of args.
type term struct {
	factor float64
	op     computed.CalcOp
	args   []Dim
	// anchor is an anchor() or anchor-size() term's, whose args are its
	// fallback, if any.
	anchor computed.AnchorFn
	// name is the channel of a relative colour the term stands for, a
	// number bound when the colour is worked out (Bind); "" for a function.
	name string
	// random is a random() term's number, or the key the element answers
	// it for; nil for any other term.
	random *Random
}

// Random is what a random() term draws its value from: N, its number in
// [0, 1), where Key is ""; else the key of the sharing it is part of, whose
// number the element gives (Units.Random).
type Random struct {
	N   float64
	Key string
}

// Term is one math function of a Dim as the language reads it to write
// it: Factor times what Op makes of Args; an anchor's function; a
// channel's name a relative colour binds.
type Term struct {
	Factor float64
	Op     computed.CalcOp
	Args   []Dim
	Anchor computed.AnchorFn
	Name   string
}

// Terms are d's math functions, in order, for the language to write.
func (d Dim) Terms() []Term {
	if len(d.terms) == 0 {
		return nil
	}
	out := make([]Term, len(d.terms))
	for i, t := range d.terms {
		out[i] = Term{Factor: t.factor, Op: t.op, Args: t.args, Anchor: t.anchor, Name: t.name}
	}

	return out
}

// HasTerms reports whether d has a math function left on its parts.
func (d Dim) HasTerms() bool { return len(d.terms) > 0 }

// RelUnit is a unit a font, the viewport or a container measures.
type RelUnit uint8

// The relative units, in Rel's order.
const (
	UnitEx RelUnit = iota
	UnitCh
	UnitCap
	UnitIc
	UnitLh
	UnitRex
	UnitRch
	UnitRcap
	UnitRic
	UnitRlh
	UnitVw
	UnitVh
	UnitVmin
	UnitVmax
	UnitVi
	UnitVb
	UnitCqw
	UnitCqh
	UnitCqmin
	UnitCqmax
	RelUnits
)

// The relative units by what measures them, as masks of RelMask.
const (
	FontUnits      = 1<<(UnitRlh+1) - 1
	ViewportUnits  = 1<<UnitVw | 1<<UnitVh | 1<<UnitVmin | 1<<UnitVmax | 1<<UnitVi | 1<<UnitVb
	ContainerUnits = 1<<UnitCqw | 1<<UnitCqh | 1<<UnitCqmin | 1<<UnitCqmax
)

// RelativeUnits are the units of Rel by name: the small, large and
// dynamic viewports are the one viewport, and a container's inline and block
// axes the horizontal and the vertical.
//
//nolint:gochecknoglobals // lookup table
var RelativeUnits = func() map[string]RelUnit {
	units := map[string]RelUnit{"ex": UnitEx, "ch": UnitCh, "cap": UnitCap, "ic": UnitIc, "lh": UnitLh,
		"rex": UnitRex, "rch": UnitRch, "rcap": UnitRcap, "ric": UnitRic, "rlh": UnitRlh}
	for name, u := range map[string]RelUnit{"vw": UnitVw, "vh": UnitVh, "vi": UnitVi, "vb": UnitVb,
		"vmin": UnitVmin, "vmax": UnitVmax} {
		for _, size := range []string{"", "s", "l", "d"} {
			units[size+name] = u
		}
	}
	for name, u := range map[string]RelUnit{"cqw": UnitCqw, "cqh": UnitCqh, "cqi": UnitCqw, "cqb": UnitCqh,
		"cqmin": UnitCqmin, "cqmax": UnitCqmax} {
		units[name] = u
	}

	return units
}()

// Units are what the relative units of a Dim stand for, in points, and
// Random what gives a random() term's key its number, the element; nil
// where no term needs the element, which leaves such a term as it is.
type Units struct {
	Em, Rem float64
	Rel     [RelUnits]float64
	Random  RandomSource
}

// RandomSource gives a random() term's sharing key its number in [0, 1):
// the ctx of the element is one, held as it is, so working a term out
// allocates nothing for it.
type RandomSource interface {
	RandomNumber(key string) float64
}

// Num is the number n.
func Num(n float64) Dim { return Dim{Num: n} }

// Pct is the percentage p.
func Pct(p float64) Dim { return Dim{Pct: p, typ: Percent, pct: true} }

// Pixels is a length of px CSS pixels.
func Pixels(px float64) Dim { return Dim{Px: px, typ: Length} }

// Degrees is an angle of deg degrees.
func Degrees(deg float64) Dim { return Dim{Deg: deg, typ: Angle} }

// Seconds is a time of s seconds.
func Seconds(s float64) Dim { return Dim{Num: s, typ: Time} }

// Resolutions is a resolution of dppx device pixels a CSS pixel.
func Resolutions(dppx float64) Dim { return Dim{Num: dppx, typ: Resolution} }

// Ems is a length of n em.
func Ems(n float64) Dim { return Dim{Px: zeroOf(n), Em: n, typ: Length} }

// Rems is a length of n rem.
func Rems(n float64) Dim { return Dim{Px: zeroOf(n), Rem: n, typ: Length} }

// Flexes is a flex value of n fr.
func Flexes(n float64) Dim { return Dim{Fr: n, typ: Flex} }

// zeroOf is 0 with the sign of n where n is a zero: the pixels a length of n in a unit
// not known yet comes to, so that 1 / sign(-0em) is an infinity below 0.
func zeroOf(n float64) float64 {
	if n == 0 {
		return n
	}

	return 0
}

// Relative is a length of n in the relative unit u.
func Relative(u RelUnit, n float64) Dim {
	d := Dim{Px: zeroOf(n), rel: 1 << u, typ: Length}
	d.Rel[u] = n

	return d
}

// Of is v in the unit of typ: Px of a length, Deg of an angle, Num of
// the rest.
func Of(typ Type, v float64) Dim {
	switch typ {
	case Length:
		return Dim{Px: v, typ: typ}
	case Angle:
		return Dim{Deg: v, typ: typ}
	}

	return Dim{Num: v, typ: typ}
}

// As is d taken as typ, its parts as they are: the number 0 as a length
// of nothing.
func (d Dim) As(typ Type) Dim {
	d.typ = typ

	return d
}

// Type is d's type.
func (d Dim) Type() Type { return d.typ }

// IsNumber reports whether d is a number no percentage is in.
func (d Dim) IsNumber() bool { return d.typ == Number && !d.pct }

// HasPercent reports whether a percentage is in d, of anything.
func (d Dim) HasPercent() bool { return d.pct }

// IsFlex reports whether d is a flex value.
func (d Dim) IsFlex() bool { return d.typ.flex }

// IsAngle reports whether d is an angle, a percentage in it or not.
func (d Dim) IsAngle() bool { return d.typ == Angle }

// RelMask is the relative units in d, one bit each in Rel's order.
func (d Dim) RelMask() uint32 { return d.rel }

// Value is d's part in the unit of its type: Px of a length, Deg of an
// angle, Num of the rest.
func (d Dim) Value() float64 {
	switch d.typ {
	case Length:
		return d.Px
	case Angle:
		return d.Deg
	}

	return d.Num
}

// addValue adds v to d's part in the unit of its type. A part of 0 is one d does not
// have, so a v of -0 keeps its sign.
func (d *Dim) addValue(v float64) {
	if before := d.Value(); before != 0 {
		v += before
	}

	d.setValue(v)
}

func (d *Dim) setValue(v float64) {
	switch d.typ {
	case Length:
		d.Px = v
	case Angle:
		d.Deg = v
	default:
		d.Num = v
	}
}

// Constant is d's value when nothing is left to resolve.
func (d Dim) Constant() (float64, bool) {
	if d.pct || d.typ.flex || d.Em != 0 || d.Rem != 0 || d.rel != 0 || len(d.terms) > 0 {
		return 0, false
	}

	return d.Value(), true
}

// ConstantPct is d's percentage when it is one and nothing else.
func (d Dim) ConstantPct() (float64, bool) {
	if len(d.terms) > 0 || d.Px != 0 || d.Num != 0 || d.Deg != 0 {
		return 0, false
	}

	return d.Pct, true
}

// Deferred reports whether d holds math that waits for the element: a
// font-relative unit, in it or in a function it holds.
func (d Dim) Deferred() bool {
	if d.Em != 0 || d.Rem != 0 || d.rel != 0 {
		return true
	}
	for _, t := range d.terms {
		for _, a := range t.args {
			if a.Deferred() {
				return true
			}
		}
	}

	return false
}

// waitsForChannel reports whether d holds a channel's name not bound yet,
// in it or in a function it holds.
func (d Dim) waitsForChannel() bool {
	for _, t := range d.terms {
		if t.name != "" || slices.ContainsFunc(t.args, Dim.waitsForChannel) {
			return true
		}
	}

	return false
}

// Anchors reports whether d holds an anchor() and an anchor-size().
func (d Dim) Anchors() (bool, bool) {
	anchor, size := false, false
	for _, t := range d.terms {
		anchor = anchor || t.op == computed.CalcAnchor
		size = size || t.op == computed.CalcAnchorSize
		for _, a := range t.args {
			x, y := a.Anchors()
			anchor, size = anchor || x, size || y
		}
	}

	return anchor, size
}

func isAnchor(op computed.CalcOp) bool {
	return op == computed.CalcAnchor || op == computed.CalcAnchorSize
}

// RandomTerm is random() of r between lo and hi, by step where given: a
// value of the bounds' type, worked out at once when its number and its
// bounds are known, a term otherwise, which Absolute works out on the
// element (Units.Random) and Resolve against what its percentages stand
// for. The bounds are of one type, the step too: the language checks it.
func RandomTerm(r Random, lo, hi Dim, step *Dim) Dim {
	typ, _ := Unify(lo.typ, hi.typ)
	args := []Dim{lo, hi}
	if step != nil {
		args = append(args, *step)
	}
	t := term{factor: 1, op: computed.CalcRandom, args: args, random: &r}
	out := Dim{typ: typ}
	for _, a := range args {
		out.rel |= a.rel
		out.pct = out.pct || a.pct
	}
	if folded, known := randomFolded(t, out.typ); known {
		return folded
	}
	out.terms = []term{t}

	return out
}

// randomFolded is what a random() term of type typ works out to once its
// number is known: its value where its bounds and step are constants; a
// percentage where each is a percentage alone, as Chrome keeps
// random(10%, 50%) a percentage; else, with no step and nothing that waits
// for the element's units or an origin's channel, the minimum plus the
// number of the way to the maximum, a sum of lengths and percentages for
// layout to finish; false where the number, a unit, a channel or a step's
// range waits.
func randomFolded(t term, typ Type) (Dim, bool) {
	if t.random == nil || t.random.Key != "" {
		return Dim{}, false
	}
	n := t.random.N
	vals := make([]float64, len(t.args))
	constant := true
	for i, a := range t.args {
		var ok bool
		vals[i], ok = a.Constant()
		constant = constant && ok
	}
	if constant {
		return Of(typ, randomValue(n, vals)), true
	}
	for _, a := range t.args {
		if a.Deferred() || a.waitsForChannel() {
			return Dim{}, false
		}
	}
	percents := make([]float64, len(t.args))
	pure := true
	for i, a := range t.args {
		var ok bool
		percents[i], ok = a.ConstantPct()
		pure = pure && ok
	}
	if pure {
		return Pct(randomValue(n, percents)), true
	}
	if len(t.args) != 2 {
		return Dim{}, false
	}
	span, ok := t.args[1].Add(t.args[0], -1)
	if !ok {
		return Dim{}, false
	}
	sum, ok := t.args[0].Add(span.Scale(n), 1)

	return sum, ok
}

// randomValue is random() at n between the first two of vals, by the
// third where there is one, as Chrome works it out: the minimum where the
// maximum is below it, NaN over an infinite range or for a NaN step, the
// minimum for an infinite step, and a step of zero or less no step.
func randomValue(n float64, vals []float64) float64 {
	lo, hi := vals[0], vals[1]
	switch {
	case math.IsNaN(lo) || math.IsNaN(hi):
		return math.NaN()
	case hi < lo:
		return lo
	case lo == hi:
		return lo
	case math.IsInf(hi-lo, 0):
		return math.NaN()
	}
	if len(vals) == 3 {
		step := vals[2]
		switch {
		case math.IsNaN(step):
			return math.NaN()
		case math.IsInf(step, 1):
			return lo
		case step > 0:
			steps := math.Floor((hi-lo)/step + 1e-9)
			return lo + step*math.Min(math.Floor(n*(steps+1)), steps)
		}
	}

	return lo + n*(hi-lo)
}

// AnchorTerm is anchor() or anchor-size() of fn, a length-percentage,
// falling back to fallback where given.
func AnchorTerm(fn computed.AnchorFn, size bool, fallback *Dim) Dim {
	t := term{factor: 1, op: computed.CalcAnchor, anchor: fn}
	if size {
		t.op = computed.CalcAnchorSize
	}
	out := Dim{typ: Length, pct: true}
	if fallback != nil {
		t.args = []Dim{*fallback}
		out.rel = fallback.rel
	}
	out.terms = []term{t}

	return out
}

// SizeTerm is the size of a calc-size() as a term of its calculation.
func SizeTerm() Dim {
	t := term{factor: 1, op: computed.CalcAnchorSize, anchor: computed.AnchorFn{Size: true,
		Name: computed.CalcSizeName}}

	return Dim{typ: Length, pct: true, terms: []term{t}}
}

// VariableName is the variable name, "--" included, standing for its length in a value
// that is only written, as var().
func VariableName(name string) Dim {
	return Dim{typ: Length, terms: []term{{factor: 1, name: name}}}
}

// ChannelName is a relative colour's channel, name, in a math function: a
// number bound when the colour is worked out on its origin.
func ChannelName(name string) Dim {
	return Dim{terms: []term{{factor: 1, name: name}}}
}
