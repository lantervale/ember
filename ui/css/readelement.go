package css

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/values"
)

// The longhands of one length-percentage, a keyword or two beside it, that
// the element works out: read here with nothing of the element, resolved in
// resolveelement.go.

// readThickness reads from-font or a length.
func readThickness(c Component) (specifiedThickness, bool) {
	if isWord(c, "from-font") {
		return specifiedThickness{FromFont: true}, true
	}
	length, ok := readLength(c)

	return specifiedThickness{Length: length}, ok
}

// readWidth reads a width keyword or a length.
func readWidth(c Component) (specifiedWidth, bool) {
	switch {
	case isWord(c, kwThin):
		return specifiedWidth{Named: true, Pixels: 1}, true
	case isWord(c, "medium"):
		return specifiedWidth{Named: true, Pixels: 3}, true
	case isWord(c, kwThick):
		return specifiedWidth{Named: true, Pixels: 5}, true
	}
	length, ok := readLength(c)

	return specifiedWidth{Length: length}, ok
}

// specifiedCorner is a corner's radii as declared: one length for a round
// corner, two for an elliptical one.
type specifiedCorner = values.Corner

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

// readTabSize reads a number, math of numbers included, or a length.
func readTabSize(c Component) (specifiedTabSize, bool) {
	if d, err := parseDim(c); err == nil && d.Type() == typeNumber {
		return specifiedTabSize{Spaces: true, Count: d}, true
	}
	length, ok := readLength(c)

	return specifiedTabSize{Length: length}, ok
}

// readPosition reads one to four values of a position.
func readPosition(v []Component) (specifiedPosition, bool) {
	p, err := parsePosition(v)
	if err != nil {
		return specifiedPosition{}, false
	}
	x, okX := readLength(p.x)
	y, okY := readLength(p.y)

	return specifiedPosition{X: x, Y: y, Right: p.right, Bottom: p.bot}, okX && okY
}

// readTolerance reads normal, infinite or a length.
func readTolerance(c Component) (specifiedTolerance, bool) {
	switch {
	case isWord(c, kwNormal):
		return specifiedTolerance{Normal: true}, true
	case isWord(c, kwInfinite):
		return specifiedTolerance{Infinite: true}, true
	}
	length, ok := readLength(c)

	return specifiedTolerance{Length: length}, ok
}

// readLineHeight reads normal, a number, a math function or a length.
func readLineHeight(c Component) (specifiedLineHeight, bool) {
	switch {
	case isWord(c, "normal"):
		return specifiedLineHeight{Kind: lineHeightNormal}, true
	case c.Kind == Number:
		return specifiedLineHeight{Kind: lineHeightFactor, Factor: float32(c.Num)}, true
	case c.Kind == Function:
		d, err := parseDim(c)
		return specifiedLineHeight{Kind: lineHeightMath, Math: d}, err == nil
	}
	length, ok := readLength(c)

	return specifiedLineHeight{Kind: lineHeightLength, Length: length}, ok
}

// readNumber reads a number, math of numbers included, as its Dim waiting
// for the element's units.
func readNumber(c Component) (Dim, bool) {
	d, err := parseDim(c)

	return d, err == nil
}

// readStretch reads a math function, a keyword or a percentage; anything
// else is normal.
func readStretch(c Component) (specifiedStretch, bool) {
	if c.Kind == Function {
		d, err := parseDim(c)
		return specifiedStretch{Kind: stretchMath, Math: d}, err == nil
	}
	if w, ok := fontStretch(c); ok {
		return specifiedStretch{Kind: stretchPercent, Percent: w}, true
	}

	return specifiedStretch{Kind: stretchPercent, Percent: 100}, true
}

// readWeight reads a keyword, a math function or a number.
func readWeight(c Component) (specifiedWeight, bool) {
	switch {
	case isWord(c, "normal"):
		return specifiedWeight{Kind: weightNormal}, true
	case isWord(c, "bold"):
		return specifiedWeight{Kind: weightBold}, true
	case isWord(c, "bolder"):
		return specifiedWeight{Kind: weightBolder}, true
	case isWord(c, "lighter"):
		return specifiedWeight{Kind: weightLighter}, true
	case c.Kind == Function:
		d, err := parseDim(c)
		return specifiedWeight{Kind: weightMath, Math: d}, err == nil
	}

	return specifiedWeight{Number: float32(math.Round(c.Num))}, true
}

// readWhole reads a number or math of numbers.
func readWhole(c Component) (specifiedWhole, bool) {
	if c.Kind == Number {
		return specifiedWhole{Plain: true, Num: c.Num}, true
	}
	d, err := parseDim(c)

	return specifiedWhole{Math: d}, err == nil
}

