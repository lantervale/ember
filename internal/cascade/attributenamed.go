package cascade

import (
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// attributeNamed is the attribute of n that attr() names, one name, of no
// namespace, and no other: the name as written where the case of n's attributes' names
// counts (dom.Node.ExactNames: an svg, MathML, an XML document), else the
// lowercase one, as an HTML element's attributes are lowercased in the
// tree whatever their case in the sheet (WPT content-attr-case-001,
// attr-case-sensitivity-002).
func attributeNamed(n *dom.Node, name string) (string, bool) {
	if n.ExactNames() {
		return dom.PlainAttr(n, name)
	}

	return dom.PlainAttr(n, strings.ToLower(name))
}
