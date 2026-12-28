package computed

import "math"

// Snapped is the length v down to a whole device pixel on a display of d of them a
// point, towards zero; with least, one thinner than a device pixel is one, on its side of
// zero. A length a hair under a whole pixel, as moving ones come to, is that pixel.
func Snapped(d, v float32, least bool) float32 {
	const hair = 1.0 / 4096

	pixels := float64(v * d)
	whole := math.Trunc(pixels + math.Copysign(hair, pixels))
	if least && whole == 0 && v != 0 {
		whole = math.Copysign(1, pixels)
	}

	return float32(whole) / d
}
