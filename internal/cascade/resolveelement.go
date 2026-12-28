package cascade

import (
	"math"
	"unique"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The specified values of readelement.go worked out on the element.

// resolveSpacing is a letter or word spacing: a length, or a percentage of
// the font size, math worked out at the font size.
func (x *ctx) resolveSpacing(s values.Size) computed.Spacing {
	l := x.resolveLength(s)
	if l.Calc != (unique.Handle[computed.Calc]{}) {
		return computed.Spacing{Px: l.At(x.em)}
	}

	return computed.Spacing{Px: l.Px, Percent: l.Percent}
}

// resolvePixels is a length's pixels on the element.
func (x *ctx) resolvePixels(s values.Size) float32 { return x.resolveLength(s).Px }

// resolveWidth is a width's pixels: a keyword's, or a length's on the
// element.
func (x *ctx) resolveWidth(s values.Width) float32 {
	if s.Named {
		return s.Pixels
	}

	return x.resolveLength(s.Length).Px
}

// resolveThickness is a decoration's thickness: none for from-font, the
// length otherwise.
func (x *ctx) resolveThickness(s values.Thickness) computed.Length {
	if s.FromFont {
		return computed.Length{Kind: computed.None}
	}

	return x.resolveLength(s.Length)
}

// resolveCorner is a corner's two radii on the element, never below zero.
func (x *ctx) resolveCorner(s values.Corner) computed.Size[computed.Length] {
	return computed.Size[computed.Length]{
		Width:  x.resolveRadius(s[0]),
		Height: x.resolveRadius(s[1]),
	}
}

// resolveRadius is one radius of a corner, held to 0 as a calculation is; one a
// script's typed OM set below zero keeps its value, as Chrome's does, and is drawn
// as 0 (Floored).
func (x *ctx) resolveRadius(s values.Size) computed.Length {
	radius := x.resolveLength(s)
	if s.IsScripted() {
		radius.Floored = true

		return radius
	}

	return radius.NotBelowZero()
}

// resolveTabSize is a tab size: its count of spaces worked out, or its
// length's pixels.
func (x *ctx) resolveTabSize(s values.TabSize) computed.TabSize {
	if s.Spaces {
		d := s.Count
		count := computed.Finite(d.Absolute(x.Units(&d)).Resolve(0), math.MaxFloat32)

		return computed.TabSize{Spaces: count}
	}

	return computed.TabSize{Px: x.resolveLength(s.Length).Px, Length: true}
}

// resolvePosition is a position's two offsets on the element.
func (x *ctx) resolvePosition(s values.Position) computed.BackgroundPosition {
	return computed.BackgroundPosition{X: x.resolveLength(s.X), Y: x.resolveLength(s.Y),
		FromRight: s.Right, FromBottom: s.Bottom}
}

// resolveTolerance is fit-tolerance: normal, infinite, or its length on
// the element.
func (x *ctx) resolveTolerance(s values.Tolerance) computed.FitTolerance {
	switch {
	case s.Normal:
		return computed.FitTolerance{Normal: true}
	case s.Infinite:
		return computed.FitTolerance{Infinite: true}
	}

	return computed.FitTolerance{Length: x.resolveLength(s.Length)}
}

// resolveLineHeight is a line height: normal, a factor of the font size, or
// pixels, math worked out at the font size and a number's result a factor.
func (x *ctx) resolveLineHeight(s values.LineHeight) computed.LineHeight {
	switch s.Kind {
	case values.LineHeightNormal:
		return computed.LineHeight{Normal: true}
	case values.LineHeightFactor:
		return computed.LineHeight{Factor: s.Factor}
	case values.LineHeightMath:
		d := s.Math
		v := computed.Finite(d.Absolute(x.Units(&d)).Resolve(float64(x.em)), math.MaxFloat32)
		if d.Type() == values.Number {
			return computed.LineHeight{Factor: v}
		}

		return computed.LineHeight{Px: max(v, 0)}
	case values.LineHeightLength:
	}

	return computed.LineHeight{Px: x.resolveLength(s.Length).At(x.em)}
}

// resolveNumber is a number on the element, its math worked out.
func (x *ctx) resolveNumber(d values.Dim) float32 {
	return computed.Finite(d.Absolute(x.Units(&d)).Resolve(1), math.MaxFloat32)
}

// resolveFraction is a number on the element clamped to 0–1.
func (x *ctx) resolveFraction(d values.Dim) float32 {
	return min(max(x.resolveNumber(d), 0), 1)
}

// resolveStretch is font-stretch's percentage, math worked out on the
// element against 100 and never below 0.
func (x *ctx) resolveStretch(s values.Stretch) float32 {
	if s.Kind == values.StretchMath {
		d := s.Math
		percent := d.Absolute(x.Units(&d)).Resolve(100)

		return computed.Finite(max(percent, 0), math.MaxFloat32)
	}

	return s.Percent
}

// resolveWeight is font-weight: a number, normal, bold, or a step from
// the parent's weight.
func (x *ctx) resolveWeight(s values.Weight) float32 {
	p := x.parent.Font.Weight
	switch s.Kind {
	case values.WeightNormal:
		return 400
	case values.WeightBold:
		return 700
	case values.WeightBolder:
		switch {
		case p < 350:
			return 400
		case p < 550:
			return 700
		case p < 900:
			return 900
		}

		return p
	case values.WeightLighter:
		switch {
		case p < 100:
			return p
		case p < 550:
			return 100
		case p < 750:
			return 400
		}

		return 700
	case values.WeightMath:
		return clampf(x.resolveNumber(s.Math), 1, 1000)
	case values.WeightNumber:
	}

	return s.Number
}

// resolveWhole is an integer on the element: the number written cut to
// its integer, or its math worked out and rounded to the nearest, halves
// up.
func (x *ctx) resolveWhole(s values.Whole) int {
	if s.Plain {
		return computed.Whole(math.Trunc(s.Num))
	}

	return computed.Whole(float64(x.resolveNumber(s.Math)))
}

// resolveAtLeastOne is an integer on the element, never below 1.
func (x *ctx) resolveAtLeastOne(s values.Whole) int {
	return max(x.resolveWhole(s), 1)
}

// resolveCount is column-count: 0 for auto, else at least 1.
func (x *ctx) resolveCount(s values.Count) int {
	if s.Auto {
		return 0
	}

	return max(x.resolveWhole(s.Whole), 1)
}

// resolveLines is hyphenate-limit-lines: no limit, or a count never below 0.
func (x *ctx) resolveLines(s values.Lines) computed.HyphenLines {
	if s.NoLimit {
		return computed.HyphenLines{NoLimit: true}
	}

	return computed.HyphenLines{N: max(x.resolveWhole(s.Whole), 0)}
}

// resolveGridLine is a grid line: its name, and its number as a span of
// at least 1 or as the line.
func (x *ctx) resolveGridLine(s values.GridLine) computed.GridLine {
	g := computed.GridLine{Name: s.Name}
	n := 0
	if s.Numbered {
		n = x.resolveWhole(s.N)
	}
	if s.Span {
		g.Span = max(n, 1)
	} else {
		g.Line = n
	}

	return g
}

// resolveBaselineShift is baseline-shift: its word, or its length on the
// element.
func (x *ctx) resolveBaselineShift(s values.BaselineShift) computed.BaselineShift {
	if s.Word != "" {
		return computed.BaselineShift{Word: s.Word}
	}

	return computed.BaselineShift{Length: x.resolveLength(s.Length)}
}

// resolveSizeAdjust is font-size-adjust: none, the font's own ratio for
// from-font, else the number worked out and never below 0.
func (x *ctx) resolveSizeAdjust(s values.SizeAdjust) computed.FontSizeAdjust {
	if s.None {
		return computed.FontSizeAdjust{}
	}
	adjust := computed.FontSizeAdjust{Set: true, Metric: s.Metric}
	if s.FromFont {
		adjust.Value = x.fontRatio(s.Metric)
		return adjust
	}
	adjust.Value = max(x.resolveNumber(s.Value), 0)

	return adjust
}

// resolveEmphasis is text-emphasis-style's computed text: the string,
// none, or the marks, the shape circle by default, sesame in vertical text.
func (x *ctx) resolveEmphasis(s values.Emphasis) string {
	if s.Quoted {
		return s.Text
	}
	if s.None {
		return computed.WordNone
	}
	shape := s.Marks.Shape
	if shape == "" {
		shape = computed.WordCircle
		if x.c.Mode.Vertical() {
			shape = computed.WordSesame
		}
	}
	if s.Marks.Fill == computed.WordOpen {
		return computed.WordOpen + " " + shape
	}

	return shape
}

// resolveFloat is float: its side, inline-start and inline-end by the
// element's direction.
func (x *ctx) resolveFloat(side values.FloatSide) computed.Float {
	sides := map[string]computed.Float{
		computed.WordNone:  computed.FloatNone,
		computed.WordLeft:  computed.FloatLeft,
		computed.WordRight: computed.FloatRight,
	}

	return sidedWord(x, string(side), sides, computed.FloatLeft, computed.FloatRight)
}

// resolveClear is clear: its side, inline-start and inline-end by the
// element's direction.
func (x *ctx) resolveClear(side values.ClearSide) computed.Clear {
	sides := map[string]computed.Clear{
		computed.WordNone:  computed.ClearNone,
		computed.WordLeft:  computed.ClearLeft,
		computed.WordRight: computed.ClearRight,
		computed.WordBoth:  computed.ClearBoth,
	}

	return sidedWord(x, string(side), sides, computed.ClearLeft, computed.ClearRight)
}

// resolveLineCount is flex-line-count on the element: at least 1, a
// value beyond int32 held there.
func (x *ctx) resolveLineCount(s values.Whole) int {
	f := s.Num
	if !s.Plain {
		f = float64(x.resolveNumber(s.Math))
	}
	if math.IsNaN(f) || f < 1 {
		return 1
	}

	return int(math.Floor(min(f, math.MaxInt32) + 0.5))
}

// resolveHyphenChars is hyphenate-limit-chars on the element: the limits
// given, the ones left unsaid auto or copied as the shorthand's rule says.
func (x *ctx) resolveHyphenChars(s values.HyphenChars) computed.HyphenChars {
	chars := computed.HyphenChars{Count: s.Count}
	for i := range s.Count {
		if s.Auto[i] {
			chars.Limits[i] = computed.HyphenLimit{Auto: true}
			continue
		}
		chars.Limits[i] = computed.HyphenLimit{N: x.resolveWhole(s.Limits[i])}
	}
	if s.Count < 2 {
		chars.Limits[1] = computed.HyphenLimit{Auto: true}
	}
	if s.Count < 3 {
		chars.Limits[2] = chars.Limits[1]
	}

	return chars.Unsaid()
}

// resolvePerspectiveOrigin is perspective-origin on the element: the
// position, an offset from the right or the bottom turned round.
func (x *ctx) resolvePerspectiveOrigin(s values.Position) computed.Size[computed.Length] {
	at := computed.Size[computed.Length]{Width: x.resolveLength(s.X), Height: x.resolveLength(s.Y)}
	if s.Right {
		at.Width = computed.Rest(at.Width)
	}
	if s.Bottom {
		at.Height = computed.Rest(at.Height)
	}

	return at
}

// resolveFontSize is font-size on the element, and sets the font's keyword
// and whether its size is absolute as it goes: a keyword's size from its
// table, smaller and larger a fifth off or on the parent's, a length on the
// element, a percentage of the parent's size.
func (x *ctx) resolveFontSize(s values.FontSize) float32 {
	f, p := &x.c.Font, x.parent.Font
	if x.root {
		p = x.env.initialStyle().Font
	}
	f.Keyword = 0
	switch s.Kind {
	case values.FontSizeSmaller:
		return x.parent.Font.Size / 1.2
	case values.FontSizeLarger:
		return x.parent.Font.Size * 1.2
	case values.FontSizeKeyword:
		f.Absolute = false
		f.Keyword = s.Keyword
		return x.keywordSize(s.Keyword, x.monospace(f))
	case values.FontSizeLength:
	}
	f.Absolute = p.Absolute || s.AbsoluteUnit
	l := x.resolveLength(s.Length)

	return l.Px + l.Percent*x.parent.Font.Size/100
}

// sidedWord is the keyword word of m, inline-start and inline-end the left or
// the right side as the element's direction has them.
func sidedWord[T any](x *ctx, word string, m map[string]T, left, right T) T {
	switch word {
	case "inline-start":
		if x.c.Dir == computed.RTL {
			return right
		}
		return left
	case "inline-end":
		if x.c.Dir == computed.RTL {
			return left
		}
		return right
	}
	return m[word]
}

// resolveLastLine is text-align-last on the element: match-parent takes
// what its parent's lines go by.
func (x *ctx) resolveLastLine(word string) computed.LastLine {
	if word != computed.MatchParent {
		return computed.LastLine{Word: word}
	}

	return computed.LastLine{
		Word:    word,
		Parents: x.parent.AlignLast.MatchedIn(x.parent.Dir),
	}
}
