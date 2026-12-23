package css

// readScrollbarWidth reads scrollbar-width's word as its two flags, none or
// thin, auto neither, with nothing of the element; another word reads as
// nothing, auto.
func readScrollbarWidth(c Component) (computedScrollbarWidth, bool) {
	switch {
	case isWord(c, "none"):
		return computedScrollbarWidth{none: true}, true
	case isWord(c, "thin"):
		return computedScrollbarWidth{thin: true}, true
	case isWord(c, "auto"):
		return computedScrollbarWidth{}, true
	}

	return computedScrollbarWidth{}, false
}

// readScrollbarGutter reads scrollbar-gutter's checked value as its two flags:
// stable for any word but auto, both-edges for a second word; a value of no
// component reads as nothing.
func readScrollbarGutter(v []Component) (computedGutter, bool) {
	if len(v) == 0 {
		return computedGutter{}, false
	}

	return computedGutter{stable: !isWord(v[0], "auto"), bothEdges: len(v) == 2}, true
}
