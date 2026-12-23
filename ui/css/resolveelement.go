//ember:token-free
package css

import (
	"math"
	"unique"

	"github.com/lantervale/ember/ui/internal/computed"
)

// The specified values of readelement.go worked out on the element.

// resolveSpacing is a letter or word spacing: a length, or a percentage of
// the font size, math worked out at the font size.
func (x *ctx) resolveSpacing(s specifiedLength) computed.Spacing {
	l := x.resolveLength(s)
	if l.Calc != (unique.Handle[computed.Calc]{}) {
		return computed.Spacing{Px: l.At(x.em)}
	}

	return computed.Spacing{Px: l.Px, Percent: l.Percent}
}

// resolvePixels is a length's pixels on the element.
func (x *ctx) resolvePixels(s specifiedLength) float32 { return x.resolveLength(s).Px }

// resolveWidth is a width's pixels: a keyword's, or a length's on the
// element.
func (x *ctx) resolveWidth(s specifiedWidth) float32 {
	if s.named {
		return s.pixels
	}

	return x.resolveLength(s.length).Px
}

// resolveThickness is a decoration's thickness: none for from-font, the
// length otherwise.
func (x *ctx) resolveThickness(s specifiedThickness) computed.Length {
	if s.fromFont {
		return computed.Length{Kind: computed.None}
	}

	return x.resolveLength(s.length)
}

// resolveCorner is a corner's two radii on the element.
func (x *ctx) resolveCorner(s specifiedCorner) computed.Size[computed.Length] {
	return computed.Size[computed.Length]{Width: x.resolveLength(s[0]), Height: x.resolveLength(s[1])}
}

// resolveTabSize is a tab size: its count of spaces worked out, or its
// length's pixels.
func (x *ctx) resolveTabSize(s specifiedTabSize) computed.TabSize {
	if s.spaces {
		d := s.count
		count := computed.Finite(d.Absolute(x.units(&d)).Resolve(0), math.MaxFloat32)

		return computed.TabSize{Spaces: count}
	}

	return computed.TabSize{Px: x.resolveLength(s.length).Px, Length: true}
}

// resolvePosition is a position's two offsets on the element.
func (x *ctx) resolvePosition(s specifiedPosition) computed.BackgroundPosition {
	return computed.BackgroundPosition{X: x.resolveLength(s.X), Y: x.resolveLength(s.Y),
		FromRight: s.Right, FromBottom: s.Bottom}
}

// resolveTolerance is fit-tolerance: normal, infinite, or its length on
// the element.
func (x *ctx) resolveTolerance(s specifiedTolerance) computed.FitTolerance {
	switch {
	case s.normal:
		return computed.FitTolerance{Normal: true}
	case s.infinite:
		return computed.FitTolerance{Infinite: true}
	}

	return computed.FitTolerance{Length: x.resolveLength(s.length)}
}

// resolveLineHeight is a line height: normal, a factor of the font size, or
// pixels, math worked out at the font size and a number's result a factor.
func (x *ctx) resolveLineHeight(s specifiedLineHeight) computed.LineHeight {
	switch s.kind {
	case lineHeightNormal:
		return computed.LineHeight{Normal: true}
	case lineHeightFactor:
		return computed.LineHeight{Factor: s.factor}
	case lineHeightMath:
		d := s.math
		v := computed.Finite(d.Absolute(x.units(&d)).Resolve(float64(x.em)), math.MaxFloat32)
		if d.Type() == typeNumber {
			return computed.LineHeight{Factor: v}
		}

		return computed.LineHeight{Px: max(v, 0)}
	case lineHeightLength:
	}

	return computed.LineHeight{Px: x.resolveLength(s.length).At(x.em)}
}

// resolveNumber is a number on the element, its math worked out.
func (x *ctx) resolveNumber(d Dim) float32 {
	return computed.Finite(d.Absolute(x.units(&d)).Resolve(1), math.MaxFloat32)
}

