package css

import "github.com/lantervale/ember/ui/internal/computed"

// The readers of the alignment longhands: a checked value's words as the
// alignment they name, with nothing of the element. A value of no component
// reads as nothing.

// readAlign is align-content's reading: the alignment, its overflow position
// with it (alignOf).
func readAlign(v []Component) (computed.Align, bool) {
	if len(v) == 0 {
		return computed.AlignNormal, false
	}

	return alignOf(v), true
}

// readSelfAlign is the self-alignment longhands' reading, align-items,
// align-self, justify-items and justify-self: self-start, self-end, left and
// right keep the side they are taken on (selfAlignOf).
func readSelfAlign(v []Component) (computed.Align, bool) {
	if len(v) == 0 {
		return computed.AlignNormal, false
	}

	return selfAlignOf(v), true
}

// readJustifyContent is justify-content's reading: left and right kept apart
// from start and end.
func readJustifyContent(v []Component) (computed.Align, bool) {
	if len(v) == 0 {
		return computed.AlignNormal, false
	}
	a := alignOf(v)
	if isWord(v[len(v)-1], kwLeft, kwRight) {
		a |= computed.AlignLineSide
	}

	return a, true
}
