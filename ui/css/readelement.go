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
	FromFont bool
	Length   specifiedLength
}

// readThickness reads from-font or a length.
func readThickness(c Component) (specifiedThickness, bool) {
	if isWord(c, "from-font") {
		return specifiedThickness{FromFont: true}, true
	}
	length, ok := readLength(c)

	return specifiedThickness{Length: length}, ok
}

// specifiedWidth is a border or stroke width as declared: thin, medium or
// thick as their pixels, or a length.
type specifiedWidth struct {
	Named  bool
	Pixels float32
	Length specifiedLength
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

// specifiedTabSize is tab-size as declared: a number of spaces, or a length.
type specifiedTabSize struct {
	Spaces bool
	Count  Dim
	Length specifiedLength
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

// specifiedTolerance is fit-tolerance as declared: normal, infinite, or a
// length.
type specifiedTolerance struct {
	Normal, Infinite bool
	Length           specifiedLength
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
	Kind   lineHeightKind
	Factor float32
	Math   Dim
	Length specifiedLength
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
	Kind    stretchKind
	Percent float32
	Math    Dim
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
	Kind   weightKind
	Number float32
	Math   Dim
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

// specifiedWhole is an integer as declared: the number written, or math
// worked out on the element; each longhand rounds it its own way.
type specifiedWhole struct {
	Plain bool
	Num   float64
	Math  Dim
}

// readWhole reads a number or math of numbers.
func readWhole(c Component) (specifiedWhole, bool) {
	if c.Kind == Number {
		return specifiedWhole{Plain: true, Num: c.Num}, true
	}
	d, err := parseDim(c)

	return specifiedWhole{Math: d}, err == nil
}

// specifiedCount is column-count as declared: auto, or a whole number.
type specifiedCount struct {
	Auto  bool
	Whole specifiedWhole
}

// readCount reads auto or a whole number.
func readCount(c Component) (specifiedCount, bool) {
	if isWord(c, kwAuto) {
		return specifiedCount{Auto: true}, true
	}
	whole, ok := readWhole(c)

	return specifiedCount{Whole: whole}, ok
}

// specifiedLines is hyphenate-limit-lines as declared: no-limit, or a
// whole number.
type specifiedLines struct {
	NoLimit bool
	Whole   specifiedWhole
}

// readLines reads no-limit or a whole number.
func readLines(c Component) (specifiedLines, bool) {
	if isWord(c, kwNoLimit) {
		return specifiedLines{NoLimit: true}, true
	}
	whole, ok := readWhole(c)

	return specifiedLines{Whole: whole}, ok
}

// specifiedGridLine is a grid line as declared: auto, a span, a name, a
// whole number, in any mix.
type specifiedGridLine struct {
	Span     bool
	Name     string
	Numbered bool
	N        specifiedWhole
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

// specifiedBaselineShift is baseline-shift as declared: a word, or a length.
type specifiedBaselineShift struct {
	Word   string
	Length specifiedLength
}

// readBaselineShift reads a word or a length.
func readBaselineShift(c Component) (specifiedBaselineShift, bool) {
	if c.Kind == Ident {
		return specifiedBaselineShift{Word: strings.ToLower(c.Text)}, true
	}
	length, ok := readLength(c)

	return specifiedBaselineShift{Length: length}, ok
}

// specifiedSizeAdjust is font-size-adjust as declared: none, or a metric
// and from-font or a number.
type specifiedSizeAdjust struct {
	None     bool
	Metric   computed.FontMetric
	FromFont bool
	Value    Dim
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

// specifiedEmphasis is text-emphasis-style as declared: a string, none,
// or marks, filled or open and a shape.
type specifiedEmphasis struct {
	Text   string
	Quoted bool
	None   bool
	Marks  emphasisMarks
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

// specifiedHyphenChars is hyphenate-limit-chars as declared: one to three
// limits, each auto or a whole number.
type specifiedHyphenChars struct {
	Count  int
	Auto   [3]bool
	Limits [3]specifiedWhole
}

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
	Kind         fontSizeKind
	Keyword      int8
	Length       specifiedLength
	AbsoluteUnit bool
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
