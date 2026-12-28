package cascade

import "github.com/lantervale/ember/internal/values"

// lateAsks is what the element noted of the questions a late value asked
// while it was settled: unshared when an answer was not the custom
// properties' (the environment, an attribute, the place among the
// siblings), so the value is kept for no other element.
type lateAsks struct {
	unshared bool
}

// Attribute is rules.Element's: the element's attribute name as written, else its
// lowercase one (attributeNamed), false where it has neither. The answer is the
// element's own: noted as unshared (lateAsks), and the whole style as the
// element's (perNode), so the style cache holds it for no other element.
func (x *ctx) Attribute(name string) (string, bool) {
	if x.node == nil {
		return "", false
	}
	x.perNode = true
	x.env.apartRead = true
	x.late.unshared = true

	return attributeNamed(x.node, name)
}

// SiblingPlace is rules.Element's: the element's place among its parent's
// elements, from 1, and how many they are (siblings). The answer is the
// element's own: noted as unshared (lateAsks) and the whole style as the
// element's (perNode).
func (x *ctx) SiblingPlace() (int, int) {
	x.perNode = true
	x.env.apartRead = true
	x.late.unshared = true

	return siblings(x.node)
}

// Custom is rules.Element's: the custom property name as the element settled on
// it, false where it is not set or in a cycle. The map that holds the custom
// properties is the record of the question: a settled value is shared by the
// elements whose map it is (settled), and a property set later gives the element
// another map. A value that holds random() is read as any other: its key is kept in
// the maths, and the element gives the number where the value is resolved
// (RandomNumber).
func (x *ctx) Custom(name string) (any, bool) {
	custom, set := x.SettledCustom(name)
	if !set {
		return nil, false
	}

	return custom, true
}

// Environment is rules.Element's: the environment variable name in pixels, false
// where the environment defines no such name. Its answer is the document's, not the
// custom properties': noted (lateAsks), so the settled value is kept for no other
// element.
func (x *ctx) Environment(name string) (any, bool) {
	x.late.unshared = true
	pixels, defined := x.env.variable(name)
	if !defined {
		return nil, false
	}

	return pixels, true
}

// RandomNumber is values.RandomSource's: the number in [0, 1) of a random() term's
// sharing key on the element, the key made the element's own first, as an
// element-scoped key is.
func (x *ctx) RandomNumber(key string) float64 {
	x.late.unshared = true

	return values.RandomBase(values.ElementKey(key, x.Path()))
}
