package cascade

import (
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// attributeNamed is the attribute of the element that attr() names, one name and no other: the
// name as written on an element that is not of HTML and on any of an XML document
// (Transitions.ExactNames), else the lowercase one, as an HTML element's attributes are
// lowercased in the tree whatever their case in the sheet (WPT content-attr-case-001,
// attr-case-sensitivity-002).
func (x *ctx) attributeNamed(name string) (string, bool) {
	if x.env.exactNames || !dom.OfHTML(x.node) {
		return x.node.Attr(name)
	}

	return x.node.Attr(strings.ToLower(name))
}
