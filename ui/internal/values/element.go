package values

import "github.com/lantervale/ember/ui/internal/computed"

// Thickness is text-decoration-thickness as declared: from-font, or a
// length.
type Thickness struct {
	FromFont bool
	Length   Size
}

// Width is a border or stroke width as declared: thin, medium or thick as
// their pixels, or a length.
type Width struct {
	Named  bool
	Pixels float32
	Length Size
}

// TabSize is tab-size as declared: a number of spaces, or a length.
type TabSize struct {
	Spaces bool
	Count  Dim
	Length Size
}

// Tolerance is fit-tolerance as declared: normal, infinite, or a length.
type Tolerance struct {
	Normal, Infinite bool
	Length           Size
}

// LineHeightKind is how line-height is written.
type LineHeightKind uint8

const (
	LineHeightNormal LineHeightKind = iota
	// LineHeightFactor is a number, a multiple of the font size.
	LineHeightFactor
	// LineHeightMath is a math function, a number or a length by its type,
	// worked out on the element.
	LineHeightMath
	// LineHeightLength is a length-percentage.
	LineHeightLength
)

// LineHeight is line-height as declared.
type LineHeight struct {
	Kind   LineHeightKind
	Factor float32
	Math   Dim
	Length Size
}

// StretchKind is how font-stretch is written.
type StretchKind uint8

const (
	// StretchPercent is a keyword's percentage or a percentage.
	StretchPercent StretchKind = iota
	// StretchMath is a math function, worked out on the element.
	StretchMath
)

// Stretch is font-stretch as declared.
type Stretch struct {
	Kind    StretchKind
	Percent float32
	Math    Dim
}

// WeightKind is how font-weight is written.
type WeightKind uint8

const (
	// WeightNumber is a number, rounded.
	WeightNumber WeightKind = iota
	WeightNormal
	WeightBold
	// WeightBolder and WeightLighter step from the parent's weight.
	WeightBolder
	WeightLighter
	// WeightMath is a math function, worked out on the element and
	// clamped to 1–1000.
	WeightMath
)

// Weight is font-weight as declared.
type Weight struct {
	Kind   WeightKind
	Number float32
	Math   Dim
}

// Whole is an integer as declared: the number written, or math worked out
// on the element; each longhand rounds it its own way.
type Whole struct {
	Plain bool
	Num   float64
	Math  Dim
}

// Count is column-count as declared: auto, or a whole number.
type Count struct {
	Auto  bool
	Whole Whole
}

// Lines is hyphenate-limit-lines as declared: no-limit, or a whole number.
type Lines struct {
	NoLimit bool
	Whole   Whole
}

// GridLine is a grid line as declared: auto, a span, a name, a whole
// number, in any mix.
type GridLine struct {
	Span     bool
	Name     string
	Numbered bool
	N        Whole
}

// BaselineShift is baseline-shift as declared: a word, or a length.
type BaselineShift struct {
	Word   string
	Length Size
}

// SizeAdjust is font-size-adjust as declared: none, or a metric and
// from-font or a number.
type SizeAdjust struct {
	None     bool
	Metric   computed.FontMetric
	FromFont bool
	Value    Dim
}

// EmphasisMarks are a text-emphasis-style's fill and shape as given, ""
// for one left out.
type EmphasisMarks struct {
	Fill, Shape string
}

// Emphasis is text-emphasis-style as declared: a string, none, or marks,
// filled or open and a shape.
type Emphasis struct {
	Text   string
	Quoted bool
	None   bool
	Marks  EmphasisMarks
}

// HyphenChars is hyphenate-limit-chars as declared: one to three limits,
// each auto or a whole number.
type HyphenChars struct {
	Count  int
	Auto   [3]bool
	Limits [3]Whole
}

// FontSizeKind is how font-size was declared.
type FontSizeKind uint8

const (
	// FontSizeLength is a length-percentage.
	FontSizeLength FontSizeKind = iota
	// FontSizeKeyword is one of the eight absolute-size keywords.
	FontSizeKeyword
	FontSizeSmaller
	FontSizeLarger
)

// FontSize is font-size as declared: a keyword of the table, smaller or
// larger, or a length-percentage, absolute when its unit is not the font's
// own.
type FontSize struct {
	Kind         FontSizeKind
	Keyword      int8
	Length       Size
	AbsoluteUnit bool
}
