package style

import "github.com/lantervale/ember/internal/rules"

// declare gives the property name value: a Specified, a Keyword or a
// *Late[Specified], as the interface of its kind of value (SizeValue) holds its
// caller to. A late value may settle to Inherit on an element, so it counts as
// one that does.
//
//go:noinline
func declare[Specified any](name string, value any) Declaration {
	parts := rules.Parts{Name: name}
	switch v := value.(type) {
	case Keyword:
		parts.Keyword = v
		parts.MayInherit = v == Inherit
	case *Late[Specified]:
		parts.Late = v
		parts.Variables = v.Variables()
		parts.MayInherit = true
	default:
		parts.Specified = v
		parts.Read = true
	}

	return rules.NewDeclaration(parts)
}

// declareFrom is declare for a property whose specified value is made of the
// Given a caller writes: of the one given, or of the one a late value settles to.
//
//go:noinline
func declareFrom[Given, Specified any](
	name string,
	value any,
	specified func(Given) Specified,
) Declaration {
	switch given := value.(type) {
	case *Late[Given]:
		return declare[Specified](name, lateFrom(given, specified))
	case Given:
		return declare[Specified](name, specified(given))
	default:
		return declare[Specified](name, value)
	}
}

// lateFrom is late with the value it settles to made into what specified gives.
func lateFrom[Given, Specified any](
	late *Late[Given],
	specified func(Given) Specified,
) *Late[Specified] {
	settle := func(el Element) (Value[Specified], bool) {
		settled, ok := late.For(el)

		return Value[Specified]{
			Specified: specified(settled.Specified),
			Keyword:   settled.Keyword,
		}, ok
	}

	made := rules.LateOver(late.Variables(), settle)
	written, ofFunction := late.Written()
	if !ofFunction {
		return made
	}

	return made.WrittenBy(func() Specified {
		given, _ := written.(Given)

		return specified(given)
	})
}
