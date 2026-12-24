//ember:token-free
package css

// lateAsks is what the element noted of the questions a late value asked
// while it was settled: unshared when an answer was not the custom
// properties' (the environment, an attribute, the place among the
// siblings), so the value is kept for no other element.
type lateAsks struct {
	unshared bool
}

// Attribute is style.Element's: the element's attribute name as written, else its
// lowercase one (attributeNamed), false where it has neither. The answer is the
// element's own: noted as unshared (lateAsks), and the whole style as the
// element's (perNode), so the style cache holds it for no other element.
func (x *ctx) Attribute(name string) (string, bool) {
	if x.node == nil {
		return "", false
	}
	x.perNode = true
	x.late.unshared = true

	return attributeNamed(x.node, name)
}

// SiblingPlace is style.Element's: the element's place among its parent's
// elements, from 1, and how many they are (siblings). The answer is the
// element's own: noted as unshared (lateAsks) and the whole style as the
// element's (perNode).
func (x *ctx) SiblingPlace() (int, int) {
	x.perNode = true
	x.late.unshared = true

	return siblings(x.node)
}
