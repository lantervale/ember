package agent

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/values"
)

const (
	// htmlSpace is the white space HTML trims off an attribute.
	htmlSpace = " \t\r\n\f"
	// legacyDigits is how many characters of a colour attribute count.
	legacyDigits = 128
	// legacyChannel is how many digits of a channel count, its last ones.
	legacyChannel = 8
)

// LegacyColour is a colour attribute's colour, as 0xRRGGBB, by HTML's rules for
// a legacy colour value: a named colour, #rgb, or else any text read as three
// runs of hexadecimal digits, what is not one counting 0. It is false for an
// empty value and for transparent, which say nothing.
func LegacyColour(value string) (uint32, bool) {
	value = strings.Trim(value, htmlSpace)
	if value == "" || strings.EqualFold(value, "transparent") {
		return 0, false
	}
	if colour, known := values.NamedColour(strings.ToLower(value)); known {
		return colour, true
	}
	if short, ok := shortHex(value); ok {
		return short, true
	}

	return anyTextColour(value), true
}

// shortHex reads #rgb, each digit standing for itself twice.
func shortHex(value string) (uint32, bool) {
	if len(value) != 4 || value[0] != '#' {
		return 0, false
	}

	var colour uint32
	for i := 1; i < len(value); i++ {
		digit, ok := hexDigit(rune(value[i]))
		if !ok {
			return 0, false
		}
		colour = colour<<8 | digit*0x11
	}

	return colour, true
}

// anyTextColour reads value as three channels of as many digits each: the last
// eight of a channel count, less the zeros all three start with, and of those the
// first two.
func anyTextColour(value string) uint32 {
	digits := legacyDigitsOf(value)
	width := len(digits) / 3
	channels := [3][]uint32{digits[:width], digits[width : 2*width], digits[2*width:]}

	start := max(width-legacyChannel, 0)
	for width-start > 2 && channels[0][start] == 0 && channels[1][start] == 0 && channels[2][start] == 0 {
		start++
	}

	var colour uint32
	for _, channel := range channels {
		counted := channel[start:min(start+2, width)]
		var level uint32
		for _, digit := range counted {
			level = level<<4 | digit
		}
		colour = colour<<8 | level
	}

	return colour
}

// legacyDigitsOf is value digit by digit, a leading # left out, filled with zeros
// to three channels of one length.
func legacyDigitsOf(value string) []uint32 {
	var digits []uint32
	for _, r := range value {
		digit, _ := hexDigit(r)
		digits = append(digits, digit)
		if r > 0xffff {
			// HTML counts such a character as two.
			digits = append(digits, 0)
		}
	}

	digits = digits[:min(len(digits), legacyDigits)]
	if value[0] == '#' {
		digits = digits[1:]
	}
	for len(digits) == 0 || len(digits)%3 != 0 {
		digits = append(digits, 0)
	}

	return digits
}

// hexDigit is the value of r as a hexadecimal digit, 0 and false for another
// character.
func hexDigit(r rune) (uint32, bool) {
	switch {
	case r >= '0' && r <= '9':
		return uint32(r - '0'), true
	case r >= 'a' && r <= 'f':
		return uint32(r-'a') + 10, true
	case r >= 'A' && r <= 'F':
		return uint32(r-'A') + 10, true
	default:
		return 0, false
	}
}
