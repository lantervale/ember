package css

import "math"

// wholeOf is the integer c is: one written as such, or what a math function of
// numbers makes, to the nearest one, a half up. false for anything else, a number
// with a point or an exponent among them.
func wholeOf(c Component) (int, bool) {
	if c.Kind == Number {
		return int(c.Num), c.Int
	}
	if c.Kind != Function {
		return 0, false
	}

	number, err := parseDim(c)
	if err != nil || !number.IsNumber() {
		return 0, false
	}
	value, settled := number.Constant()
	if !settled {
		return 0, false
	}
	if math.IsNaN(value) {
		return 0, true
	}
	nearest := math.Floor(value + 0.5)
	held := min(max(nearest, math.MinInt32), math.MaxInt32)

	return int(held), true
}

// makesNoNumber reports whether c is a math function whose result is not a number, as
// calc(0 / 0) is.
func makesNoNumber(c Component) bool {
	if c.Kind != Function {
		return false
	}
	number, err := parseDim(c)
	if err != nil {
		return false
	}
	value, _ := number.Constant()

	return math.IsNaN(value)
}

// countOf is the integer from 1 c is: one written below 1 is none, one a math function
// makes is held at 1.
func countOf(c Component) (int, bool) {
	count, whole := wholeOf(c)
	if c.Kind == Function {
		count = max(count, 1)
	}

	return count, whole && count >= 1
}

// counts reports whether c is an integer from 1, countOf's.
func counts(c Component) bool {
	_, ok := countOf(c)

	return ok
}