// resolveFraction is a number on the element clamped to 0–1.
func (x *ctx) resolveFraction(d Dim) float32 {
	return float32(clamp01(float64(x.resolveNumber(d))))
}

// resolveStretch is font-stretch's percentage, math worked out on the
// element against 100 and never below 0.
func (x *ctx) resolveStretch(s specifiedStretch) float32 {
	if s.kind == stretchMath {
		d := s.math
		percent := d.Absolute(x.units(&d)).Resolve(100)

		return computed.Finite(max(percent, 0), math.MaxFloat32)
	}

	return s.percent
}

// resolveWeight is font-weight: a number, normal, bold, or a step from
// the parent's weight.
func (x *ctx) resolveWeight(s specifiedWeight) float32 {
	p := x.parent.Font.Weight
	switch s.kind {
	case weightNormal:
		return 400
	case weightBold:
		return 700
	case weightBolder:
		switch {
		case p < 350:
			return 400
		case p < 550:
			return 700
		case p < 900:
			return 900
		}

		return p
	case weightLighter:
		switch {
		case p < 100:
			return p
		case p < 550:
			return 100
		case p < 750:
			return 400
		}

		return 700
	case weightMath:
		return clampf(x.resolveNumber(s.math), 1, 1000)
	case weightNumber:
	}

	return s.number
}

// resolveWhole is an integer on the element: the number written cut to
// its integer, or its math worked out and rounded to the nearest, halves
// up.
func (x *ctx) resolveWhole(s specifiedWhole) int {
	if s.plain {
		return int(s.num)
	}

	return int(math.Floor(float64(x.resolveNumber(s.math)) + 0.5))
}

// resolveAtLeastOne is an integer on the element, never below 1.
func (x *ctx) resolveAtLeastOne(s specifiedWhole) int {
	return max(x.resolveWhole(s), 1)
}

// resolveCount is column-count: 0 for auto, else at least 1.
func (x *ctx) resolveCount(s specifiedCount) int {
	if s.auto {
		return 0
	}

	return max(x.resolveWhole(s.whole), 1)
}

// resolveLines is hyphenate-limit-lines: no limit, or a count never below 0.
func (x *ctx) resolveLines(s specifiedLines) computed.HyphenLines {
	if s.noLimit {
		return computed.HyphenLines{NoLimit: true}
	}

	return computed.HyphenLines{N: max(x.resolveWhole(s.whole), 0)}
}

// resolveGridLine is a grid line: its name, and its number as a span of
// at least 1 or as the line.
func (x *ctx) resolveGridLine(s specifiedGridLine) computed.GridLine {
	g := computed.GridLine{Name: s.name}
	n := 0
	if s.numbered {
		n = x.resolveWhole(s.n)
	}
	if s.span {
		g.Span = max(n, 1)
	} else {
		g.Line = n
	}

	return g
}

// resolveBaselineShift is baseline-shift: its word, or its length on the
// element.
func (x *ctx) resolveBaselineShift(s specifiedBaselineShift) computed.BaselineShift {
	if s.word != "" {
		return computed.BaselineShift{Word: s.word}
	}

	return computed.BaselineShift{Length: x.resolveLength(s.length)}
}

// resolveSizeAdjust is font-size-adjust: none, the font's own ratio for
// from-font, else the number worked out and never below 0.
func (x *ctx) resolveSizeAdjust(s specifiedSizeAdjust) computed.FontSizeAdjust {
	if s.none {
		return computed.FontSizeAdjust{}
	}
	adjust := computed.FontSizeAdjust{Set: true, Metric: s.metric}
	if s.fromFont {
		adjust.Value = x.fontRatio(s.metric)
		return adjust
	}
	adjust.Value = max(x.resolveNumber(s.value), 0)

	return adjust
}

