//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The texts of the font and text longhands of several fields, from their values
// alone, "" for one it cannot say.

const shortTextDecoration = "text-decoration"

var _ = func() bool {
	writesDeclaredShorthand(shortTextDecoration, textDecorationText)

	return true
}()

// textDecorationText is text-decoration from its longhands' values, in the
// shorthands' order, as Chrome serialises the shorthand: the lines, then the
// thickness, the style and the colour, each left out at its initial value.
func textDecorationText(v []string) string {
	line, drawn, colour, thickness := v[0], v[1], v[2], v[3]

	words := []string{line}
	if thickness != kwAuto {
		words = append(words, thickness)
	}
	if drawn != kwSolid {
		words = append(words, drawn)
	}
	if colour != kwCurrentColor {
		words = append(words, colour)
	}

	return strings.Join(words, " ")
}

// fontStyleDeclared is font-style as a declaration says it.
func fontStyleDeclared(s values.FontStyle) string {
	switch {
	case s.Italic:
		return kwItalic
	case !s.Oblique:
		return kwNormal
	case s.Angle == nil:
		return kwOblique
	case s.Angle.HasTerms():
		return kwOblique + " " + fnCalc + "(" + exactMaths.text(*s.Angle) + ")"
	default:
		return kwOblique + " " + exactMaths.text(*s.Angle)
	}
}

// lineClampDeclared is line-clamp's lines, auto or none, then the words beside
// them.
func lineClampDeclared(s values.LineClamp) string {
	text := kwNone
	switch {
	case s.Lines != 0:
		text = strconv.Itoa(s.Lines)
	case s.Auto:
		text = kwAuto
	}

	if s.NoEllipsis {
		text += " no-ellipsis"
	}
	if s.Legacy {
		text += " -webkit-legacy"
	}

	return text
}

// boxEdgeDeclared is text-box-edge: auto, or the edge over the text and the one
// under it.
func boxEdgeDeclared(edge computed.TextBoxEdge) string {
	if !edge.Named {
		return kwAuto
	}

	return edgeWord(overEdges, edge.Over) + " " + edgeWord(underEdges, edge.Under)
}

func edgeWord(words map[string]computed.TextEdge, edge computed.TextEdge) string {
	for word, named := range words {
		if named == edge {
			return word
		}
	}

	return ""
}

// decorationLineDeclared is the lines of a text, in the order CSS lists them.
func decorationLineDeclared(lines computed.DecorationLine) string {
	if lines == 0 {
		return kwNone
	}

	var words []string
	for _, line := range []computed.DecorationLine{computed.Underline, computed.Overline, computed.LineThrough} {
		if lines&line == 0 {
			continue
		}
		words = append(words, keywordWriter(decorationLines)(line))
	}

	return strings.Join(words, " ")
}

// scrollbarColourDeclared is scrollbar-color's two colours, the thumb's then the
// track's, or auto.
func scrollbarColourDeclared(s values.ScrollbarColour) string {
	if !s.Coloured {
		return kwAuto
	}

	thumb := colourDeclared(s.Thumb)
	track := colourDeclared(s.Track)
	if thumb == "" || track == "" {
		return ""
	}

	return thumb + " " + track
}

// indentDeclared is text-indent's length, then its keywords.
func indentDeclared(s values.Indent) string {
	length := sizeDeclared(s.Length)
	if length == "" {
		return ""
	}

	return length + indentWords(s.Hanging, s.EachLine)
}

// verticalAlignDeclared is vertical-align's keyword, or its length.
func verticalAlignDeclared(s values.Vertical) string {
	if s.Align == computed.AlignLength {
		return sizeDeclared(s.Shift)
	}

	return verticalAlignNames[s.Align]
}
