package values

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
)

// OfCalc is the length c stands for, its functions as they were written once worked
// out; false for one that holds an anchor or a number made from a length, whose type a
// Calc does not keep.
func OfCalc(c computed.Calc) (Dim, bool) {
	var stack []Dim
	for _, step := range c.Steps() {
		if step.Op == computed.CalcPush {
			stack = append(stack, Dim{Px: step.Px, Pct: step.Percent, typ: Length, pct: step.Percent != 0})
			continue
		}
		if step.Op == computed.CalcScale {
			top := len(stack) - 1
			stack[top] = stack[top].Scale(step.Px)
			continue
		}

		from := len(stack) - step.N
		args := append([]Dim(nil), stack[from:]...)
		made, ok := lengthOf(step.Op, args)
		if !ok {
			return Dim{}, false
		}
		stack = append(stack[:from], made)
	}

	return stack[0], true
}

// lengthOf is the length op makes of the lengths args, false where it makes another
// type or takes one.
func lengthOf(op computed.CalcOp, args []Dim) (Dim, bool) {
	if op == computed.CalcSum {
		return summed(args)
	}
	if !keepsLength(op) {
		return Dim{}, false
	}

	if !slices.ContainsFunc(args, waitsForLayout) {
		// kept for a percentage of nothing, which a Calc does not say
		for i := range args {
			args[i].pct = true
		}
	}

	return Dim{terms: []term{{factor: 1, op: op, args: args}}, typ: Length, pct: true}, true
}

func waitsForLayout(d Dim) bool { return d.pct || len(d.terms) > 0 }

func summed(args []Dim) (Dim, bool) {
	sum := args[0]
	for _, arg := range args[1:] {
		added, ok := sum.Add(arg, 1)
		if !ok {
			return Dim{}, false
		}
		sum = added
	}

	return sum, true
}

// keepsLength reports a function whose arguments and value are lengths.
func keepsLength(op computed.CalcOp) bool {
	switch op {
	case computed.CalcMin, computed.CalcMax, computed.CalcClamp, computed.CalcAbs, computed.CalcHypot, computed.CalcMod,
		computed.CalcRem, computed.CalcRoundNearest, computed.CalcRoundUp, computed.CalcRoundDown, computed.CalcRoundToZero:
		return true
	case computed.CalcPush, computed.CalcScale, computed.CalcSum, computed.CalcMul, computed.CalcDiv, computed.CalcSign,
		computed.CalcSin, computed.CalcCos, computed.CalcTan, computed.CalcAsin, computed.CalcAcos, computed.CalcAtan,
		computed.CalcAtan2, computed.CalcPow, computed.CalcSqrt, computed.CalcExp, computed.CalcLog, computed.CalcAnchor,
		computed.CalcAnchorSize, computed.CalcRandom:
	}

	return false
}
