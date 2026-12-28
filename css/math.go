package css

import (
	"fmt"
	"math"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// mathConstants are the numbers a math function may name.
//
//nolint:gochecknoglobals // lookup table
var mathConstants = map[string]float64{
	"e": math.E, "pi": math.Pi, "infinity": math.Inf(1), "-infinity": math.Inf(-1), "nan": math.NaN(),
}

// isMathConstant reports whether c is one of mathConstants.
func isMathConstant(c Component) bool {
	_, is := mathConstants[strings.ToLower(c.Text)]

	return c.Kind == Ident && is
}

// angleUnits are the angles in degrees.
//
//nolint:gochecknoglobals // lookup table
var angleUnits = map[string]float64{unitDeg: 1, "rad": 180 / math.Pi, "grad": 0.9, "turn": 360}

// roundings are round()'s strategies.
//
//nolint:gochecknoglobals // lookup table
var roundings = map[string]computed.CalcOp{
	"nearest": computed.CalcRoundNearest, "up": computed.CalcRoundUp, "down": computed.CalcRoundDown,
	"to-zero": computed.CalcRoundToZero,
}

//nolint:gochecknoglobals // lookup table
var mathOps = map[string]computed.CalcOp{
	fnMin: computed.CalcMin, fnMax: computed.CalcMax, "hypot": computed.CalcHypot, "mod": computed.CalcMod,
	"rem": computed.CalcRem, "abs": computed.CalcAbs, "sign": computed.CalcSign, "sin": computed.CalcSin,
	"cos": computed.CalcCos,
	"tan": computed.CalcTan, "asin": computed.CalcAsin, "acos": computed.CalcAcos, "atan": computed.CalcAtan,
	"atan2": computed.CalcAtan2, "pow": computed.CalcPow, "sqrt": computed.CalcSqrt, "exp": computed.CalcExp,
	"log": computed.CalcLog,
}

// fnChannel is the function the colour reader puts in a channel's math
// for each name of the origin's channels, its one argument the name: the
// term stands for a number bound when the colour is worked out. No text
// tokenizes to it, as no function name holds a NUL.
const fnChannel = "\x00channel"

// parseMath reads the math function name of args: calc(), the
// comparisons min(), max() and clamp(), the stepped round(), mod() and
// rem(), the trigonometric sin() to atan2(), the exponential pow() to
// exp(), and abs() and sign(), typed as CSS Values 4 types them.
func parseMath(name string, args []Component) (Dim, error) {
	switch name {
	case fnCalc:
		return parseCalc(args)
	case fnChannel:
		return values.ChannelName(args[0].Text), nil
	case "anchor", fnAnchorSize:
		return parseAnchor(name == fnAnchorSize, args)
	case computed.CalcSizeName:
		return sizeTerm(), nil
	}
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	op, ok := mathOps[name]
	switch {
	case name == fnClamp:
		return parseClamp(parts)
	case name == fnProgress:
		return parseProgress(parts)
	case name == fnRandom:
		return parseRandom(parts)
	case name == kwRound:
		op = computed.CalcRoundNearest
		if len(parts) > 0 {
			if p := trim(parts[0]); len(p) == 1 && p[0].Kind == Ident && !isMathConstant(p[0]) {
				if op, ok = roundings[strings.ToLower(p[0].Text)]; !ok {
					return Dim{}, fmt.Errorf("round() has no strategy %q", p[0].Text)
				}
				parts = parts[1:]
			}
		}
	case !ok:
		return Dim{}, fmt.Errorf("%s() is not supported here", name)
	}
	ds := make([]Dim, len(parts))
	for i, p := range parts {
		d, err := parseCalc(p)
		if err != nil {
			return Dim{}, fmt.Errorf("%s(): %w", name, err)
		}
		ds[i] = d
	}
	lo, hi := mathArity(op)
	if len(ds) < lo || hi > 0 && len(ds) > hi {
		return Dim{}, fmt.Errorf("%s() takes %s", name, arity(lo, hi))
	}
	typ := ds[0].Type()
	for _, d := range ds[1:] {
		if typ, ok = values.Unify(typ, d.Type()); !ok {
			return Dim{}, fmt.Errorf("%s() takes values of one type, found %s and %s", name, ds[0].Type(), d.Type())
		}
	}
	return typed(name, op, typ, ds)
}

// typed is op over ds, whose type is typ, typed as op makes it: a sign is
// a number, trigonometry takes angles in radians and gives degrees.
func typed(name string, op computed.CalcOp, typ dimType, ds []Dim) (Dim, error) {
	switch op {
	case computed.CalcRoundNearest, computed.CalcRoundUp, computed.CalcRoundDown, computed.CalcRoundToZero:
		if len(ds) == 1 && typ != typeNumber {
			return Dim{}, fmt.Errorf("round() of %s needs a step", typ)
		}
	case computed.CalcSign:
		typ = typeNumber
	case computed.CalcSin, computed.CalcCos, computed.CalcTan:
		switch typ {
		case typeAngle:
			ds[0] = ds[0].Scale(math.Pi / 180)
		case typeNumber:
		default:
			return Dim{}, fmt.Errorf("%s() takes an angle or a number, found %s", name, typ)
		}
		typ = typeNumber
	case computed.CalcAsin, computed.CalcAcos, computed.CalcAtan:
		if typ != typeNumber {
			return Dim{}, fmt.Errorf("%s() takes a number, found %s", name, typ)
		}
		return values.Node(op, typeAngle, ds...).Scale(180 / math.Pi), nil
	case computed.CalcAtan2:
		return values.Node(op, typeAngle, ds...).Scale(180 / math.Pi), nil
	case computed.CalcPow, computed.CalcSqrt, computed.CalcExp, computed.CalcLog:
		if typ != typeNumber {
			return Dim{}, fmt.Errorf("%s() takes numbers, found %s", name, typ)
		}
	case computed.CalcPush, computed.CalcScale, computed.CalcSum, computed.CalcMul, computed.CalcDiv, computed.CalcMin,
		computed.CalcMax, computed.CalcClamp,
		computed.CalcMod, computed.CalcRem, computed.CalcAbs, computed.CalcHypot,
		computed.CalcAnchor, computed.CalcAnchorSize, computed.CalcRandom:
	}
	return values.Node(op, typ, ds...), nil
}

// parseClamp reads clamp(): a minimum, a value and a maximum, the bounds
// none for no bound.
func parseClamp(parts [][]Component) (Dim, error) {
	if len(parts) != 3 {
		return Dim{}, fmt.Errorf("clamp() takes a minimum, a value and a maximum")
	}
	var ds [3]Dim
	none := [3]bool{}
	typ := dimType{}
	for i, p := range parts {
		if t := trim(p); i != 1 && len(t) == 1 && isWord(t[0], kwNone) {
			none[i] = true
			continue
		}
		d, err := parseCalc(p)
		if err != nil {
			return Dim{}, fmt.Errorf("clamp(): %w", err)
		}
		ds[i] = d
		if i == 1 {
			typ = d.Type()
		}
	}
	for i := range ds {
		if none[i] || i == 1 {
			continue
		}
		var ok bool
		if typ, ok = values.Unify(typ, ds[i].Type()); !ok {
			return Dim{}, fmt.Errorf("clamp() takes values of one type, found %s and %s", ds[1].Type(), ds[i].Type())
		}
	}
	v := ds[1]
	if !none[0] && !none[2] {
		return values.Node(computed.CalcClamp, typ, ds[:]...), nil
	}
	if !none[2] {
		v = values.Node(computed.CalcMin, typ, v, ds[2])
	}
	if !none[0] {
		v = values.Node(computed.CalcMax, typ, ds[0], v)
	}
	return v, nil
}

// parseProgress reads progress(value, start, end): where value stands
// from start to end, a number from 0 to 1.
func parseProgress(parts [][]Component) (Dim, error) {
	if len(parts) != 3 {
		return Dim{}, fmt.Errorf("progress() takes a value, a start and an end")
	}
	var ds [3]Dim
	for i, p := range parts {
		d, err := parseCalc(p)
		if err != nil {
			return Dim{}, fmt.Errorf("progress(): %w", err)
		}
		ds[i] = d
	}
	if _, ok := values.Unify(ds[0].Type(), ds[1].Type()); !ok {
		return Dim{}, fmt.Errorf("progress() takes values of one type, found %s and %s", ds[0].Type(), ds[1].Type())
	}
	if _, ok := values.Unify(ds[0].Type(), ds[2].Type()); !ok {
		return Dim{}, fmt.Errorf("progress() takes values of one type, found %s and %s", ds[0].Type(), ds[2].Type())
	}
	from, err := addDims(ds[0], ds[1], -1)
	if err != nil {
		return Dim{}, err
	}
	span, err := addDims(ds[2], ds[1], -1)
	if err != nil {
		return Dim{}, err
	}
	p, err := multiplyDims(from, span, true)
	if err != nil {
		return Dim{}, err
	}
	return values.Node(computed.CalcMax, typeNumber, values.Of(typeNumber, 0), values.Node(computed.CalcMin, typeNumber, p,
		values.Of(typeNumber, 1))), nil
}

// parseRandom reads random(fixed n, min, max, step), the form the
// cascade gives every random() on an element (randomKey): min, plus n of
// the way to max, or of the steps that fit there, as Chrome works it
// out: min where max is below it, NaN over an infinite range, min for an
// infinite step, and a step of zero or less no step. Bounds that wait for
// the element's units are kept as a term, folded once they are known
// (values.RandomTerm); random(key "…", …), the late path's form, keeps
// the key in the term for the element to answer (parseKeyedRandom).
func parseRandom(parts [][]Component) (Dim, error) {
	if len(parts) < 3 || len(parts) > 4 {
		return Dim{}, fmt.Errorf("random() takes a key, a minimum, a maximum and a step")
	}
	if key, keyed := randomKeyed(parts[0]); keyed {
		return parseKeyedRandom(key, parts[1:])
	}
	n, err := randomFixed(parts[0])
	if err != nil {
		return Dim{}, err
	}
	lo, err := parseCalc(parts[1])
	if err != nil {
		return Dim{}, fmt.Errorf("random(): %w", err)
	}
	hi, err := parseCalc(parts[2])
	if err != nil {
		return Dim{}, fmt.Errorf("random(): %w", err)
	}
	typ, ok := values.Unify(lo.Type(), hi.Type())
	if !ok {
		return Dim{}, fmt.Errorf("random() takes values of one type, found %s and %s", lo.Type(), hi.Type())
	}
	var step Dim
	stepped := len(parts) == 4
	if stepped {
		if step, err = parseCalc(parts[3]); err != nil {
			return Dim{}, fmt.Errorf("random(): %w", err)
		}
		if _, same := values.Unify(typ, step.Type()); !same {
			return Dim{}, fmt.Errorf("random()'s step is a value of its type")
		}
	}
	if lp, hp, pure := percentsOnly(lo, hi); pure {
		if sp, okS := percentOnly(step); stepped && okS {
			step = values.Of(typeNumber, sp)
		}
		out := lo
		out.Pct = randomValue(n, lp, hp, step, stepped)
		return out, nil
	}
	lv, okL := lo.Constant()
	hv, okH := hi.Constant()
	if okL && okH {
		return values.Of(typ, randomValue(n, lv, hv, step, stepped)), nil
	}
	if stepped && !steppable(lo, hi, step) {
		return Dim{}, fmt.Errorf("random()'s step is a known value of its type")
	}
	var stepTerm *Dim
	if stepped {
		stepTerm = &step
	}

	return values.RandomTerm(values.Random{N: n}, lo, hi, stepTerm), nil
}

// randomKeyed is the sharing key of a random() the element gives its
// number to, written key "…" by the late path (keyedRandoms); false for
// any other first argument.
func randomKeyed(part []Component) (string, bool) {
	key := items(part)
	if len(key) != 2 || !isWord(key[0], kwKey) || key[1].Kind != String {
		return "", false
	}

	return key[1].Text, true
}

// parseKeyedRandom reads a random() whose number the element gives: its
// bounds and its step as maths, into a term that waits for the element
// (values.RandomTerm).
func parseKeyedRandom(key string, parts [][]Component) (Dim, error) {
	lo, err := parseCalc(parts[0])
	if err != nil {
		return Dim{}, fmt.Errorf("random(): %w", err)
	}
	hi, err := parseCalc(parts[1])
	if err != nil {
		return Dim{}, fmt.Errorf("random(): %w", err)
	}
	typ, ok := values.Unify(lo.Type(), hi.Type())
	if !ok {
		return Dim{}, fmt.Errorf("random() takes values of one type, found %s and %s", lo.Type(), hi.Type())
	}
	var step *Dim
	if len(parts) == 3 {
		s, stepErr := parseCalc(parts[2])
		if stepErr != nil {
			return Dim{}, fmt.Errorf("random(): %w", stepErr)
		}
		if _, same := values.Unify(typ, s.Type()); !same {
			return Dim{}, fmt.Errorf("random()'s step is a value of its type")
		}
		if !steppable(lo, hi, s) {
			return Dim{}, fmt.Errorf("random()'s step is a known value of its type")
		}
		step = &s
	}

	return values.RandomTerm(values.Random{Key: key}, lo, hi, step), nil
}

// steppable reports whether a random() from lo to hi in steps of step has a
// range its step can count once the element's units are known: percentages
// alone, or no percentage in the range or the step; a step over a range
// only layout knows is refused, as the token path refused it.
func steppable(lo, hi, step Dim) bool {
	if _, _, pure := percentsOnly(lo, hi); pure {
		return true
	}
	span, ok := hi.Add(lo, -1)
	if !ok {
		return false
	}

	return !span.HasPercent() && !step.HasPercent()
}

// randomFixed is the number of random()'s key, fixed n, clamped to
// 0..1.
func randomFixed(part []Component) (float64, error) {
	key := trim(part)
	if len(key) < 2 || !isWord(key[0], kwFixed) {
		return 0, fmt.Errorf("random() is worked out on the element")
	}
	fixed, err := parseCalc(key[1:])
	if err != nil {
		return 0, fmt.Errorf("random(): %w", err)
	}
	n, known := fixed.Constant()
	if !known || fixed.Type() != typeNumber {
		return 0, fmt.Errorf("random()'s key is a number")
	}
	return min(max(n, 0), 1), nil
}

// percentsOnly are lo's and hi's percentages where each is one alone.
func percentsOnly(lo, hi Dim) (float64, float64, bool) {
	lp, okL := percentOnly(lo)
	hp, okH := percentOnly(hi)
	return lp, hp, okL && okH
}

// percentOnly is d's percentage where d is one alone.
func percentOnly(d Dim) (float64, bool) {
	if !d.HasPercent() || d.Px != 0 || d.Em != 0 || d.Rem != 0 || d.RelMask() != 0 || d.Num != 0 || d.Deg != 0 ||
		d.HasTerms() {
		return 0, false
	}
	return d.Pct, true
}

// randomValue is random()'s value at n between lo and hi, by step when
// stepped, as Chrome works it out.
func randomValue(n, lo, hi float64, step Dim, stepped bool) float64 {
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
	if stepped {
		sv, _ := step.Constant()
		switch {
		case math.IsNaN(sv):
			return math.NaN()
		case math.IsInf(sv, 1):
			return lo
		case sv > 0:
			steps := math.Floor((hi-lo)/sv + 1e-9)
			return lo + sv*math.Min(math.Floor(n*(steps+1)), steps)
		}
	}
	return lo + n*(hi-lo)
}

// mathArity is how many arguments op takes, hi 0 for any number.
func mathArity(op computed.CalcOp) (int, int) {
	switch op {
	case computed.CalcMin, computed.CalcMax, computed.CalcHypot:
		return 1, 0
	case computed.CalcRoundNearest, computed.CalcRoundUp, computed.CalcRoundDown, computed.CalcRoundToZero,
		computed.CalcLog:
		return 1, 2
	case computed.CalcMod, computed.CalcRem, computed.CalcAtan2, computed.CalcPow:
		return 2, 2
	case computed.CalcClamp:
		return 3, 3
	case computed.CalcPush, computed.CalcScale, computed.CalcSum, computed.CalcMul, computed.CalcDiv, computed.CalcAbs,
		computed.CalcSign, computed.CalcSin, computed.CalcCos, computed.CalcTan, computed.CalcAsin, computed.CalcAcos,
		computed.CalcAtan,
		computed.CalcSqrt, computed.CalcExp, computed.CalcAnchor, computed.CalcAnchorSize, computed.CalcRandom:
	}
	return 1, 1
}

func arity(lo, hi int) string {
	switch {
	case hi == 0:
		return fmt.Sprintf("%d argument or more", lo)
	case lo == 1 && hi == 1:
		return "one argument"
	case lo == hi:
		return fmt.Sprintf("%d arguments", lo)
	}
	return fmt.Sprintf("%d or %d arguments", lo, hi)
}
