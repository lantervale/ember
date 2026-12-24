package style

// Element is what a late value may ask of the element it is settled on. The
// engine implements it and records each question asked, so it knows which
// elements can share the answer. Each kind of question comes with the late
// value that needs it; custom properties first.
type Element interface {
	// Custom is the value of the custom property name on the element, as
	// the language that wrote it keeps it, opaque to the engine: false
	// where the property is not set, or is in a cycle. The question is
	// recorded whatever the answer: setting the property later changes it.
	Custom(name string) (any, bool)
	// Environment is the environment variable name, a float32 of pixels
	// from the engine, false where the environment defines no such name. Its
	// answer is the document's: an element shares it with no other through
	// its custom properties.
	Environment(name string) (any, bool)
	// Attribute is the element's attribute name as written, false where
	// the element has none. Its answer is the element's own: the engine
	// shares neither the value nor the style it went into with another
	// element, and a change of the attribute restyles the element.
	Attribute(name string) (string, bool)
	// SiblingPlace is the element's place among its parent's elements,
	// from 1, and how many they are; a pseudo-element's are its
	// element's, an element with no parent is the first of one. The
	// answer is the element's own, as an attribute's is.
	SiblingPlace() (index, count int)
}
