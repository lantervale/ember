package style

import "github.com/lantervale/ember/internal/properties"

// FontFamilyValue is what FontFamily is given: the name of a family, several, the
// first there is being used, a keyword of the cascade, or a late value.
type FontFamilyValue interface {
	string | []string | Keyword | *Late[[]string]
}

// FontFamily is the family of an element's text, which what it holds inherits. The
// generic families go by their CSS names: "monospace", "sans-serif", "system-ui".
func FontFamily[V FontFamilyValue](value V) Declaration {
	return declareFamilies(value)
}

func declareFamilies(value any) Declaration {
	if one, alone := value.(string); alone {
		value = []string{one}
	}

	return declare[[]string]("font-family", value)
}

// FontValue is what Font is given: a keyword of the cascade, today.
type FontValue interface {
	Keyword
}

// Font is the font shorthand given a keyword of the cascade: every longhand it
// stands for, those of the size, the family, the weight, the style, the stretch,
// the line's height and the variants and features a system font sets, each given
// that keyword, as CSS's font does.
func Font[V FontValue](value V) Group {
	longhands := properties.Longhands("font")
	group := make(Group, len(longhands))
	for i, name := range longhands {
		group[i] = declare[any](name, value)
	}

	return group
}
