package css

import "github.com/lantervale/ember/internal/values"

// readShadows reads a comma-separated list of shadows, or none.
func readShadows(v []Component) ([]specifiedShadow, bool) {
	if len(v) == 0 {
		return nil, false
	}
	if isWord(v[0], kwNone) {
		return nil, true
	}

	var out []specifiedShadow
	for _, part := range splitOn(v, func(c Component) bool { return c.Kind == Comma }) {
		out = append(out, readShadow(part))
	}

	return out, true
}

// readShadow reads one shadow: inset, lengths, and a colour, in any order.
func readShadow(part []Component) specifiedShadow {
	s := specifiedShadow{Colour: values.ColourValue{Kind: values.ColourCurrent}}
	for _, c := range part {
		switch {
		case isWord(c, kwInset):
			s.Inset = true
		case length(c) == nil:
			l, _ := readLength(c)
			s.Lengths = append(s.Lengths, l)
		default:
			s.Colour = readShadowColour(c)
		}
	}

	return s
}

// readShadowColour reads a shadow's colour with nothing of the element, as
// a colour longhand's value is read; a colour that reads as nothing is the
// transparent black it always was.
func readShadowColour(c Component) values.ColourValue {
	s, ok := readColourValue(false)(c)
	if !ok {
		return values.ColourValue{Kind: values.ColourPlain}
	}

	return s
}
