package css

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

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

// readNumber reads a number, math of numbers included, as its Dim waiting
// for the element's units.
func readNumber(c Component) (Dim, bool) {
	d, err := parseDim(c)

	return d, err == nil
}

// stretchKind is how font-stretch is written.
type stretchKind uint8

const (
	// stretchPercent is a keyword's percentage or a percentage.
	stretchPercent stretchKind = iota
	// stretchMath is a math function, worked out on the element.
	stretchMath
)

// specifiedStretch is font-stretch as declared.
type specifiedStretch struct {
	kind    stretchKind
	percent float32
	math    Dim
}

// readStretch reads a math function, a keyword or a percentage; anything
// else is normal.
func readStretch(c Component) (specifiedStretch, bool) {
	if c.Kind == Function {
		d, err := parseDim(c)
		return specifiedStretch{kind: stretchMath, math: d}, err == nil
	}
	if w, ok := fontStretch(c); ok {
		return specifiedStretch{kind: stretchPercent, percent: w}, true
	}

	return specifiedStretch{kind: stretchPercent, percent: 100}, true
}

// weightKind is how font-weight is written.
type weightKind uint8

const (
	// weightNumber is a number, rounded.
	weightNumber weightKind = iota
	weightNormal
	weightBold
	// weightBolder and weightLighter step from the parent's weight.
	weightBolder
	weightLighter
	// weightMath is a math function, worked out on the element and
	// clamped to 1–1000.
	weightMath
)

// specifiedWeight is font-weight as declared.
type specifiedWeight struct {
	kind   weightKind
	number float32
	math   Dim
}

// readWeight reads a keyword, a math function or a number.
func readWeight(c Component) (specifiedWeight, bool) {
	switch {
	case isWord(c, "normal"):
		return specifiedWeight{kind: weightNormal}, true
	case isWord(c, "bold"):
		return specifiedWeight{kind: weightBold}, true
	case isWord(c, "bolder"):
		return specifiedWeight{kind: weightBolder}, true
	case isWord(c, "lighter"):
		return specifiedWeight{kind: weightLighter}, true
	case c.Kind == Function:
		d, err := parseDim(c)
		return specifiedWeight{kind: weightMath, math: d}, err == nil
	}

	return specifiedWeight{number: float32(math.Round(c.Num))}, true
}

// specifiedWhole is an integer as declared: the number written, or math
// worked out on the element; each longhand rounds it its own way.
type specifiedWhole struct {
	plain bool
	num   float64
	math  Dim
}

// readWhole reads a number or math of numbers.
func readWhole(c Component) (specifiedWhole, bool) {
	if c.Kind == Number {
		return specifiedWhole{plain: true, num: c.Num}, true
	}
	d, err := parseDim(c)

	return specifiedWhole{math: d}, err == nil
}

// specifiedCount is column-count as declared: auto, or a whole number.
type specifiedCount struct {
	auto  bool
	whole specifiedWhole
}

// readCount reads auto or a whole number.
func readCount(c Component) (specifiedCount, bool) {
	if isWord(c, kwAuto) {
		return specifiedCount{auto: true}, true
	}
	whole, ok := readWhole(c)

	return specifiedCount{whole: whole}, ok
}

// specifiedLines is hyphenate-limit-lines as declared: no-limit, or a
// whole number.
type specifiedLines struct {
	noLimit bool
	whole   specifiedWhole
}

// readLines reads no-limit or a whole number.
func readLines(c Component) (specifiedLines, bool) {
	if isWord(c, kwNoLimit) {
		return specifiedLines{noLimit: true}, true
	}
	whole, ok := readWhole(c)

	return specifiedLines{whole: whole}, ok
}

// specifiedGridLine is a grid line as declared: auto, a span, a name, a
// whole number, in any mix.
type specifiedGridLine struct {
	span     bool
	name     string
	numbered bool
	n        specifiedWhole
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
			g.span = true
		case c.Kind == Ident:
			g.name = c.Text
		default:
			g.numbered = true
			var ok bool
			g.n, ok = readWhole(c)
			if !ok {
				return specifiedGridLine{}, false
			}
		}
	}

	return g, true
}

// specifiedBaselineShift is baseline-shift as declared: a word, or a length.
type specifiedBaselineShift struct {
	word   string
	length specifiedLength
}

