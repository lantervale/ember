package css

import (
	"strings"
)

const fnContrastColor = "contrast-color"

// contrastHex is a contrast-color() as it computes, in hexadecimal; one
// of currentcolor stays as written, as the element's colour is not known
// where computed colours are written.
func contrastHex(c Component) (Component, bool) {
	if c.Kind != Function || !strings.EqualFold(c.Text, fnContrastColor) {
		return Component{}, false
	}
	written := strings.ToLower(c.String())
	if strings.Contains(written, kwCurrentColor) {
		return Component{}, false
	}
	col, err := parseColor(c)
	if err != nil {
		return Component{}, false
	}
	hex := Component{Token: Token{Kind: Hash, Text: hexDigits(col)}}
	return hex, true
}
