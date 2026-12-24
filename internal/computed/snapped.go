package computed

import "math"

// Snapped is the length v down to a whole device pixel on a display of d of them a
// point; with least, one thinner than a device pixel is one.
func Snapped(d, v float32, least bool) float32 {
	if least && v > 0 && v*d < 1 {
		return 1 / d
	}

	return float32(math.Trunc(float64(v*d))) / d
}