// readBaselineShift reads a word or a length.
func readBaselineShift(c Component) (specifiedBaselineShift, bool) {
	if c.Kind == Ident {
		return specifiedBaselineShift{word: strings.ToLower(c.Text)}, true
	}
	length, ok := readLength(c)

	return specifiedBaselineShift{length: length}, ok
}

// specifiedSizeAdjust is font-size-adjust as declared: none, or a metric
// and from-font or a number.
type specifiedSizeAdjust struct {
	none     bool
	metric   computed.FontMetric
	fromFont bool
	value    Dim
}

// readSizeAdjust reads none, or an optional metric then from-font or a
// number.
func readSizeAdjust(v []Component) (specifiedSizeAdjust, bool) {
	if len(v) == 0 {
		return specifiedSizeAdjust{}, false
	}
	if isWord(v[0], kwNone) {
		return specifiedSizeAdjust{none: true}, true
	}

	var s specifiedSizeAdjust
	if len(v) == 2 {
		s.metric = fontMetrics[lowerWord(v[0])]
		v = v[1:]
	}
	if isWord(v[0], kwFromFont) {
		s.fromFont = true
		return s, true
	}
	value, ok := readNumber(v[0])
	s.value = value

	return s, ok
}

// specifiedEmphasis is text-emphasis-style as declared: a string, none,
// or marks, filled or open and a shape.
type specifiedEmphasis struct {
	text   string
	quoted bool
	none   bool
	marks  emphasisMarks
}

// readEmphasis reads a string, none or the marks.
func readEmphasis(v []Component) (specifiedEmphasis, bool) {
	if len(v) == 0 {
		return specifiedEmphasis{}, false
	}
	if v[0].Kind == String {
		return specifiedEmphasis{text: cssString(v[0].Text), quoted: true}, true
	}
	if isWord(v[0], kwNone) {
		return specifiedEmphasis{none: true}, true
	}
	marks, _ := readEmphasisStyle(v)

	return specifiedEmphasis{marks: marks}, true
}

// readWord reads a keyword as its lowercase text.
func readWord(c Component) (string, bool) {
	return strings.ToLower(c.Text), true
}

// specifiedHyphenChars is hyphenate-limit-chars as declared: one to three
// limits, each auto or a whole number.
type specifiedHyphenChars struct {
	count  int
	auto   [3]bool
	limits [3]specifiedWhole
}

// readHyphenChars reads one to three limits.
func readHyphenChars(v []Component) (specifiedHyphenChars, bool) {
	if len(v) == 0 || len(v) > 3 {
		return specifiedHyphenChars{}, false
	}

	chars := specifiedHyphenChars{count: len(v)}
	for i, c := range v {
		if isWord(c, kwAuto) {
			chars.auto[i] = true
			continue
		}
		limit, ok := readWhole(c)
		if !ok {
			return specifiedHyphenChars{}, false
		}
		chars.limits[i] = limit
	}

	return chars, true
}

// fontSizeKind is how font-size was declared.
type fontSizeKind uint8

const (
	// fontSizeLength is a length-percentage.
	fontSizeLength fontSizeKind = iota
	// fontSizeKeyword is one of the eight absolute-size keywords.
	fontSizeKeyword
	fontSizeSmaller
	fontSizeLarger
)

// specifiedFontSize is font-size as declared: a keyword of the table,
// smaller or larger, or a length-percentage, absolute when its unit is
// not the font's own.
type specifiedFontSize struct {
	kind         fontSizeKind
	keyword      int8
	length       specifiedLength
	absoluteUnit bool
}

// readFontSize reads a keyword, smaller, larger or a length-percentage.
func readFontSize(c Component) (specifiedFontSize, bool) {
	if c.Kind == Ident {
		switch w := strings.ToLower(c.Text); w {
		case "smaller":
			return specifiedFontSize{kind: fontSizeSmaller}, true
		case "larger":
			return specifiedFontSize{kind: fontSizeLarger}, true
		default:
			i := slices.Index(fontKeywords, w)
			if i < 0 {
				return specifiedFontSize{}, false
			}
			return specifiedFontSize{kind: fontSizeKeyword, keyword: int8(i + 1)}, true //nolint:gosec // one of eight
		}
	}
	l, ok := readLength(c)
	absolute := c.Kind == Dimension && !fontRelative(strings.ToLower(c.Unit))

	return specifiedFontSize{kind: fontSizeLength, length: l, absoluteUnit: absolute}, ok
}
