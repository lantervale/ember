package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// readSnapType reads scroll-snap-type's checked value as the axes it snaps
// on and whether it is mandatory, with nothing of the element: none snaps
// on no axis; a value of no component reads as nothing.
func readSnapType(v []Component) (computedSnapType, bool) {
	v = items(v)
	if len(v) == 0 {
		return computedSnapType{}, false
	}
	var s computedSnapType
	switch strings.ToLower(v[0].Text) {
	case "x", kwInline:
		s.axes = computed.SnapX
	case "y", kwBlock:
		s.axes = computed.SnapY
	case kwBoth:
		s.axes = computed.SnapX | computed.SnapY
	}
	s.mandatory = len(v) > 1 && isWord(v[1], "mandatory")

	return s, true
}

// readSnapAlign reads scroll-snap-align's checked value as its block and
// inline alignments, the one word both, with nothing of the element; a
// value of no component reads as nothing.
func readSnapAlign(v []Component) (computedSnapAlign, bool) {
	v = items(v)
	if len(v) == 0 {
		return computedSnapAlign{}, false
	}

	return computedSnapAlign{
		y: snapAligns[strings.ToLower(v[0].Text)],
		x: snapAligns[strings.ToLower(v[len(v)-1].Text)],
	}, true
}
