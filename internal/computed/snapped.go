package computed

import "math"

// Snapped is the length v down to a whole device pixel on a display of d of them a
// point, towards zero; with least, one thinner than a device pixel is one, on its side of
// zero. A length under a whole pixel by no more than it was rounded by, as moving ones come
// to be, is that pixel.
func Snapped(d, v float32, least bool) float32 {
	const rounding = 1.0 / (1 << 20)

	pixels := float64(v * d)
	hair := rounding * max(math.Abs(pixels), 1)
	whole := math.Trunc(pixels + math.Copysign(hair, pixels))
	if least && whole == 0 && v != 0 {
		whole = math.Copysign(1, pixels)
	}

	return float32(whole) / d
}
