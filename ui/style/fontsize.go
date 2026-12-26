package style

import "github.com/lantervale/ember/internal/values"

// FontSizeWord is a size of text by its name: one of the eight sizes a medium text
// is measured by, or a step from the parent's.
type FontSizeWord = values.FontSize

// The named sizes. FontSizeMedium is what a text has with no size given.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	FontSizeXXSmall  = namedFontSize(1)
	FontSizeXSmall   = namedFontSize(2)
	FontSizeSmall    = namedFontSize(3)
	FontSizeMedium   = namedFontSize(4)
	FontSizeLarge    = namedFontSize(5)
	FontSizeXLarge   = namedFontSize(6)
	FontSizeXXLarge  = namedFontSize(7)
	FontSizeXXXLarge = namedFontSize(8)
	// FontSizeSmaller is a step under the parent's size.
	FontSizeSmaller = FontSizeWord{Kind: values.FontSizeSmaller}
	// FontSizeLarger is a step over the parent's size.
	FontSizeLarger = FontSizeWord{Kind: values.FontSizeLarger}
)

func namedFontSize(place int8) FontSizeWord {
	return FontSizeWord{
		Kind:    values.FontSizeKeyword,
		Keyword: place,
	}
}

// FontSizeValue is what FontSize is given: a Size, a FontSizeWord, a keyword of the
// cascade, or a late Size.
type FontSizeValue interface {
	Size | FontSizeWord | Keyword | *Late[Size]
}

// FontSize is the size of an element's text, which what it holds inherits. Em and
// Percent count from the parent's; it takes neither Auto nor the sizes of the
// content.
//
//go:noinline
func FontSize[V FontSizeValue](value V) Declaration {
	return declareFrom("font-size", value, fontSizeOf)
}

// fontSizeOf is the font size of a length or a percentage.
func fontSizeOf(size Size) values.FontSize {
	_, percent := size.Percent()
	fromFont := percent || size.Em() != 0 || size.Maths() != nil

	return values.FontSize{
		Kind:         values.FontSizeLength,
		Length:       size,
		AbsoluteUnit: !fromFont,
	}
}
