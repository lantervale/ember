//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// attributeNamed is the attribute of n that attr() names: the one of that
// very name, else the lowercase one, as an HTML element's attributes are
// lowercased in the tree whatever their case in the sheet (WPT
// content-attr-case-001), while an SVG element's keep theirs (viewBox).
func attributeNamed(n *dom.Node, name string) (string, bool) {
	if value, ok := n.Attr(name); ok {
		return value, true
	}
	lower := strings.ToLower(name)
	if lower == name {
		return "", false
	}

	return n.Attr(lower)
}
