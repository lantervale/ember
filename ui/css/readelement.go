package css

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/values"
)

// The longhands of one length-percentage, a keyword or two beside it, that
// the element works out: read here with nothing of the element, resolved in
// resolveelement.go.

// readThickness reads from-font or a length.
func readThickness(c Component) (values.Thickness, bool) {
	if isWord(c, "from-font") {
		return values.Thickness{FromFont: true}, true
	}
	length, ok := readLength(c)

	return values.Thickness{Length: length}, ok
}

// readWidth reads a width keyword or a length.
func readWidth(c Component) (values.Width, bool) {
	switch {
	case isWord(c, kwThin):
		return values.Width{Named: true, Pixels: 1}, true
	case isWord(c, "medium"):
		return values.Width{Named: true, Pixels: 3}, true
	case isWord(c, kwThick):
		return values.Width{Named: true, Pixels: 5}, true
	}
	length, ok := readLength(c)

	return values.Width{Length: length}, ok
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
func readTabSize(c Component) (values.TabSize, bool) {
	if d, err := parseDim(c); err == nil && d.Type() == typeNumber {
		return values.TabSize{Spaces: true, Count: d}, true
	}
	length, ok := readLength(c)

	return values.TabSize{Length: length}, ok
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
func readTolerance(c Component) (values.Tolerance, bool) {
	switch {
	case isWord(c, kwNormal):
		return values.Tolerance{Normal: true}, true
	case isWord(c, kwInfinite):
		return values.Tolerance{Infinite: true}, true
	}
	length, ok := readLength(c)

	return values.Tolerance{Length: length}, ok
}

// readLineHeight reads normal, a number, a math function or a length.
func readLineHeight(c Component) (values.LineHeight, bool) {
	switch {
	case isWord(c, "normal"):
		return values.LineHeight{Kind: values.LineHeightNormal}, true
	case c.Kind == Number:
		return values.LineHeight{Kind: values.LineHeightFactor, Factor: float32(c.Num)}, true
	case c.Kind == Function:
		d, err := parseDim(c)
		return values.LineHeight{Kind: values.LineHeightMath, Math: d}, err == nil
	}
	length, ok := readLength(c)

	return values.LineHeight{Kind: values.LineHeightLength, Length: length}, ok
}

// readNumber reads a number, math of numbers included, as its Dim waiting
// for the element's units.
func readNumber(c Component) (Dim, bool) {
	d, err := parseDim(c)

	return d, err == nil
}

// readStretch reads a math function, a keyword or a percentage; anything
// else is normal.
func readStretch(c Component) (values.Stretch, bool) {
	if c.Kind == Function {
		d, err := parseDim(c)
		return values.Stretch{Kind: values.StretchMath, Math: d}, err == nil
	}
	if w, ok := fontStretch(c); ok {
		return values.Stretch{Kind: values.StretchPercent, Percent: w}, true
	}

	return values.Stretch{Kind: values.StretchPercent, Percent: 100}, true
}

// readWeight reads a keyword, a math function or a number.
func readWeight(c Component) (values.Weight, bool) {
	switch {
	case isWord(c, "normal"):
		return values.Weight{Kind: values.WeightNormal}, true
	case isWord(c, "bold"):
		return values.Weight{Kind: values.WeightBold}, true
	case isWord(c, "bolder"):
		return values.Weight{Kind: values.WeightBolder}, true
	case isWord(c, "lighter"):
		return values.Weight{Kind: values.WeightLighter}, true
	case c.Kind == Function:
		d, err := parseDim(c)
		return values.Weight{Kind: values.WeightMath, Math: d}, err == nil
	}

	return values.Weight{Number: float32(math.Round(c.Num))}, true
}

// readWhole reads a number or math of numbers.
func readWhole(c Component) (values.Whole, bool) {
	if c.Kind == Number {
		return values.Whole{Plain: true, Num: c.Num}, true
	}
	d, err := parseDim(c)

	return values.Whole{Math: d}, err == nil
}

// readCount reads auto or a whole number.
func readCount(c Component) (values.Count, bool) {
	if isWord(c, kwAuto) {
		return values.Count{Auto: true}, true
	}
	whole, ok := readWhole(c)

	return values.Count{Whole: whole}, ok
}

// readLines reads no-limit or a whole number.
func readLines(c Component) (values.Lines, bool) {
	if isWord(c, kwNoLimit) {
		return values.Lines{NoLimit: true}, true
	}
	whole, ok := readWhole(c)

	return values.Lines{Whole: whole}, ok
}

// readGridLine reads a grid line's words and number.
func readGridLine(v []Component) (values.GridLine, bool) {
	if len(v) == 0 {
		return values.GridLine{}, false
	}

	var g values.GridLine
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
				return values.GridLine{}, false
			}
		}
	}

	return g, true
}

// readBaselineShift reads a word or a length.
func readBaselineShift(c Component) (values.BaselineShift, bool) {
	if c.Kind == Ident {
		return values.BaselineShift{Word: strings.ToLower(c.Text)}, true
	}
	length, ok := readLength(c)

	return values.BaselineShift{Length: length}, ok
}

// readSizeAdjust reads none, or an optional metric then from-font or a
// number.
func readSizeAdjust(v []Component) (values.SizeAdjust, bool) {
	if len(v) == 0 {
		return values.SizeAdjust{}, false
	}
	if isWord(v[0], kwNone) {
		return values.SizeAdjust{None: true}, true
	}

	var s values.SizeAdjust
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
func readEmphasis(v []Component) (values.Emphasis, bool) {
	if len(v) == 0 {
		return values.Emphasis{}, false
	}
	if v[0].Kind == String {
		return values.Emphasis{Text: cssString(v[0].Text), Quoted: true}, true
	}
	if isWord(v[0], kwNone) {
		return values.Emphasis{None: true}, true
	}
	marks, _ := readEmphasisStyle(v)

	return values.Emphasis{Marks: marks}, true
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
func readHyphenChars(v []Component) (values.HyphenChars, bool) {
	if len(v) == 0 || len(v) > 3 {
		return values.HyphenChars{}, false
	}

	chars := values.HyphenChars{Count: len(v)}
	for i, c := range v {
		if isWord(c, kwAuto) {
			chars.Auto[i] = true
			continue
		}
		limit, ok := readWhole(c)
		if !ok {
			return values.HyphenChars{}, false
		}
		chars.Limits[i] = limit
	}

	return chars, true
}

// readFontSize reads a keyword, smaller, larger or a length-percentage.
func readFontSize(c Component) (values.FontSize, bool) {
	if c.Kind == Ident {
		switch w := strings.ToLower(c.Text); w {
		case "smaller":
			return values.FontSize{Kind: values.FontSizeSmaller}, true
		case "larger":
			return values.FontSize{Kind: values.FontSizeLarger}, true
		default:
			i := slices.Index(fontKeywords, w)
			if i < 0 {
				return values.FontSize{}, false
			}
			return values.FontSize{Kind: values.FontSizeKeyword, Keyword: int8(i + 1)}, true //nolint:gosec // one of eight
		}
	}
	l, ok := readLength(c)
	absolute := c.Kind == Dimension && !fontRelative(strings.ToLower(c.Unit))

	return values.FontSize{Kind: values.FontSizeLength, Length: l, AbsoluteUnit: absolute}, ok
}