// readCount reads auto or a whole number.
func readCount(c Component) (specifiedCount, bool) {
	if isWord(c, kwAuto) {
		return specifiedCount{Auto: true}, true
	}
	whole, ok := readWhole(c)

	return specifiedCount{Whole: whole}, ok
}

// readLines reads no-limit or a whole number.
func readLines(c Component) (specifiedLines, bool) {
	if isWord(c, kwNoLimit) {
		return specifiedLines{NoLimit: true}, true
	}
	whole, ok := readWhole(c)

	return specifiedLines{Whole: whole}, ok
}

// readGridLine reads a grid line's words and number.
func readGridLine(v []Component) (specifiedGridLine, bool) {
	if len(v) == 0 {
		return specifiedGridLine{}, false
	}

	var g specifiedGridLine
	for _, c := range v {
		switch {
		case isWord(c, kwAuto):
		case isWord(c, "span"):
			g.Span = true
		case c.Kind == Ident:
			g.Name = c.Text
		default:
			g.Numbered = true
			var ok bool
			g.N, ok = readWhole(c)
			if !ok {
				return specifiedGridLine{}, false
			}
		}
	}

	return g, true
}

// readBaselineShift reads a word or a length.
func readBaselineShift(c Component) (specifiedBaselineShift, bool) {
	if c.Kind == Ident {
		return specifiedBaselineShift{Word: strings.ToLower(c.Text)}, true
	}
	length, ok := readLength(c)

	return specifiedBaselineShift{Length: length}, ok
}

// readSizeAdjust reads none, or an optional metric then from-font or a
// number.
func readSizeAdjust(v []Component) (specifiedSizeAdjust, bool) {
	if len(v) == 0 {
		return specifiedSizeAdjust{}, false
	}
	if isWord(v[0], kwNone) {
		return specifiedSizeAdjust{None: true}, true
	}

	var s specifiedSizeAdjust
	if len(v) == 2 {
		s.Metric = fontMetrics[lowerWord(v[0])]
		v = v[1:]
	}
	if isWord(v[0], kwFromFont) {
		s.FromFont = true
		return s, true
	}
	value, ok := readNumber(v[0])
	s.Value = value

	return s, ok
}

// readEmphasis reads a string, none or the marks.
func readEmphasis(v []Component) (specifiedEmphasis, bool) {
	if len(v) == 0 {
		return specifiedEmphasis{}, false
	}
	if v[0].Kind == String {
		return specifiedEmphasis{Text: cssString(v[0].Text), Quoted: true}, true
	}
	if isWord(v[0], kwNone) {
		return specifiedEmphasis{None: true}, true
	}
	marks, _ := readEmphasisStyle(v)

	return specifiedEmphasis{Marks: marks}, true
}

// readWord reads a keyword as its lowercase text.
func readWord(c Component) (string, bool) {
	return strings.ToLower(c.Text), true
}

// readSide reads a keyword as readWord does, for the property whose words Side
// are.
func readSide[Side ~string](c Component) (Side, bool) {
	word, ok := readWord(c)

	return Side(word), ok
}

// sideDeclared is the word a side is written as.
func sideDeclared[Side ~string](side Side) string { return string(side) }

// readHyphenChars reads one to three limits.
func readHyphenChars(v []Component) (specifiedHyphenChars, bool) {
	if len(v) == 0 || len(v) > 3 {
		return specifiedHyphenChars{}, false
	}

	chars := specifiedHyphenChars{Count: len(v)}
	for i, c := range v {
		if isWord(c, kwAuto) {
			chars.Auto[i] = true
			continue
		}
		limit, ok := readWhole(c)
		if !ok {
			return specifiedHyphenChars{}, false
		}
		chars.Limits[i] = limit
	}

	return chars, true
}

// readFontSize reads a keyword, smaller, larger or a length-percentage.
func readFontSize(c Component) (specifiedFontSize, bool) {
	if c.Kind == Ident {
		switch w := strings.ToLower(c.Text); w {
		case "smaller":
			return specifiedFontSize{Kind: fontSizeSmaller}, true
		case "larger":
			return specifiedFontSize{Kind: fontSizeLarger}, true
		default:
			i := slices.Index(fontKeywords, w)
			if i < 0 {
				return specifiedFontSize{}, false
			}
			return specifiedFontSize{Kind: fontSizeKeyword, Keyword: int8(i + 1)}, true //nolint:gosec // one of eight
		}
	}
	l, ok := readLength(c)
	absolute := c.Kind == Dimension && !fontRelative(strings.ToLower(c.Unit))

	return specifiedFontSize{Kind: fontSizeLength, Length: l, AbsoluteUnit: absolute}, ok
}
