package style

import "github.com/lantervale/ember/ui/internal/rules"

// declare gives the property name value: a Specified, a Keyword or a
// *Late[Specified], as the interface of its kind of value (SizeValue) holds its
// caller to. A late value may settle to Inherit on an element, so it counts as
// one that does.
func declare[Specified any](name string, value any) Declaration {
	parts := rules.Parts{Name: name}
	switch v := value.(type) {
	case Keyword:
		parts.Keyword = v
		parts.MayInherit = v == Inherit
	case *Late[Specified]:
		parts.Late = v
		parts.MayInherit = true
	default:
		parts.Specified = v
		parts.Read = true
	}

	return rules.NewDeclaration(parts)
}
