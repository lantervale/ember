package values

import (
	"fmt"
	"strconv"
)

// ParseHex reads the digits of a hex colour, those after its #: three, four,
// six or eight.
func ParseHex(digits string) (Color, error) {
	// A digit alone stands for itself twice: f is ff, 17 times its value.
	var width, scale int
	switch len(digits) {
	case 3, 4:
		width, scale = 1, 17
	case 6, 8:
		width, scale = 2, 1
	default:
		return Color{}, fmt.Errorf("bad hex colour #%s", digits)
	}

	channels := [4]float64{3: 1}
	for i := range len(digits) / width {
		channel, err := strconv.ParseUint(digits[i*width:(i+1)*width], 16, 8)
		if err != nil {
			return Color{}, fmt.Errorf("bad hex colour #%s", digits)
		}
		channels[i] = float64(int(channel)*scale) / RGBScale
	}

	return Color{R: channels[0], G: channels[1], B: channels[2], A: channels[3]}, nil
}
