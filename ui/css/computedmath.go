package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/style"
)

// mathValueText writes c, a math function, as getComputedStyle reads a
// computed value of it, simplified as Chrome simplifies a calculation tree:
// a value worked out to a number, a length or a percentage sum, the
// functions that wait for a percentage kept with their arguments worked
// out. false where c is no math function this writes.
func (x *ctx) mathValueText(c Component) (string, bool) {
	if c.Kind != Function || !computedMath(c.Text) {
		return "", false
	}
	d, err := parseDim(c)
	if err != nil {
		return "", false
	}
	d = d.Absolute(x.units(&d))
	if anchored, _ := d.anchors(); anchored || d.IsFlex() {
		return "", false
	}
	switch d.typ {
	case typeNumber:
		return dimText(d, ""), true
	case typeLength, typePercent:
		return dimText(d, "px"), true
	case typeAngle:
		return dimText(d, "deg"), true
	}
	return "", false
}

// computedMath reports a math function whose computed value is simplified.
func computedMath(name string) bool {
	switch strings.ToLower(name) {
	case fnCalc, "clamp":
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
		if (t.op == style.CalcMin || t.op == style.CalcMax) && len(t.args) == 1 {
			// the least or the most of one value is that value
			only := folded(t.args[0])
			d.Pct += t.factor * only.Pct
			d.addValue(t.factor * only.value())
			d.pct = d.pct || only.pct
			kept = append(kept, only.terms...)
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

// foldable reports a function worked out on its arguments' values as they
// are: not the trigonometric ones, which read their angle in radians, nor
// an anchor.
func foldable(op style.CalcOp) bool {
	switch op {
	case style.CalcMin, style.CalcMax, style.CalcHypot, style.CalcAbs, style.CalcSign, style.CalcMod, style.CalcRem,
		style.CalcRoundNearest, style.CalcRoundUp, style.CalcRoundDown, style.CalcRoundToZero, style.CalcPow,
		style.CalcSqrt, style.CalcExp, style.CalcLog:
		return true
	case style.CalcPush, style.CalcScale, style.CalcSum, style.CalcMul, style.CalcDiv, style.CalcSin, style.CalcCos,
		style.CalcTan, style.CalcAsin, style.CalcAcos, style.CalcAtan, style.CalcAtan2, style.CalcAnchor,
		style.CalcAnchorSize:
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
func mathName(op style.CalcOp) string {
	switch op {
	case style.CalcRoundNearest:
		return "round("
	case style.CalcRoundUp:
		return "round(up, "
	case style.CalcRoundDown:
		return "round(down, "
	case style.CalcRoundToZero:
		return "round(to-zero, "
	case style.CalcPush, style.CalcScale, style.CalcSum, style.CalcMul, style.CalcDiv, style.CalcMin, style.CalcMax,
		style.CalcMod, style.CalcRem, style.CalcAbs, style.CalcSign, style.CalcHypot, style.CalcSin, style.CalcCos,
		style.CalcTan, style.CalcAsin, style.CalcAcos, style.CalcAtan, style.CalcAtan2, style.CalcPow, style.CalcSqrt,
		style.CalcExp, style.CalcLog, style.CalcAnchor, style.CalcAnchorSize:
	}
	for name, known := range mathOps {
		if known == op {
			return name + "("
		}
	}

	return "calc("
}
