package css

// layerLanguage is the language's half of a longhand of layers, a
// comma-separated list: each reads one layer with nothing of the element.
type layerLanguage[Specified any] struct {
	each func(v []Component) (Specified, bool)
	// write is the text of the whole list, nil for its type's (valueDeclared).
	write func(layers []Specified) string
}

// writtenAs is l with write for the text of its lists.
func (l layerLanguage[Specified]) writtenAs(write func(layers []Specified) string) layerLanguage[Specified] {
	l.write = write

	return l
}

// layersOf is the language of a longhand whose layers each reads.
func layersOf[Specified any](each func(v []Component) (Specified, bool)) layerLanguage[Specified] {
	return layerLanguage[Specified]{each: each}
}

// layersOfWords is the language of a longhand whose layers are each one of words.
func layersOfWords[Specified comparable](words map[string]Specified) layerLanguage[Specified] {
	return layersOf(readWordOf(words)).writtenAs(layerWordsDeclared(words))
}

// language is l as the language of the whole list: every layer read in turn,
// a layer that reads as nothing making the list read as nothing, which the
// grammar's check never passes; written by its own write, else by its type
// (valueDeclared).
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
	if l.write == nil {
		return reads(readAll)
	}

	return reads(readAll).writtenAs(l.write)
}

// layerParts are the layers of v, split on its commas.
func layerParts(v []Component) [][]Component {
	return splitOn(items(v), func(c Component) bool { return c.Kind == Comma })
}
