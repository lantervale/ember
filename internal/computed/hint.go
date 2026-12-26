package computed

import "math"

// HintWeight is how far between two colour stops the colour stands at t of
// the way from the first to the second, with a transition hint at hint of
// the way: the midpoint of the blend moves to the hint, on CSS's curve
// t^(log 0.5 / log hint), drawn as Chrome draws it: a straight line between
// nine points of the curve, two on the hint's near side and seven on its
// far one, where the curve bends most. A hint in the middle leaves the blend
// even; one at the first stop gives the second's colour from the start, one
// at the second the first's to the end.
func HintWeight(t, hint float32) float32 {
	switch {
	case t <= 0:
		return 0
	case t >= 1:
		return 1
	case hint <= 0:
		return 1
	case hint >= 1:
		return 0
	case nearly(hint, 0.5):
		return t
	}

	knots := hintKnots(hint)
	exponent := math.Log(0.5) / math.Log(float64(hint))
	weightAt := func(k float32) float32 {
		return float32(math.Pow(float64(k), exponent))
	}

	from, fromWeight := float32(0), float32(0)
	for _, k := range knots {
		if t <= k {
			return lerpWeight(from, fromWeight, k, weightAt(k), t)
		}
		from, fromWeight = k, weightAt(k)
	}

	return lerpWeight(from, fromWeight, 1, 1, t)
}

// hintKnots are where Chrome's nine stops stand between two colour stops,
// as shares of the way, for a hint at hint of it: seven on the longer side,
// its far half, two on the shorter, at its thirds.
func hintKnots(hint float32) [9]float32 {
	var knots [9]float32
	left := hint
	right := 1 - hint
	if left > right {
		for y := range 7 {
			knots[y] = left * float32(7+y) / 13
		}
		knots[7] = hint + right/3
		knots[8] = hint + right*2/3

		return knots
	}
	knots[0] = left / 3
	knots[1] = left * 2 / 3
	for y := range 7 {
		knots[y+2] = hint + right*float32(y)/13
	}

	return knots
}

// lerpWeight is the weight at t on the straight line from (a, wa) to (b, wb).
func lerpWeight(a, wa, b, wb, t float32) float32 {
	if b <= a {
		return wb
	}

	return wa + (wb-wa)*(t-a)/(b-a)
}

// nearly reports whether a and b are the same to a float's precision.
func nearly(a, b float32) bool {
	return math.Abs(float64(a-b)) < 1e-6
}
