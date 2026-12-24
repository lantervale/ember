package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

var _ = writesShorthand(computed.ShortVariant, fontVariantText)

// systemSize is the size of most of the system fonts.
const systemSize = "13px"

// systemFontSizes are the sizes of the system fonts the font shorthand
// names, as Chrome gives them on macOS: each the system's face at that
// size, its other longhands at their initial values.
//
//nolint:gochecknoglobals // a lookup table
var systemFontSizes = map[string]string{
	"caption":       systemSize,
	"icon":          systemSize,
	"menu":          systemSize,
	"message-box":   systemSize,
	"small-caption": "11px",
	"status-bar":    "10px",
}

// expandSystemFont sets the font longhands a system font stands for.
func expandSystemFont(size string, out map[string][]Component) {
	out[computed.PropFontSize] = componentsOf(size)
	out[computed.PropFontFamily] = []Component{word("system-ui")}
}

// systemFontForm is a specified system font: its keyword, in lower case.
func systemFontForm(v []Component) (string, bool) {
	given := items(v)
	if len(given) != 1 || given[0].Kind != Ident {
		return "", false
	}
	keyword := lowerWord(given[0])
	if _, ok := systemFontSizes[keyword]; !ok {
		return "", false
	}

	return keyword, true
}

// fontVariantText is font-variant as Chrome writes it from its
// longhands: those that are not normal, normal when none is, and none
// for font-variant-ligatures: none alone, which no other longhand may
// join (the shorthand then has no text).
func fontVariantText(v []string) string {
	var parts []string
	for _, value := range v {
		if value != kwNormal {
			parts = append(parts, value)
		}
	}
	ligatures := v[0]
	switch {
	case ligatures == kwNone && len(parts) == 1:
		return kwNone
	case ligatures == kwNone:
		return ""
	case len(parts) == 0:
		return kwNormal
	}

	return strings.Join(parts, " ")
}
