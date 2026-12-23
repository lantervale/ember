//ember:token-free
package css

import (
	"strconv"

	"github.com/lantervale/ember/ui/internal/computed"
)

// The texts of the font and text longhands of several fields, from their values
// alone, "" for one it cannot say.

// fontStyleDeclared is font-style as a declaration says it.
func fontStyleDeclared(s specifiedFontStyle) string {
	switch {
	case s.italic:
		return kwItalic
	case !s.oblique:
		return kwNormal
	case s.angle == nil:
		return kwOblique
	case s.angle.HasTerms():
		return kwOblique + " " + fnCalc + "(" + exactMaths.text(*s.angle) + ")"
	default:
		return kwOblique + " " + exactMaths.text(*s.angle)
	}
}

// lineClampDeclared is line-clamp's lines, auto or none, then the words beside
// them.
func lineClampDeclared(s computedClamp) string {
	text := kwNone
	switch {
	case s.lines != 0:
		text = strconv.Itoa(s.lines)
	case s.auto:
		text = kwAuto
	}

	if s.noEllipsis {
		text += " no-ellipsis"
	}
	if s.legacy {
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

// indentDeclared is text-indent's length, then its keywords.
func indentDeclared(s specifiedIndent) string {
	length := sizeDeclared(s.length)
	if length == "" {
		return ""
	}

	return length + indentWords(s.hanging, s.eachLine)
}

// verticalAlignDeclared is vertical-align's keyword, or its length.
func verticalAlignDeclared(s specifiedVertical) string {
	if s.align == computed.AlignLength {
		return sizeDeclared(s.shift)
	}

	return verticalAlignNames[s.align]
}
