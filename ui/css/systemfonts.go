package css

import "strings"

var _ = writesShorthand(shortVariant, fontVariantText)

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
	out[propFontSize] = componentsOf(size)
	out[propFontFamily] = []Component{word("system-ui")}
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

// fontVariantText is font-variant as getComputedStyle writes it from its
// longhands: those that are not normal, normal when none is.
func fontVariantText(v []string) string {
	var parts []string
	for _, value := range v {
		if value != kwNormal {
			parts = append(parts, value)
		}
	}
	if len(parts) == 0 {
		return kwNormal
	}

	return strings.Join(parts, " ")
}
