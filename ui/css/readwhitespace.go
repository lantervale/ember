package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// wrapModes are text-wrap-mode's words: whether lines wrap.
//
//nolint:gochecknoglobals // lookup table
var wrapModes = map[string]bool{kwWrap: true, "nowrap": false}

// readCollapse reads white-space-collapse's word as how white space
// collapses, with nothing of the element; a word that is none of them
// reads as nothing.
func readCollapse(c Component) (computed.Collapse, bool) {
	collapse, ok := collapses[strings.ToLower(c.Text)]

	return collapse, ok
}

// readWrapMode reads text-wrap-mode's word as whether lines wrap, with
// nothing of the element; a word that is neither reads as nothing.
func readWrapMode(c Component) (bool, bool) {
	wraps, ok := wrapModes[strings.ToLower(c.Text)]

	return wraps, ok
}
