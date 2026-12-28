package rules

// Value is what a declaration gives a property: a specified value in the
// property's own type, a keyword of the cascade, or a late value, one only
// an element can settle (decision 0299).
type Value[Specified any] struct {
	Specified Specified
	Keyword   Keyword
	Late      *Late[Specified]
}

// Late is a value only an element can settle: var(), attr(), env(), the
// sibling functions, random(). For gives it there, a specified value or a
// keyword of the cascade, never late again; false where it is invalid on
// that element, and the property is then unset. revert and revert-layer
// give the element what the cascade held under the declaration.
type Late[Specified any] struct {
	For func(el Element) (Value[Specified], bool)
	// variables are the variables of Go it reads (LateOver).
	variables []*Variable
	// written is what it is made of, nil for a variable alone (WrittenBy).
	written func() Specified
}
