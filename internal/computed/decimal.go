package computed

import "strconv"

// Decimal writes v as Chrome writes a computed number: six significant
// digits, an exponent past them, and no negative zero.
func Decimal(v float32) string {
	if v == 0 {
		v = 0
	}

	return strconv.FormatFloat(float64(v), 'g', 6, 64)
}
