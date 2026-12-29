package dom

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// DrawnAsCheck reports whether the engine draws n, of style st, as a
// checkbox, its mark or a switch's thumb, as DrawnAsRange does a range.
func DrawnAsCheck(n *Node, st *computed.Computed) bool {
	if TagOf(n) == Input {
		kind, _ := n.Attr("type")

		return strings.EqualFold(kind, "checkbox")
	}

	return BehaviourOf(n) == Check && takesALook(n, st)
}

// DrawnAsRange reports whether the engine draws n, of style st, as a range:
// its natural size, its track and its thumb. An input of type range always
// is, its appearance saying from what. An element of a tag with no look of
// its own is one where it does what a range does and its appearance isn't
// none.
func DrawnAsRange(n *Node, st *computed.Computed) bool {
	if TagOf(n) == Input {
		kind, _ := n.Attr("type")

		return strings.EqualFold(kind, "range")
	}

	return BehaviourOf(n) == Range && takesALook(n, st)
}

// DrawnAsProgress reports whether the engine draws n, of style st, as a
// progress, as DrawnAsRange does a range.
func DrawnAsProgress(n *Node, st *computed.Computed) bool {
	if TagOf(n) == Progress {
		return true
	}

	return BehaviourOf(n) == ShowsProgress && takesALook(n, st)
}

// takesALook reports whether n, of style st, asks for the engine's look and
// has none by its tag, which a behaviour doesn't change.
func takesALook(n *Node, st *computed.Computed) bool {
	switch TagOf(n) { //nolint:exhaustive // the others have no look of the engine's
	case Input, Button, Select, Textarea, Progress, Meter:
		return false
	}

	return st != nil && st.Appearance.Native()
}
