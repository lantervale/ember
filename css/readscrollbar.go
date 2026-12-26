package css

import (
	"github.com/lantervale/ember/internal/values"
)

// readScrollbarWidth reads scrollbar-width's word as its two flags, none or
// thin, auto neither, with nothing of the element; another word reads as
// nothing, auto.
func readScrollbarWidth(c Component) (values.ScrollbarWidth, bool) {
	switch {
	case isWord(c, "none"):
		return values.ScrollbarWidth{None: true}, true
	case isWord(c, kwThin):
		return values.ScrollbarWidth{Thin: true}, true
	case isWord(c, "auto"):
		return values.ScrollbarWidth{}, true
	}

	return values.ScrollbarWidth{}, false
}

// readScrollbarGutter reads scrollbar-gutter's checked value as its two flags:
// stable for any word but auto, both-edges for a second word; a value of no
// component reads as nothing.
func readScrollbarGutter(v []Component) (values.Gutter, bool) {
	if len(v) == 0 {
		return values.Gutter{}, false
	}

	return values.Gutter{Stable: !isWord(v[0], "auto"), BothEdges: len(v) == 2}, true
}