// resolveEmphasis is text-emphasis-style's computed text: the string,
// none, or the marks, the shape circle by default, sesame in vertical text.
func (x *ctx) resolveEmphasis(s specifiedEmphasis) string {
	if s.quoted {
		return s.text
	}
	if s.none {
		return kwNone
	}
	shape := s.marks.shape
	if shape == "" {
		shape = kwCircle
		if x.c.Mode.Vertical() {
			shape = kwSesame
		}
	}
	if s.marks.fill == kwOpen {
		return kwOpen + " " + shape
	}

	return shape
}

// resolveFloat is float: its side, inline-start and inline-end by the
// element's direction.
func (x *ctx) resolveFloat(word string) computed.Float {
	sides := map[string]computed.Float{
		kwNone:  computed.FloatNone,
		kwLeft:  computed.FloatLeft,
		kwRight: computed.FloatRight,
	}

	return sidedWord(x, word, sides, computed.FloatLeft, computed.FloatRight)
}

// resolveClear is clear: its side, inline-start and inline-end by the
// element's direction.
func (x *ctx) resolveClear(word string) computed.Clear {
	sides := map[string]computed.Clear{
		kwNone:  computed.ClearNone,
		kwLeft:  computed.ClearLeft,
		kwRight: computed.ClearRight,
		"both":  computed.ClearBoth,
	}

	return sidedWord(x, word, sides, computed.ClearLeft, computed.ClearRight)
}

// resolveLineCount is flex-line-count on the element: at least 1, a
// value beyond int32 held there.
func (x *ctx) resolveLineCount(s specifiedWhole) int {
	f := s.num
	if !s.plain {
		f = float64(x.resolveNumber(s.math))
	}
	if math.IsNaN(f) || f < 1 {
		return 1
	}

	return int(math.Floor(min(f, math.MaxInt32) + 0.5))
}

// resolveHyphenChars is hyphenate-limit-chars on the element: the limits
// given, the ones left unsaid auto or copied as the shorthand's rule says.
func (x *ctx) resolveHyphenChars(s specifiedHyphenChars) computed.HyphenChars {
	chars := computed.HyphenChars{Count: s.count}
	for i := range s.count {
		if s.auto[i] {
			chars.Limits[i] = computed.HyphenLimit{Auto: true}
			continue
		}
		chars.Limits[i] = computed.HyphenLimit{N: x.resolveWhole(s.limits[i])}
	}
	if s.count < 2 {
		chars.Limits[1] = computed.HyphenLimit{Auto: true}
	}
	if s.count < 3 {
		chars.Limits[2] = chars.Limits[1]
	}

	return unsaid(chars)
}

// resolvePerspectiveOrigin is perspective-origin on the element: the
// position, an offset from the right or the bottom turned round.
func (x *ctx) resolvePerspectiveOrigin(s specifiedPosition) computed.Size[computed.Length] {
	at := computed.Size[computed.Length]{Width: x.resolveLength(s.X), Height: x.resolveLength(s.Y)}
	if s.Right {
		at.Width = rest(at.Width)
	}
	if s.Bottom {
		at.Height = rest(at.Height)
	}

	return at
}

// resolveFontSize is font-size on the element, and sets the font's keyword
// and whether its size is absolute as it goes: a keyword's size from its
// table, smaller and larger a fifth off or on the parent's, a length on the
// element, a percentage of the parent's size.
func (x *ctx) resolveFontSize(s specifiedFontSize) float32 {
	f, p := &x.c.Font, x.parent.Font
	if x.root {
		p = x.env.initialStyle().Font
	}
	f.Keyword = 0
	switch s.kind {
	case fontSizeSmaller:
		return x.parent.Font.Size / 1.2
	case fontSizeLarger:
		return x.parent.Font.Size * 1.2
	case fontSizeKeyword:
		f.Absolute = false
		f.Keyword = s.keyword
		return x.keywordSize(s.keyword, x.monospace(f))
	case fontSizeLength:
	}
	f.Absolute = p.Absolute || s.absoluteUnit
	l := x.resolveLength(s.length)

	return l.Px + l.Percent*x.parent.Font.Size/100
}
