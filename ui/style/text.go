package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// WhiteSpaceKind is what WhiteSpace takes: which spaces and line breaks of a text
// are kept, and whether its lines wrap.
type WhiteSpaceKind = computed.WhiteSpace

// The kinds of white space.
const (
	// WhiteSpaceNormal makes one space of several and wraps the lines.
	WhiteSpaceNormal = computed.Normal
	// WhiteSpaceNoWrap is WhiteSpaceNormal on lines that do not wrap.
	WhiteSpaceNoWrap = computed.NoWrapSpace
	// WhiteSpacePre keeps the spaces and the line breaks, on lines that do not wrap.
	WhiteSpacePre = computed.Pre
	// WhiteSpacePreWrap is WhiteSpacePre on lines that wrap.
	WhiteSpacePreWrap = computed.PreWrap
	// WhiteSpacePreLine keeps the line breaks alone, and wraps the lines.
	WhiteSpacePreLine = computed.PreLine
	// WhiteSpaceBreakSpaces is WhiteSpacePreWrap where a line may break after each
	// space, those at its end taking room.
	WhiteSpaceBreakSpaces = computed.BreakSpaces
)

// WhiteSpaceValue is what WhiteSpace is given: a WhiteSpaceKind, a keyword of the
// cascade, or a late value.
type WhiteSpaceValue interface {
	WhiteSpaceKind | Keyword | *Late[WhiteSpaceKind]
}

// WhiteSpace is which spaces and line breaks of a text are kept, and whether its
// lines wrap.
//
//go:noinline
func WhiteSpace[V WhiteSpaceValue](value V) Group {
	return Group{
		declareFrom("white-space-collapse", value, WhiteSpaceKind.Collapse),
		declareFrom("text-wrap-mode", value, WhiteSpaceKind.Wraps),
		declareFrom("white-space-trim", value, trimmedSpaces),
	}
}

// trimmedSpaces is white-space-trim of a white space: no kind trims any.
func trimmedSpaces(WhiteSpaceKind) string { return "" }

// FontWeightKind is what FontWeight takes: how bold a text is.
type FontWeightKind = values.Weight

// The weights with a name.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// WeightNormal is Weight(400).
	WeightNormal = FontWeightKind{Kind: values.WeightNormal}
	// WeightBold is Weight(700).
	WeightBold = FontWeightKind{Kind: values.WeightBold}
	// WeightBolder is a step over the parent's weight.
	WeightBolder = FontWeightKind{Kind: values.WeightBolder}
	// WeightLighter is a step under the parent's weight.
	WeightLighter = FontWeightKind{Kind: values.WeightLighter}
)

// Weight is a weight by its number, from 1, the thinnest, to 1000.
//
//go:noinline
func Weight(number int) FontWeightKind {
	return FontWeightKind{
		Kind:   values.WeightNumber,
		Number: float32(number),
	}
}

// FontWeightValue is what FontWeight is given: a FontWeightKind, a keyword of the
// cascade, or a late value.
type FontWeightValue interface {
	FontWeightKind | Keyword | *Late[FontWeightKind]
}

// FontWeight is how bold an element's text is, which what it holds inherits.
//
//go:noinline
func FontWeight[V FontWeightValue](value V) Declaration {
	return declare[FontWeightKind]("font-weight", value)
}

// FontStyleKind is what FontStyle takes: whether a text leans.
type FontStyleKind = values.FontStyle

// The styles of a font.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	FontStyleNormal = FontStyleKind{}
	// FontStyleItalic is the family's italic, drawn apart from its upright.
	FontStyleItalic = FontStyleKind{Italic: true}
	// FontStyleOblique is the upright, slanted.
	FontStyleOblique = FontStyleKind{Oblique: true}
)

// FontStyleValue is what FontStyle is given: a FontStyleKind, a keyword of the
// cascade, or a late value.
type FontStyleValue interface {
	FontStyleKind | Keyword | *Late[FontStyleKind]
}

