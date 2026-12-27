package css

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// mathValueText writes c, a math function, as getComputedStyle reads a
// computed value of it, simplified as Chrome simplifies a calculation tree:
// a value worked out to a number, a length or a percentage sum, the
// functions that wait for a percentage kept with their arguments worked
// out, and a result below zero written 0 where the property name takes none.
// false where c is no math function this writes.
func (x *readBack) mathValueText(name string, c Component) (string, bool) {
	if c.Kind != Function || !computedMath(c.Text) {
		return "", false
	}
	d, err := parseDim(c)
	if err != nil {
		return "", false
	}
	d = d.Absolute(x.Units(&d))
	if percent, whole := d.Percentage(); whole {
		d = values.Pct(percent)
	}
	if anchored, _ := d.Anchors(); anchored || d.IsFlex() || arithmetic(d) {
		return "", false
	}
	if zero, held := heldAtZero(name, d); held {
		return zero, true
	}
	switch d.Type() {
	case typeNumber:
		return numberText(name, d.Simplified())
	case typeLength, typePercent:
		return dimText(d, "px"), true
	case typeAngle:
		return dimText(d, "deg"), true
	}
	return "", false
}

// heldAtZero is the text of d, a calculation on the element, held at 0: false
// where it is not below zero, or the property name takes a negative value. A
// percentage and a length together wait for the layout to say.
func heldAtZero(name string, d Dim) (string, bool) {
	d = d.Simplified()
	value := d.Value()
	mixed := d.HasPercent() && value != 0
	below := value+d.Pct < 0
	if d.HasTerms() || mixed || !below {
		return "", false
	}

	one := Component{Token: Token{Kind: Number, Num: 1, Text: "1"}}
	unit := ""
	switch {
	case d.HasPercent():
		one.Kind, unit = Percentage, "%"
	case d.Type() == typeLength:
		one.Kind, one.Unit, unit = Dimension, "px", "px"
	}
	if !takesOnlyFromZero(name, one) {
		return "", false
	}

	return "0" + unit, true
}

// takesOnlyFromZero reports whether the longhand name takes one, a value of 1,
// and refuses its opposite.
func takesOnlyFromZero(name string, one Component) bool {
	check, known := checks[name]
	if !known || check([]Component{one}) != nil {
		return false
	}
	opposite := one
	opposite.Num = -one.Num
	opposite.Text = "-" + one.Text

	return check([]Component{opposite}) != nil
}

