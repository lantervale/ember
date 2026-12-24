package css

// layerLanguage is the language's half of a longhand of layers, a
// comma-separated list: each reads one layer with nothing of the element.
type layerLanguage[Specified any] struct {
	each func(v []Component) (Specified, bool)
}

// layersOf is the language of a longhand whose layers each reads.
func layersOf[Specified any](each func(v []Component) (Specified, bool)) layerLanguage[Specified] {
	return layerLanguage[Specified]{each: each}
}

// language is l as the language of the whole list: every layer read in turn,
// a layer that reads as nothing making the list read as nothing, which the
// grammar's check never passes; written by its type (valueDeclared).
func (l layerLanguage[Specified]) language() language[[]Specified] {
	readAll := func(v []Component) ([]Specified, bool) {
		parts := layerParts(v)
		out := make([]Specified, len(parts))
		ok := true
		for i, part := range parts {
			var readOK bool
			out[i], readOK = l.each(part)
			ok = ok && readOK
		}

		return out, ok
	}

	return reads(readAll)
}

// layerParts are the layers of v, split on its commas.
func layerParts(v []Component) [][]Component {
	return splitOn(items(v), func(c Component) bool { return c.Kind == Comma })
}