// FontStyle is whether an element's text leans, which what it holds inherits.
//
//go:noinline
func FontStyle[V FontStyleValue](value V) Declaration {
	return declare[FontStyleKind]("font-style", value)
}

// FontStretchKind is what FontStretch takes: how wide the letters of a text are, a
// percentage of the family's normal width.
type FontStretchKind = values.Stretch

// The widths with a name, each the percentage it stands for, as a script reads it.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	FontStretchUltraCondensed = FontStretchPercent(50)
	FontStretchExtraCondensed = FontStretchPercent(62.5)
	FontStretchCondensed      = FontStretchPercent(75)
	FontStretchSemiCondensed  = FontStretchPercent(87.5)
	FontStretchNormal         = FontStretchPercent(100)
	FontStretchSemiExpanded   = FontStretchPercent(112.5)
	FontStretchExpanded       = FontStretchPercent(125)
	FontStretchExtraExpanded  = FontStretchPercent(150)
	FontStretchUltraExpanded  = FontStretchPercent(200)
)

// FontStretchPercent is a width by its percentage of the normal one, from 0.
//
//go:noinline
func FontStretchPercent(percent float64) FontStretchKind {
	return FontStretchKind{
		Kind:    values.StretchPercent,
		Percent: float32(percent),
	}
}

// FontStretchValue is what FontStretch is given: a FontStretchKind, a keyword of
// the cascade, or a late value.
type FontStretchValue interface {
	FontStretchKind | Keyword | *Late[FontStretchKind]
}

// FontStretch is how wide an element's letters are, the face of its family nearest
// that width, which what it holds inherits.
//
//go:noinline
func FontStretch[V FontStretchValue](value V) Declaration {
	return declare[FontStretchKind]("font-stretch", value)
}

// TextOverflowKind is what TextOverflow takes: how a cut line of text ends. It is
// made by name: TextClip, TextEllipsis.
type TextOverflowKind struct {
	ellipsis bool
}

// The ends of a cut line: at the edge, or on an ellipsis.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	TextClip     = TextOverflowKind{}
	TextEllipsis = TextOverflowKind{ellipsis: true}
)

// TextOverflowValue is what TextOverflow is given: a TextOverflowKind, a keyword of
// the cascade, or a late value.
type TextOverflowValue interface {
	TextOverflowKind | Keyword | *Late[TextOverflowKind]
}

// TextOverflow is how a line ends that its element cuts, one whose Overflow is not
// OverflowVisible.
//
//go:noinline
func TextOverflow[V TextOverflowValue](value V) Declaration {
	return declareFrom("text-overflow", value, endsOnEllipsis)
}

// endsOnEllipsis is the engine's value of kind: whether a cut line shows an ellipsis.
func endsOnEllipsis(kind TextOverflowKind) bool {
	return kind.ellipsis
}

// OverflowWrapKind is what OverflowWrap takes: whether a word too long for its line
// is cut.
type OverflowWrapKind = values.OverflowWrap

// The ways of a word too long for its line.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// OverflowWrapNormal lets it out of the line.
	OverflowWrapNormal = OverflowWrapKind{}
	// OverflowWrapBreakWord cuts it.
	OverflowWrapBreakWord = OverflowWrapKind{BreakWord: true}
	// OverflowWrapAnywhere cuts it, and MinContent counts the cuts.
	OverflowWrapAnywhere = OverflowWrapKind{BreakWord: true, Anywhere: true}
)

// OverflowWrapValue is what OverflowWrap is given: an OverflowWrapKind, a keyword of
// the cascade, or a late value.
type OverflowWrapValue interface {
	OverflowWrapKind | Keyword | *Late[OverflowWrapKind]
}

// OverflowWrap is whether a word too long for its line is cut.
//
//go:noinline
func OverflowWrap[V OverflowWrapValue](value V) Declaration {
	return declare[OverflowWrapKind]("overflow-wrap", value)
}

// LineHeightKind is what LineHeight takes: how tall a line of text is.
type LineHeightKind = values.LineHeight

