package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// lineWidth is the word a line width is declared by, lineWidthLength for a
// length.
type lineWidth uint8

const (
	lineWidthLength lineWidth = iota
	lineWidthThin
	lineWidthMedium
	lineWidthThick
)

//nolint:gochecknoglobals // the words of a line width
var lineWidths = map[string]lineWidth{
	"thin":   lineWidthThin,
	kwMedium: lineWidthMedium,
	"thick":  lineWidthThick,
}

// specifiedBorderWidth is a border-*-width as declared: thin, medium or thick
// by word, else a length.
type specifiedBorderWidth struct {
	word   lineWidth
	length specifiedLength
}

// specifiedBorderStyle is a border-*-style as declared: the style, and
// whether its word was hidden, which draws as none but wins where a table
// collapses its borders.
type specifiedBorderStyle struct {
	style  computed.BorderStyle
	hidden bool
}

// readBorderWidth reads a border-*-width: one of the three words, else a
// length; false for another word.
func readBorderWidth(c Component) (specifiedBorderWidth, bool) {
	if c.Kind == Ident {
		word, ok := lineWidths[strings.ToLower(c.Text)]

		return specifiedBorderWidth{word: word}, ok
	}
	length, ok := readLength(c)

	return specifiedBorderWidth{length: length}, ok
}

// resolveBorderWidth is s in pixels on the element: thin 1, medium 3, thick 5,
// a length resolved.
func (x *ctx) resolveBorderWidth(s specifiedBorderWidth) float32 {
	switch s.word {
	case lineWidthThin:
		return 1
	case lineWidthMedium:
		return 3
	case lineWidthThick:
		return 5
	case lineWidthLength:
	}

	return x.resolveLength(s.length).Px
}

// readBorderStyle reads a border-*-style: the style its word names, false for
// a word that is none.
func readBorderStyle(c Component) (specifiedBorderStyle, bool) {
	style, ok := borderStyles[strings.ToLower(c.Text)]

	return specifiedBorderStyle{style: style, hidden: isWord(c, kwHidden)}, ok
}

// resolveBorderStyleOn is the resolve of the border style of one side: the
// style, with the side's hidden mark set beside it on the element.
func resolveBorderStyleOn(side int) func(x *ctx, s specifiedBorderStyle) computed.BorderStyle {
	return func(x *ctx, s specifiedBorderStyle) computed.BorderStyle {
		*sideOf(&x.c.BorderHidden, side) = s.hidden

		return s.style
	}
}

// borderSideProps is border-<name>-width and border-<name>-style of the side,
// described: the width read as a word or a length and resolved in pixels, the
// style read as its word and stored with its hidden mark, which the keyword
// inherit copies along.
func borderSideProps(side int, name string) map[string]prop {
	width := onElement(
		func(c *computed.Computed) *float32 { return sideOf(&c.BorderWidth, side) },
		one(readBorderWidth),
		(*ctx).resolveBorderWidth,
		widths,
	)
	style := onElement(
		func(c *computed.Computed) *computed.BorderStyle { return sideOf(&c.BorderStyle, side) },
		one(readBorderStyle),
		resolveBorderStyleOn(side),
		flips[computed.BorderStyle](),
	)
	style.inherit = func(dst, src *computed.Computed) {
		*sideOf(&dst.BorderStyle, side) = *sideOf(&src.BorderStyle, side)
		*sideOf(&dst.BorderHidden, side) = *sideOf(&src.BorderHidden, side)
	}

	return map[string]prop{
		"border-" + name + "-width": width,
		"border-" + name + "-style": style,
	}
}
