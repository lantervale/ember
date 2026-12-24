package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

//nolint:gochecknoglobals,goconst // lookup tables and grammar terms, built once
var (
	decorationLines = map[string]computed.DecorationLine{
		"underline": computed.Underline, "overline": computed.Overline, "line-through": computed.LineThrough,
	}
	decorationStyles = map[string]computed.DecorationStyle{
		"solid": computed.DecorationSolid, "double": computed.DecorationDouble,
		"dotted": computed.DecorationDotted, "dashed": computed.DecorationDashed,
	}
	decorationThickness = either(dimTerm(allowPercent|nonNegative), words("auto", "from-font"))
	underlinePositions  = map[string]computed.UnderlinePosition{
		"from-font": computed.UnderFromFont, "under": computed.UnderUnder, "left": computed.UnderLeft,
		"right": computed.UnderRight,
	}
)

// checkUnderlinePosition takes auto, or from-font or under, left or
// right, or one of each pair in any order.
func checkUnderlinePosition(v []Component) error {
	if len(v) == 1 && isWord(v[0], "auto") {
		return nil
	}
	if len(v) == 0 || len(v) > 2 {
		return fmt.Errorf("expected auto, from-font or under, and left or right")
	}
	var seen computed.UnderlinePosition
	for _, c := range v {
		p, ok := underlinePositions[strings.ToLower(c.Text)]
		if c.Kind != Ident || !ok {
			return fmt.Errorf("expected auto, from-font, under, left or right, found %q", c.String())
		}
		pair, name := computed.UnderFromFont|computed.UnderUnder, "from-font and under"
		if p&pair == 0 {
			pair, name = computed.UnderLeft|computed.UnderRight, "left and right"
		}
		if seen&pair != 0 {
			return fmt.Errorf("%q is a second of %s", c.String(), name)
		}
		seen |= p
	}
	return nil
}

func underlinePosition(v []Component) computed.UnderlinePosition {
	var p computed.UnderlinePosition
	for _, c := range v {
		p |= underlinePositions[strings.ToLower(c.Text)]
	}
	return p
}

func decorationStyle(c Component) error {
	if isWord(c, "wavy") {
		return fmt.Errorf("wavy lines are not drawn; use solid, double, dotted or dashed")
	}
	return words("solid", "double", "dotted", "dashed")(c)
}

// checkDecorationLine takes none, or underline, overline and line-through,
// each once in any order.
func checkDecorationLine(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	if len(v) == 0 {
		return fmt.Errorf("expected none, underline, overline or line-through")
	}
	var seen computed.DecorationLine
	for _, c := range v {
		l, ok := decorationLines[strings.ToLower(c.Text)]
		switch {
		case isWord(c, kwNone):
			return fmt.Errorf("none stands alone")
		case isWord(c, "blink"):
			return fmt.Errorf("blink is not drawn")
		case c.Kind != Ident || !ok:
			return fmt.Errorf("expected none, underline, overline or line-through, found %q", c.String())
		case seen&l != 0:
			return fmt.Errorf("%s is given twice", c.String())
		}
		seen |= l
	}
	return nil
}

func decorationLine(v []Component) computed.DecorationLine {
	var l computed.DecorationLine
	for _, c := range v {
		l |= decorationLines[strings.ToLower(c.Text)]
	}
	return l
}

// expandTextDecoration splits text-decoration: its lines, a style, a
// colour and a thickness, in any order.
func expandTextDecoration(v []Component, out map[string][]Component) error {
	if len(v) == 0 {
		return fmt.Errorf("expected a line, such as underline or none")
	}
	var lines []Component
	for _, c := range v {
		var name string
		switch {
		case isWord(c, kwNone, "blink") || c.Kind == Ident && decorationLines[strings.ToLower(c.Text)] != 0:
			lines = append(lines, c)
			continue
		case isWord(c, "wavy"):
			return decorationStyle(c)
		case decorationStyle(c) == nil:
			name = computed.PropTextDecorationStyle
		case decorationThickness(c) == nil:
			name = computed.PropTextDecorationThickness
		case colorTerm(c) == nil:
			name = computed.PropTextDecorationColor
		default:
			return fmt.Errorf("%q is no line, style, colour or thickness of a text-decoration", c.String())
		}
		if _, taken := out[name]; taken {
			return fmt.Errorf("%q is a second %s", c.String(), name)
		}
		out[name] = []Component{c}
	}
	if lines == nil {
		return nil
	}
	out["text-decoration-line"] = lines
	return checkDecorationLine(lines)
}
