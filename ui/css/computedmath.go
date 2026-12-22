package css

import (
	"math"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// mathValueText writes c, a math function, as getComputedStyle reads a
// computed value of it, simplified as Chrome simplifies a calculation tree:
// a value worked out to a number, a length or a percentage sum, the
// functions that wait for a percentage kept with their arguments worked
// out. false where c is no math function this writes.
func (x *ctx) mathValueText(name string, c Component) (string, bool) {
	if c.Kind != Function || !computedMath(c.Text) {
		return "", false
	}
	d, err := parseDim(c)
	if err != nil {
		return "", false
	}
	d = d.Absolute(x.units(&d))
	if anchored, _ := d.anchors(); anchored || d.IsFlex() || arithmetic(d) {
		return "", false
	}
	switch d.typ {
	case typeNumber:
		return numberText(name, folded(d))
	case typeLength, typePercent:
		return dimText(d, "px"), true
	case typeAngle:
		return dimText(d, "deg"), true
	}
	return "", false
}

// arithmetic reports a calculation that keeps a product or a quotient
// of values that do not fold, a percentage divided by one among them:
// typed arithmetic this does not write.
func arithmetic(d Dim) bool {
	for _, t := range d.terms {
		if mathName(t.op) == "calc(" {
			return true
		}
		for _, a := range t.args {
			if arithmetic(a) {
				return true
			}
		}
	}

	return false
}

// numberText writes d, a number, as the computed value of the property
// name: rounded where the property takes an integer, clamped to 0..1
// where it takes a unit range, NaN being 0 there; false where it is not
// a number after all, for the value to be written as given.
func numberText(name string, d Dim) (string, bool) {
	if len(d.terms) > 0 {
		return dimText(d, ""), true
	}
	v := d.value()
	switch {
	case unitRanged[name]:
		if math.IsNaN(v) {
			v = 0
		}
		v = min(max(v, 0), 1)
	case wholeNumbered[name]:
		v = math.Floor(v + 0.5)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "", false
	}
	if v == 0 {
		v = 0 // never -0
	}

	return decimal(float32(v)), true
}

// unitRanged are the properties whose number is clamped to 0..1 as it
// computes, and wholeNumbered those rounded to an integer.
//
//nolint:gochecknoglobals // constant sets
var (
	unitRanged = map[string]bool{
		propOpacity: true, "fill-opacity": true, "stroke-opacity": true, "flood-opacity": true, "stop-opacity": true,
	}
	wholeNumbered = map[string]bool{
		propZIndex: true, propOrder: true, propOrphans: true, propWidows: true, propColumnCount: true,
	}
)

// computedMath reports a math function whose computed value is simplified.
func computedMath(name string) bool {
	switch strings.ToLower(name) {
	case fnCalc, fnClamp:
		return true
	}
	_, ok := mathOps[strings.ToLower(name)]

	return ok
}

// dimText writes d as Chrome writes a simplified calculation: its
// percentage first, its value in unit, then each function left, summed in
// calc() where there is more than one part or a percentage was worked out.
func dimText(d Dim, unit string) string {
	d = folded(d)
	var parts []string
	if d.HasPercent() && d.Pct != 0 {
		parts = append(parts, decimal(float32(d.Pct))+"%")
	}
	value := d.value()
	if value == 0 {
		value = 0 // never -0
	}
	if value != 0 || len(parts)+len(d.terms) == 0 {
		parts = append(parts, decimal(float32(value))+unit)
	}
	for _, t := range d.terms {
		parts = append(parts, termText(t, unit))
	}
	joined := joinSum(parts)
	wrapped := len(parts) > 1 || d.HasPercent() && d.Pct == 0 && len(d.terms) == 0
	if wrapped {
		return "calc(" + joined + ")"
	}

	return joined
}

// argText writes d, the argument of a function, as dimText does but with
// no calc() round it: a function's argument is a calculation already.
func argText(d Dim, unit string) string {
	text := dimText(d, unit)
	if strings.HasPrefix(text, "calc(") {
		return text[len("calc(") : len(text)-1]
	}

	return text
}

// folded is d with each function worked out whose arguments are known
// but for a percentage of nothing, as Chrome works hypot(0% + 3px, 0% +
// 4px) out to calc(5px); a trigonometric function, whose argument is an
// angle in another unit, stays.
func folded(d Dim) Dim {
	var kept []mathTerm
	for _, t := range d.terms {
		if (t.op == computed.CalcMin || t.op == computed.CalcMax) && len(t.args) == 1 {
			// the least or the most of one value is that value
			only := folded(t.args[0])
			d.Pct += t.factor * only.Pct
			d.addValue(t.factor * only.value())
			d.pct = d.pct || only.pct
			kept = append(kept, only.terms...)
			continue
		}
		if percents, pure := percentArgs(t); pure && (t.op == computed.CalcMin || t.op == computed.CalcMax) {
			d.Pct += t.factor * t.op.Apply(percents)
			d.pct = true
			continue
		}
		values, known := knownArgs(t)
		if !known || !foldable(t.op) {
			kept = append(kept, t)
			continue
		}
		d.addValue(t.factor * t.op.Apply(values))
		d.pct = true
	}
	d.terms = kept

	return d
}

// knownArgs are the values of a function's arguments, known when none
// holds a function or a percentage of anything.
func knownArgs(t mathTerm) ([]float64, bool) {
	values := make([]float64, len(t.args))
	for i, a := range t.args {
		if len(a.terms) > 0 || a.Pct != 0 || !a.pct {
			return nil, false
		}
		values[i] = a.value()
	}

	return values, true
}

// percentArgs are the percentages of a function's arguments, pure when
// every argument is a percentage and nothing else, as Chrome works
// min(10%, 20%) out to 10%: the least or the most of percentages of one
// thing is known, where abs(10%) or sign(10%) waits for the thing.
func percentArgs(t mathTerm) ([]float64, bool) {
	percents := make([]float64, len(t.args))
	for i, a := range t.args {
		if len(a.terms) > 0 || a.Pct == 0 || a.value() != 0 {
			return nil, false
		}
		percents[i] = a.Pct
	}

	return percents, true
}

// foldable reports a function worked out on its arguments' values as they
// are: not the trigonometric ones, which read their angle in radians, nor
// an anchor.
func foldable(op computed.CalcOp) bool {
	switch op {
	case computed.CalcMin, computed.CalcMax, computed.CalcHypot, computed.CalcAbs, computed.CalcSign, computed.CalcMod,
		computed.CalcRem,
		computed.CalcRoundNearest, computed.CalcRoundUp, computed.CalcRoundDown, computed.CalcRoundToZero, computed.CalcPow,
		computed.CalcSqrt, computed.CalcExp, computed.CalcLog:
		return true
	case computed.CalcPush, computed.CalcScale, computed.CalcSum, computed.CalcMul, computed.CalcDiv, computed.CalcSin,
		computed.CalcCos,
		computed.CalcTan, computed.CalcAsin, computed.CalcAcos, computed.CalcAtan, computed.CalcAtan2, computed.CalcAnchor,
		computed.CalcAnchorSize:
	}

	return false
}

// termText writes one function of a calculation, its factor before it.
func termText(t mathTerm, unit string) string {
	args := make([]string, len(t.args))
	for i, a := range t.args {
		args[i] = argText(a, unit)
	}
	text := mathName(t.op) + strings.Join(args, ", ") + ")"
	switch t.factor {
	case 1:
		return text
	case -1:
		return "-" + text
	}

	return decimal(float32(t.factor)) + " * " + text
}

// joinSum joins the parts of a sum, a negative part subtracted.
func joinSum(parts []string) string {
	var b strings.Builder
	for i, p := range parts {
		switch {
		case i == 0:
			b.WriteString(p)
		case strings.HasPrefix(p, "-"):
			b.WriteString(" - " + p[1:])
		default:
			b.WriteString(" + " + p)
		}
	}

	return b.String()
}

// mathName is the name a calculation's op is written with, its opening
// parenthesis and a rounding strategy included.
func mathName(op computed.CalcOp) string {
	switch op {
	case computed.CalcRoundNearest:
		return "round("
	case computed.CalcRoundUp:
		return "round(up, "
	case computed.CalcRoundDown:
		return "round(down, "
	case computed.CalcRoundToZero:
		return "round(to-zero, "
	case computed.CalcPush, computed.CalcScale, computed.CalcSum, computed.CalcMul, computed.CalcDiv, computed.CalcMin,
		computed.CalcMax,
		computed.CalcMod, computed.CalcRem, computed.CalcAbs, computed.CalcSign, computed.CalcHypot, computed.CalcSin,
		computed.CalcCos,
		computed.CalcTan, computed.CalcAsin, computed.CalcAcos, computed.CalcAtan, computed.CalcAtan2, computed.CalcPow,
		computed.CalcSqrt,
		computed.CalcExp, computed.CalcLog, computed.CalcAnchor, computed.CalcAnchorSize:
	}
	for name, known := range mathOps {
		if known == op {
			return name + "("
		}
	}

	return "calc("
}

// opacity is written from the number it computes to, clamped to 0..1,
// moving or still: 50% reads 0.5 and 300% reads 1.
var _ = writes(propOpacity, func(s *computed.Computed) string { return decimal(s.Opacity) }, always)