// LineHeightNormal is the height the font asks for.
//
//nolint:gochecknoglobals // a constant of a struct type
var LineHeightNormal = LineHeightKind{Kind: values.LineHeightNormal}

// LineHeightTimes is times the font size of each element, from 0: what an element
// holds counts it again on its own.
//
//go:noinline
func LineHeightTimes(times float64) LineHeightKind {
	return LineHeightKind{
		Kind:   values.LineHeightFactor,
		Factor: float32(times),
	}
}

// LineHeightOf is a length, or a percentage of the font size, from 0: what an
// element holds inherits its pixels.
//
//go:noinline
func LineHeightOf(size Size) LineHeightKind {
	return LineHeightKind{
		Kind:   values.LineHeightLength,
		Length: size,
	}
}

// LineHeightValue is what LineHeight is given: a LineHeightKind, a keyword of the
// cascade, or a late value.
type LineHeightValue interface {
	LineHeightKind | Keyword | *Late[LineHeightKind]
}

// LineHeight is how tall an element's lines of text are, which what it holds
// inherits.
//
//go:noinline
func LineHeight[V LineHeightValue](value V) Declaration {
	return declare[LineHeightKind]("line-height", value)
}

// LetterSpacing is the room added after each character, taken away below 0, Auto
// for none: a length, or a percentage of a space's width. What an element holds
// inherits it.
//
//go:noinline
func LetterSpacing[V SizeValue](value V) Declaration {
	return declare[Size]("letter-spacing", value)
}

// WordSpacing is the room added to each space between words, taken away below 0,
// Auto for none: a length, or a percentage of a space's width. What an element
// holds inherits it.
//
//go:noinline
func WordSpacing[V SizeValue](value V) Declaration {
	return declare[Size]("word-spacing", value)
}

// TextIndentKind is what TextIndent takes: how far a block's first line starts in
// from the others, a length or a percentage of the block's width, taken back below
// 0. Hanging indents every line but the first; EachLine also the first after each
// line break. The length is always needed: one left out is Auto, which a sheet
// drops, as CSS refuses hanging alone.
type TextIndentKind = values.Indent

// TextIndentValue is what TextIndent is given: a Size, a TextIndentKind, a keyword
// of the cascade, or a late value of either.
type TextIndentValue interface {
	Size | TextIndentKind | Keyword | *Late[Size] | *Late[TextIndentKind]
}

// TextIndent is how far the first line of an element's text starts in, which what
// it holds inherits.
//
//go:noinline
func TextIndent[V TextIndentValue](value V) Declaration {
	const name = "text-indent"

	switch given := any(value).(type) {
	case Size:
		return declare[TextIndentKind](name, indentOf(given))
	case *Late[Size]:
		return declare[TextIndentKind](name, lateFrom(given, indentOf))
	default:
		return declare[TextIndentKind](name, value)
	}
}

// indentOf is the indent of the first line alone by size.
func indentOf(size Size) TextIndentKind {
	return TextIndentKind{Length: size}
}

// UserSelectKind is what UserSelect takes: whether a selection takes the text of an
// element.
type UserSelectKind = computed.UserSelect

// The ways a selection takes a text.
const (
	// UserSelectText lets a selection take the text.
	UserSelectText = computed.SelectText
	// UserSelectNone leaves the text out of any selection.
	UserSelectNone = computed.SelectNone
	// UserSelectAll takes the element's text whole, or none of it.
	UserSelectAll = computed.SelectAll
)

// UserSelectValue is what UserSelect is given: a UserSelectKind, a keyword of the
// cascade, or a late value.
type UserSelectValue interface {
	UserSelectKind | Keyword | *Late[UserSelectKind]
}

// UserSelect is whether a selection takes the text of an element, which what it
// holds inherits. Initial is auto, which is UserSelectText where it is set.
//
//go:noinline
func UserSelect[V UserSelectValue](value V) Declaration {
	return declare[UserSelectKind]("user-select", value)
}

