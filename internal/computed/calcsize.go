package computed

import "unique"

// Rest is what is left of the whole once the lengths ls are taken: 100% less
// each of them.
func Rest(ls ...Length) Length {
	l := Length{Kind: Fixed, Percent: 100, IsPercent: true}
	for _, o := range ls {
		l = l.Less(o)
	}

	return l
}

// KeepsCalc reports a calc-size() that keeps its calculation whole.
func KeepsCalc(l Length) bool {
	return l.Sized && l.Calc != (Length{}).Calc
}

// SizeCalc is a calc-size()'s calculation as a Calc of its size: the one it
// keeps, or its line's terms.
func SizeCalc(l Length) Calc {
	if KeepsCalc(l) {
		return l.Calc.Value()
	}
	size := AnchorFn{Size: true, Name: CalcSizeName}

	return NewCalc([]CalcStep{
		{Op: CalcPush, Px: float64(l.Px), Percent: float64(l.Percent)},
		{Op: CalcAnchorSize, Anchor: size},
		{Op: CalcScale, Px: float64(l.Scale)},
		{Op: CalcSum, N: 2},
	})
}

// SummedSizes is fa times a and fb times b, calc-size()s of basis, one
// keeping its calculation: a calc-size() keeping their sum.
func SummedSizes(basis LengthKind, a, b Length, fa, fb float64) Length {
	sum := SumCalcs([]Calc{SizeCalc(a), SizeCalc(b)}, []float64{fa, fb})

	return Length{Kind: basis, Sized: true, Calc: unique.Make(sum)}
}
