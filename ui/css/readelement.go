package css

// The longhands of one length-percentage, a keyword or two beside it, that
// the element works out: read here with nothing of the element, resolved in
// resolveelement.go.

// specifiedThickness is text-decoration-thickness as declared: from-font,
// or a length.
type specifiedThickness struct {
	fromFont bool
	length   specifiedLength
}

// readThickness reads from-font or a length.
func readThickness(c Component) (specifiedThickness, bool) {
	if isWord(c, "from-font") {
		return specifiedThickness{fromFont: true}, true
	}
	length, ok := readLength(c)

	return specifiedThickness{length: length}, ok
}

// specifiedWidth is a border or stroke width as declared: thin, medium or
// thick as their pixels, or a length.
type specifiedWidth struct {
	named  bool
	pixels float32
	length specifiedLength
}

// readWidth reads a width keyword or a length.
func readWidth(c Component) (specifiedWidth, bool) {
	switch {
	case isWord(c, "thin"):
		return specifiedWidth{named: true, pixels: 1}, true
	case isWord(c, "medium"):
		return specifiedWidth{named: true, pixels: 3}, true
	case isWord(c, "thick"):
		return specifiedWidth{named: true, pixels: 5}, true
	}
	length, ok := readLength(c)

	return specifiedWidth{length: length}, ok
}

// specifiedCorner is a corner's radii as declared: one length for a round
// corner, two for an elliptical one.
type specifiedCorner [2]specifiedLength

// readCorner reads one or two lengths.
func readCorner(v []Component) (specifiedCorner, bool) {
	parts := items(v)
	if len(parts) == 0 {
		return specifiedCorner{}, false
	}
	width, ok := readLength(parts[0])
	corner := specifiedCorner{width, width}
	if len(parts) == 2 {
		var okHeight bool
		corner[1], okHeight = readLength(parts[1])
		ok = ok && okHeight
	}

	return corner, ok
}

// specifiedTabSize is tab-size as declared: a number of spaces, or a length.
type specifiedTabSize struct {
	spaces bool
	count  Dim
	length specifiedLength
}

// readTabSize reads a number, math of numbers included, or a length.
func readTabSize(c Component) (specifiedTabSize, bool) {
	if d, err := parseDim(c); err == nil && d.Type() == typeNumber {
		return specifiedTabSize{spaces: true, count: d}, true
	}
	length, ok := readLength(c)

	return specifiedTabSize{length: length}, ok
}

// specifiedPosition is a position as declared: its two offsets, each from
// the left or the right, the top or the bottom.
type specifiedPosition struct {
	x, y       specifiedLength
	right, bot bool
}

// readPosition reads one to four values of a position.
func readPosition(v []Component) (specifiedPosition, bool) {
	p, err := parsePosition(v)
	if err != nil {
		return specifiedPosition{}, false
	}
	x, okX := readLength(p.x)
	y, okY := readLength(p.y)

	return specifiedPosition{x: x, y: y, right: p.right, bot: p.bot}, okX && okY
}

// specifiedTolerance is fit-tolerance as declared: normal, infinite, or a
// length.
type specifiedTolerance struct {
	normal, infinite bool
	length           specifiedLength
}

// readTolerance reads normal, infinite or a length.
func readTolerance(c Component) (specifiedTolerance, bool) {
	switch {
	case isWord(c, kwNormal):
		return specifiedTolerance{normal: true}, true
	case isWord(c, kwInfinite):
		return specifiedTolerance{infinite: true}, true
	}
	length, ok := readLength(c)

	return specifiedTolerance{length: length}, ok
}

// lineHeightKind is how line-height is written.
type lineHeightKind uint8

const (
	lineHeightNormal lineHeightKind = iota
	// lineHeightFactor is a number, a multiple of the font size.
	lineHeightFactor
	// lineHeightMath is a math function, a number or a length by its type,
	// worked out on the element.
	lineHeightMath
	// lineHeightLength is a length-percentage.
	lineHeightLength
)

// specifiedLineHeight is line-height as declared.
type specifiedLineHeight struct {
	kind   lineHeightKind
	factor float32
	math   Dim
	length specifiedLength
}

// readLineHeight reads normal, a number, a math function or a length.
func readLineHeight(c Component) (specifiedLineHeight, bool) {
	switch {
	case isWord(c, "normal"):
		return specifiedLineHeight{kind: lineHeightNormal}, true
	case c.Kind == Number:
		return specifiedLineHeight{kind: lineHeightFactor, factor: float32(c.Num)}, true
	case c.Kind == Function:
		d, err := parseDim(c)
		return specifiedLineHeight{kind: lineHeightMath, math: d}, err == nil
	}
	length, ok := readLength(c)

	return specifiedLineHeight{kind: lineHeightLength, length: length}, ok
}
