package style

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
