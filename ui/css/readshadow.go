package css

import "github.com/lantervale/ember/ui/internal/values"

// specifiedShadow is one shadow of text-shadow or box-shadow as declared:
// its two to four lengths in the order written, its colour, currentcolor
// when none is written, and inset.
type specifiedShadow struct {
	lengths []specifiedLength
	colour  specifiedColour
	inset   bool
}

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
	s := specifiedShadow{colour: values.CurrentColourValue()}
	for _, c := range part {
		switch {
		case isWord(c, kwInset):
			s.inset = true
		case length(c) == nil:
			l, _ := readLength(c)
			s.lengths = append(s.lengths, l)
		default:
			s.colour = readShadowColour(c)
		}
	}

	return s
}

// readShadowColour reads a shadow's colour with nothing of the element, as
// a colour longhand's value is read; a colour that reads as nothing is the
// transparent black it always was.
func readShadowColour(c Component) specifiedColour {
	s, ok := readColourValue(false)(c)
	if !ok {
		return specifiedColour{}
	}

	return s
}