// arithmetic reports a calculation that keeps a product or a quotient
// of values that do not fold, a percentage divided by one among them:
// typed arithmetic this does not write.
func arithmetic(d Dim) bool {
	for _, t := range d.Terms() {
		if mathName(t.Op) == "calc(" {
			return true
		}
		for _, a := range t.Args {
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
	if d.HasTerms() {
		return dimText(d, ""), true
	}
	v := d.Value()
	switch {
	case unitRanged[name]:
		if math.IsNaN(v) {
			v = 0
		}
		v = min(max(v, 0), 1)
	case wholeNumbered[name]:
		return wholeText(name, computed.Whole(v)), true
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "", false
	}
	if v == 0 {
		v = 0 // never -0
	}

	return decimal(float32(v)), true
}

// wholeText is v, the integer the property name computes to: z-index's in full, any
// other's with six digits, as Chrome writes them.
func wholeText(name string, v int) string {
	if name == computed.PropZIndex {
		return strconv.Itoa(v)
	}

	return decimal(float32(v))
}

// unitRanged are the properties whose number is clamped to 0..1 as it
// computes, and wholeNumbered those rounded to an integer.
//
//nolint:gochecknoglobals // constant sets
var (
	unitRanged = map[string]bool{
		computed.PropOpacity: true, "fill-opacity": true, "stroke-opacity": true, "flood-opacity": true, "stop-opacity": true,
	}
	wholeNumbered = map[string]bool{
		computed.PropZIndex: true, computed.PropOrder: true, computed.PropOrphans: true, computed.PropWidows: true,
		computed.PropColumnCount: true,
	}
)

// computedMath reports a math function whose computed value is simplified.
func computedMath(name string) bool {
	switch strings.ToLower(name) {
	case fnCalc, fnClamp, fnRound:
		return true
	}
	_, ok := mathOps[strings.ToLower(name)]

	return ok
}

// dimText writes d as Chrome writes a simplified calculation: its
// percentage first, its value in unit, then each function left, summed in
// calc() where there is more than one part or a percentage was worked out.
func dimText(d Dim, unit string) string {
	d = d.Simplified()
	var parts []string
	if d.HasPercent() && d.Pct != 0 {
		parts = append(parts, heldText(d.Pct, "%"))
	}
	value := d.Value()
	if value == 0 {
		value = 0 // never -0
	}
	terms := d.Terms()
	if value != 0 || len(parts)+len(terms) == 0 {
		parts = append(parts, heldText(value, unit))
	}
	for _, t := range terms {
		parts = append(parts, termText(t, unit))
	}
	joined := joinSum(parts)
	scaled := len(terms) == 1 && terms[0].Factor != 1
	wrapped := len(parts) > 1 || scaled || d.HasPercent() && d.Pct == 0 && len(terms) == 0
	if wrapped {
		return "calc(" + joined + ")"
	}

	return joined
}

// heldText is a value in unit as Chrome writes it computed: an infinity the greatest it
// holds of that unit, NaN 0.
func heldText(value float64, unit string) string {
	greatest := math.MaxFloat32
	switch unit {
	case "px":
		greatest = computed.MaxLength
	case unitDeg:
		greatest = computed.MaxAngle
	}

	return decimal(computed.Finite(value, greatest)) + unit
}

// calcValue writes a calculation kept for the layout as Chrome does; "" for one that
// holds an anchor or a number made from a length, which is written as declared.
func calcValue(c computed.Calc) string {
	d, ok := values.OfCalc(c)
	if !ok {
		return ""
	}
	if percent, whole := d.Percentage(); whole {
		d = values.Pct(percent)
	}

	return dimText(d, "px")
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

// termText writes one function of a calculation, its factor before it.
func termText(t values.Term, unit string) string {
	args := make([]string, len(t.Args))
	for i, a := range t.Args {
		args[i] = argText(a, unit)
	}
	text := mathName(t.Op) + strings.Join(args, ", ") + ")"
	switch t.Factor {
	case 1:
		return text
	case -1:
		return "-" + text
	}

	return decimal(float32(t.Factor)) + " * " + text
}

// isNegatedFunction reports a part of a sum that is a function's name after a minus.
func isNegatedFunction(part string) bool {
	return len(part) > 1 && part[0] == '-' && 'a' <= part[1] && part[1] <= 'z'
}

// joinSum joins the parts of a sum, a negative part subtracted.
func joinSum(parts []string) string {
	var b strings.Builder
	for i, p := range parts {
		switch {
		case i == 0 && isNegatedFunction(p):
			b.WriteString("-1 * " + p[1:])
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
	case computed.CalcClamp:
		return fnClamp + "("
	case computed.CalcPush, computed.CalcScale, computed.CalcSum, computed.CalcMul, computed.CalcDiv, computed.CalcMin,
		computed.CalcMax,
		computed.CalcMod, computed.CalcRem, computed.CalcAbs, computed.CalcSign, computed.CalcHypot, computed.CalcSin,
		computed.CalcCos,
		computed.CalcTan, computed.CalcAsin, computed.CalcAcos, computed.CalcAtan, computed.CalcAtan2, computed.CalcPow,
		computed.CalcSqrt,
		computed.CalcExp, computed.CalcLog, computed.CalcAnchor, computed.CalcAnchorSize, computed.CalcRandom:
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
var _ = writes(computed.PropOpacity, func(s *computed.Computed) string { return decimal(s.Opacity) }, always)
