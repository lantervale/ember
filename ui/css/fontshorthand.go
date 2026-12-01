package css

import "strings"

var _ = writesShorthand("font", fontText)

// fontText is the font shorthand as getComputedStyle writes it, from its
// longhands in shorthands' order: the style, caps, weight and stretch
// that are not normal, the size, the line height after a slash when it
// is not normal, and the family. A variant other than small-caps, or
// another longhand off its initial value, cannot be said by it: "".
func fontText(v []string) string {
	style, weight, stretch, size, lineHeight, family := v[0], v[1], v[2], v[3], v[4], v[5]
	caps := v[6]
	others := v[7:]
	if caps != kwNormal && caps != "small-caps" {
		return ""
	}
	for i, other := range others {
		initial := kwNormal
		if i == len(others)-1 {
			initial = kwAuto
		}
		if other != initial {
			return ""
		}
	}

	parts := make([]string, 0, 6)
	if style != kwNormal {
		parts = append(parts, style)
	}
	if caps != kwNormal {
		parts = append(parts, caps)
	}
	if weight != kwNormal && weight != "400" {
		parts = append(parts, weight)
	}
	if stretch != kwNormal && stretch != "100%" {
		parts = append(parts, stretch)
	}
	if lineHeight == kwNormal {
		parts = append(parts, size)
	} else {
		parts = append(parts, size+" / "+lineHeight)
	}
	parts = append(parts, family)

	return strings.Join(parts, " ")
}
