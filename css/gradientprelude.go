//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// preludeDeclared is a gradient's own words before its stops, as a declaration
// writes them: a linear one's angle or "to" its side or corner, a conic one's
// "from" angle, a radial one's shape and extent, the centre after "at", then the
// colour interpolation method as given; "" where the gradient says nothing of
// its own, and ok false where its words cannot be said.
func preludeDeclared(g *values.Gradient) (string, bool) {
	words, ok := ownWordsDeclared(g)
	if !ok {
		return "", false
	}
	if g.At != nil {
		at := positionDeclared(*g.At)
		if at == "" {
			return "", false
		}
		words = append(words, kwAt+" "+at)
	}
	if g.Method != nil {
		words = append(words, methodDeclared(g.Method))
	}

	return strings.Join(words, " "), true
}

func ownWordsDeclared(g *values.Gradient) ([]string, bool) {
	switch g.Kind {
	case computed.LinearGradient:
		return directionDeclared(g), true
	case computed.ConicGradient:
		if !g.Angled {
			return nil, true
		}
		if g.Angle == nil {
			return nil, false
		}

		return []string{kwFrom + " " + angleDeclared(*g.Angle)}, true
	case computed.RadialGradient:
		return radialWordsDeclared(g), true
	}

	return nil, false
}

// directionDeclared is a linear gradient's angle, or "to" its side or corner, the
// corner's horizontal word first; nothing for the default, to bottom.
func directionDeclared(g *values.Gradient) []string {
	switch {
	case g.Angled && g.Angle != nil:
		return []string{angleDeclared(*g.Angle)}
	case !g.Toward:
		return nil
	case g.Corner != [2]int8{}:
		return []string{kwTo + " " + horizontalWord(g.Corner[0]) + " " + verticalWord(g.Corner[1])}
	}

	return []string{kwTo + " " + sideOfAngle[g.SideAngle]}
}

// radialWordsDeclared is circle where the gradient is one, and its extent but the
// default, farthest-corner.
func radialWordsDeclared(g *values.Gradient) []string {
	var words []string
	if g.Circle {
		words = append(words, kwCircle)
	}
	for _, size := range g.Sizes {
		words = append(words, sizeDeclared(size))
	}
	switch g.Size {
	case computed.ClosestSide:
		words = append(words, kwClosestSide)
	case computed.ClosestCorner:
		words = append(words, kwClosestCorner)
	case computed.FarthestSide:
		words = append(words, kwFarthestSide)
	case computed.FarthestCorner:
	}

	return words
}

// methodDeclared is the colour interpolation method as given, "in" its space and
// the way round the hue circle where one is named.
func methodDeclared(m *values.Interpolation) string {
	text := "in " + m.Space
	if m.Hue != "" {
		text += " " + m.Hue + " hue"
	}

	return text
}

// turnDeclared is a conic stop's place round the turn: an angle, or a share of the
// turn as a percentage.
func turnDeclared(turn *Dim) string {
	if turn == nil {
		return ""
	}
	if pct, isPct := turn.ConstantPct(); isPct && turn.Type() == typePercent {
		return exactNumber(pct) + "%"
	}

	return angleDeclared(*turn)
}