// TextTransformKind is what TextTransform takes: how the letters of a text are
// drawn, the text itself unchanged.
type TextTransformKind = computed.TextTransform

// The ways to draw letters.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	TextTransformNone      = TextTransformKind{}
	TextTransformUppercase = TextTransformKind{Case: computed.Uppercase}
	TextTransformLowercase = TextTransformKind{Case: computed.Lowercase}
	// TextTransformCapitalize is a capital at the start of each word.
	TextTransformCapitalize = TextTransformKind{Case: computed.Capitalize}
	// TextTransformFullWidth is narrow characters in their wide forms.
	TextTransformFullWidth = TextTransformKind{FullWidth: true}
	// TextTransformFullSizeKana is small kana at full size.
	TextTransformFullSizeKana = TextTransformKind{FullSizeKana: true}
	// TextTransformMathAuto is a letter alone in its text as its mathematical italic.
	TextTransformMathAuto = TextTransformKind{Case: computed.MathAuto}
)

// TextTransformValue is what TextTransform is given: a TextTransformKind, a keyword
// of the cascade, or a late value.
type TextTransformValue interface {
	TextTransformKind | Keyword | *Late[TextTransformKind]
}

// TextTransform is how the letters of an element are drawn, which what it holds
// inherits.
//
//go:noinline
func TextTransform[V TextTransformValue](value V) Declaration {
	return declare[TextTransformKind]("text-transform", value)
}

// TextDecorationLineKind is what TextDecorationLine takes: the lines drawn with a
// text, joined by |, as TextDecorationUnderline | TextDecorationOverline.
type TextDecorationLineKind = computed.DecorationLine

// The lines drawn with a text.
const (
	TextDecorationNone        TextDecorationLineKind = 0
	TextDecorationUnderline                          = computed.Underline
	TextDecorationOverline                           = computed.Overline
	TextDecorationLineThrough                        = computed.LineThrough
)

// TextDecorationLineValue is what TextDecorationLine is given: a
// TextDecorationLineKind, a keyword of the cascade, or a late value.
type TextDecorationLineValue interface {
	TextDecorationLineKind | Keyword | *Late[TextDecorationLineKind]
}

// TextDecorationLine is the lines drawn with the text of an element and all it
// holds, under it, over it or through it. What it holds draws them too, and cannot
// take them away.
//
//go:noinline
func TextDecorationLine[V TextDecorationLineValue](value V) Declaration {
	return declare[TextDecorationLineKind]("text-decoration-line", value)
}

// FontSmoothingKind is what FontSmoothing takes: how the edges of a text's glyphs
// are drawn.
type FontSmoothingKind = values.Smoothing

// The ways to draw a glyph's edges.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// FontSmoothingAuto is the engine's own.
	FontSmoothingAuto = FontSmoothingKind{}
	// FontSmoothingNone draws them unsmoothed, each pixel in or out: for pixel
	// fonts.
	FontSmoothingNone = FontSmoothingKind{Pixel: true}
	// FontSmoothingAntialiased draws them at their exact coverage, with no
	// darkening of the stems.
	FontSmoothingAntialiased = FontSmoothingKind{Exact: true}
	// FontSmoothingSubpixel is FontSmoothingAuto, its text shaped apart from text
	// of another smoothing.
	FontSmoothingSubpixel = FontSmoothingKind{Subpixel: true}
)

// FontSmoothingValue is what FontSmoothing is given: a FontSmoothingKind, a keyword
// of the cascade, or a late value.
type FontSmoothingValue interface {
	FontSmoothingKind | Keyword | *Late[FontSmoothingKind]
}

// FontSmoothing is how the edges of an element's glyphs are drawn, which what it
// holds inherits: CSS's -webkit-font-smoothing.
//
//go:noinline
func FontSmoothing[V FontSmoothingValue](value V) Declaration {
	return declare[FontSmoothingKind]("-webkit-font-smoothing", value)
}
