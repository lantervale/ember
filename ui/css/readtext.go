package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// The readers of the font and text longhands that set several fields: their
// checked value with nothing of the element. A value of no component reads as
// nothing.

// specifiedFontStyle is font-style as declared: upright, italic, or oblique,
// with the angle written beside it or nil for none.
type specifiedFontStyle struct {
	italic  bool
	oblique bool
	angle   *Dim
}

// readFontStyle reads font-style's value.
func readFontStyle(v []Component) (specifiedFontStyle, bool) {
	given := items(v)
	switch {
	case len(given) == 0:
		return specifiedFontStyle{}, false
	case isWord(given[0], kwNormal):
		return specifiedFontStyle{}, true
	case isWord(given[0], kwItalic):
		return specifiedFontStyle{italic: true}, true
	case len(given) == 1:
		return specifiedFontStyle{oblique: true}, true
	}

	angle := readAngle(given[1])

	return specifiedFontStyle{oblique: true, angle: &angle}, true
}

// readSynthesis reads the longhand name of font-synthesis: the bits its word
// sets.
func readSynthesis(name string) func(c Component) (computed.FontSynthesis, bool) {
	return func(c Component) (computed.FontSynthesis, bool) {
		bits, ok := synthesisWords[name][strings.ToLower(c.Text)]

		return bits, ok
	}
}

// readFontSmoothing reads -webkit-font-smoothing's word.
func readFontSmoothing(c Component) (computedSmoothing, bool) {
	smoothing := computedSmoothing{
		pixel:    isWord(c, kwNone),
		exact:    isWord(c, "antialiased"),
		subpixel: isWord(c, "subpixel-antialiased"),
	}

	return smoothing, true
}

// readLineClamp reads line-clamp's value: none, a number of lines, auto, and
// the words beside them.
func readLineClamp(v []Component) (computedClamp, bool) {
	if len(v) == 0 {
		return computedClamp{}, false
	}

	var clamp computedClamp
	for _, c := range v {
		switch {
		case c.Kind == Number:
			clamp.lines = int(c.Num)
		case isWord(c, "no-ellipsis"):
			clamp.noEllipsis = true
		case isWord(c, "-webkit-legacy"):
			clamp.legacy = true
		}
	}
	clamp.auto = clamp.lines == 0 && !isWord(v[0], kwNone)

	return clamp, true
}

// readOverflowWrap reads overflow-wrap's word.
func readOverflowWrap(c Component) (computedWrap, bool) {
	wrap := computedWrap{
		breakWord: !isWord(c, kwNormal),
		anywhere:  isWord(c, "anywhere"),
	}

	return wrap, true
}

// readTextBoxEdge reads text-box-edge's value: auto, one edge's name, or the
// edge over the text and the one under it.
func readTextBoxEdge(v []Component) computed.TextBoxEdge {
	edges := items(v)
	if isWord(edges[0], kwAuto) {
		return computed.TextBoxEdge{}
	}
	if len(edges) == 1 {
		return computed.TextBoxEdge{Named: true}
	}

	return computed.TextBoxEdge{
		Over:  overEdges[strings.ToLower(edges[0].Text)],
		Under: underEdges[strings.ToLower(edges[1].Text)],
		Named: true,
	}
}

// specifiedIndent is text-indent as declared: its length and its keywords.
type specifiedIndent struct {
	length   specifiedLength
	hanging  bool
	eachLine bool
}

// readIndent reads text-indent's value.
func readIndent(v []Component) (specifiedIndent, bool) {
	written, err := readTextIndent(v)
	if err != nil {
		return specifiedIndent{}, false
	}
	length, ok := readLength(written.length)

	return specifiedIndent{
		length:   length,
		hanging:  written.hanging,
		eachLine: written.eachLine,
	}, ok
}

// specifiedVertical is vertical-align as declared: a keyword, or the length it
// raises the box by, align then AlignLength.
type specifiedVertical struct {
	align computed.VerticalAlign
	shift values.Size
}

// readVerticalAlign reads vertical-align's value.
func readVerticalAlign(c Component) (specifiedVertical, bool) {
	if c.Kind == Ident {
		align, ok := verticalAligns[strings.ToLower(c.Text)]

		return specifiedVertical{align: align}, ok
	}
	shift, ok := readLength(c)

	return specifiedVertical{align: computed.AlignLength, shift: shift}, ok
}
