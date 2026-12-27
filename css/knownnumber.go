package css

import "math"

// knownNumber is the number c says without asking the element: a number, or a math
// function of numbers, which CSS holds to a property's range, here 0 and over, where a
// number written out of it is refused.
func knownNumber(c Component) (float64, bool) {
	if c.Kind == Number {
		return c.Num, c.Num >= 0
	}
	if c.Kind != Function {
		return 0, false
	}
	d, err := dimOf(c)
	if err != nil || !d.IsNumber() {
		return 0, false
	}
	n, known := d.Constant()

	return heldFromZero(n), known
}

// knownPercentage is knownNumber for a percentage.
func knownPercentage(c Component) (float64, bool) {
	if c.Kind == Percentage {
		return c.Num, c.Num >= 0
	}
	if c.Kind != Function {
		return 0, false
	}
	d, err := dimOf(c)
	if err != nil || d.Type() != typePercent {
		return 0, false
	}
	n, known := d.ConstantPct()

	return heldFromZero(n), known
}

// heldFromZero is what a math function of the value n gives a property that takes 0
// and over: NaN is 0, and an infinity the greatest number a style holds.
func heldFromZero(n float64) float64 {
	if math.IsNaN(n) {
		return 0
	}

	return min(max(n, 0), math.MaxFloat32)
}
