package agent

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/style"
)

// dimension is a size attribute's size, a number of pixels or, before a %, a
// percentage, whatever follows it; false for a value that starts with no number.
func dimension(value string) (style.Size, bool) {
	digits, rest := leadingNumber(value)
	number, given := numberOf(digits)
	if !given {
		return style.Size{}, false
	}
	if strings.HasPrefix(rest, "%") {
		return style.Percent(number), true
	}

	return style.Px(number), true
}

// tableDimension is dimension for a table and its parts, where 0 says nothing.
func tableDimension(value string) (style.Size, bool) {
	digits, _ := leadingNumber(value)
	number, given := numberOf(digits)
	if !given || float32(number) == 0 {
		return style.Size{}, false
	}

	return dimension(value)
}

// lineWidth is the width of an hr, a pixel for one of 0 pixels.
func lineWidth(value string) (style.Size, bool) {
	if startsAtZero(value) && !strings.Contains(value, "%") {
		return style.Px(1), true
	}

	return tableDimension(value)
}

// svgLength is the size an svg element's width or height gives: a number of
// pixels, or one with a unit of CSS and nothing more.
func svgLength(value string) (style.Size, bool) {
	digits, unit := leadingNumber(strings.TrimSpace(value))
	number, given := numberOf(digits)
	sized, known := svgUnits[strings.ToLower(unit)]
	if !given || !known || strings.HasSuffix(digits, ".") {
		return style.Size{}, false
	}

	return sized(number), true
}

// svgUnits are the units an svg element's size is read in.
//
//nolint:gochecknoglobals // lookup table
var svgUnits = map[string]func(n float64) style.Size{
	"":    style.Px,
	"px":  style.Px,
	"em":  style.Em,
	"rem": style.Rem,
	"%":   style.Percent,
	"pt":  pixelsEach(96.0 / 72),
	"pc":  pixelsEach(16),
	"in":  pixelsEach(96),
	"cm":  pixelsEach(96 / 2.54),
	"mm":  pixelsEach(96 / 25.4),
}

// pixelsEach is the size of a number of units of so many pixels.
func pixelsEach(pixels float64) func(n float64) style.Size {
	return func(n float64) style.Size { return style.Px(n * pixels) }
}

// leadingNumber parts value, white space before it left out, into the digits and
// points it starts with and the rest.
func leadingNumber(value string) (string, string) {
	value = strings.TrimLeft(value, htmlSpace)
	end := 0
	for end < len(value) && (isDigit(value[end]) || value[end] == '.') {
		end++
	}

	return value[:end], value[end:]
}

// numberOf is digits as a number, false for no number or one no size holds.
func numberOf(digits string) (float64, bool) {
	if _, err := strconv.ParseFloat(digits, 32); err != nil {
		return 0, false
	}
	number, err := strconv.ParseFloat(digits, 64)

	return number, err == nil
}

// startsAtZero reports whether the whole number value starts with is 0.
func startsAtZero(value string) bool {
	value = strings.TrimLeft(value, htmlSpace)
	end := 0
	for end < len(value) && isDigit(value[end]) {
		end++
	}

	return end > 0 && strings.Trim(value[:end], "0") == ""
}

// leadingInteger is the whole number value starts with, white space before it left
// out; false for a value that starts with no digit, or a number too large.
func leadingInteger(value string) (int, bool) {
	value = strings.TrimLeft(value, htmlSpace)
	end := 0
	for end < len(value) && isDigit(value[end]) {
		end++
	}
	number, err := strconv.Atoi(value[:end])

	return number, err == nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
