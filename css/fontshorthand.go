package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

var (
	_ = writesShorthand(computed.ShortFont, fontText)
	_ = specifiedForm(computed.ShortFont, fontForm)
)

// fontForm is a specified font shorthand as Chrome serializes it, from
// the longhands it sets: the style, caps, weight and stretch it gives,
// in that order, the size, the line height after " / " unless normal,
// and the family list.
func fontForm(v []Component) string {
	if keyword, ok := systemFontForm(v); ok {
		return keyword
	}
	given := items(v)
	long := map[string][]Component{}
	if err := expandFont(given, long); err != nil {
		return specified("", v)
	}

	var parts []string
	for _, name := range []string{computed.PropFontStyle, computed.PropCaps, computed.PropFontWeight,
		computed.PropFontStretch} {
		if value, ok := long[name]; ok {
			parts = append(parts, specified(name, value))
		}
	}
	size := specified(computed.PropFontSize, long[computed.PropFontSize])
	lineHeight, ok := long[computed.PropLineHeight]
	if ok && !isWord(lineHeight[0], kwNormal) {
		size += " / " + specified(computed.PropLineHeight, lineHeight)
	}
	parts = append(parts, size)
	parts = append(parts, familyList(long[computed.PropFontFamily]))

	return strings.Join(parts, " ")
}

// fontText is the font shorthand as getComputedStyle writes it, from its
// longhands in shorthands' order: the style, caps, weight and stretch
// that are not normal, the size, the line height after a slash when it
// is not normal, and the family. A variant other than small-caps, or
// a stretch no keyword names, or another longhand off its initial value
// (font-kerning and font-optical-sizing auto, the others normal),
// cannot be said by it: "".
func fontText(v []string) string {
	style, weight, stretch, size, lineHeight, family := v[0], v[1], v[2], v[3], v[4], v[5]
	caps := v[6]
	others := v[7:]
	if caps != kwNormal && caps != kwSmallCaps {
		return ""
	}
	autoFrom := len(others) - 2
	for i, other := range others {
		initial := kwNormal
		if i >= autoFrom {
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
	word, ok := stretchWord(stretch)
	if !ok {
		return ""
	}
	if word != kwNormal {
		parts = append(parts, word)
	}
	if lineHeight == kwNormal {
		parts = append(parts, size)
	} else {
		parts = append(parts, size+" / "+lineHeight)
	}
	parts = append(parts, family)

	return strings.Join(parts, " ")
}

// stretchWord is the keyword font-stretch's computed percentage stands
// for, as the font shorthand says it.
func stretchWord(percent string) (string, bool) {
	if _, ok := stretches[percent]; ok {
		return percent, true
	}
	number := strings.TrimSuffix(percent, "%")
	value, err := strconv.ParseFloat(number, 32)
	if err != nil {
		return "", false
	}
	for word, width := range stretches {
		if width == float32(value) {
			return word, true
		}
	}

	return "", false
}
