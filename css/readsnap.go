package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// readSnapType reads scroll-snap-type's checked value as the axes it snaps
// on and whether it is mandatory, with nothing of the element: none snaps
// on no axis; a value of no component reads as nothing.
func readSnapType(v []Component) (values.SnapType, bool) {
	v = items(v)
	if len(v) == 0 {
		return values.SnapType{}, false
	}
	var s values.SnapType
	switch strings.ToLower(v[0].Text) {
	case "x", kwInline:
		s.Axes = computed.SnapX
	case "y", kwBlock:
		s.Axes = computed.SnapY
	case kwBoth:
		s.Axes = computed.SnapX | computed.SnapY
	}
	s.Mandatory = len(v) > 1 && isWord(v[1], "mandatory")

	return s, true
}

// readSnapAlign reads scroll-snap-align's checked value as its block and
// inline alignments, the one word both, with nothing of the element; a
// value of no component reads as nothing.
func readSnapAlign(v []Component) (values.ComputedSnapAlign, bool) {
	v = items(v)
	if len(v) == 0 {
		return values.ComputedSnapAlign{}, false
	}

	return values.ComputedSnapAlign{
		Y: snapAligns[strings.ToLower(v[0].Text)],
		X: snapAligns[strings.ToLower(v[len(v)-1].Text)],
	}, true
}
