package selectors

import (
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

const (
	HeadingOffsetChanged = "[headingoffset"
	HeadingResetChanged  = "[headingreset"
	deepestHeading       = 9
)

// headingTags are the headings, h1 first: a heading's level is its place
// in them, from 1.
//
//nolint:gochecknoglobals // lookup table
var headingTags = []dom.Tag{dom.H1, dom.H2, dom.H3, dom.H4, dom.H5, dom.H6}

// headingMatches reports whether e is a heading of one of levels, of any
// level for none.
func headingMatches(e *dom.Node, levels []int) bool {
	if !slices.Contains(headingTags, dom.TagOf(e)) {
		return false
	}
	if len(levels) == 0 {
		return true
	}
	return slices.Contains(levels, headingLevel(e))
}

// headingLevel is the level of the heading e, as HTML has it: its tag's,
// plus the headingoffset of e and of each element above it up to the
// nearest one with headingreset, that one included, at most 9.
func headingLevel(e *dom.Node) int {
	level := slices.Index(headingTags, dom.TagOf(e)) + 1
	for p := e; p != nil; p = dom.ParentOf(p) {
		level += headingOffset(p)
		if hasAttr(p, "headingreset") {
			break
		}
	}
	return min(level, deepestHeading)
}

// headingOffset is e's headingoffset attribute as a number from 0 to 9,
// 0 without one or for one that is no integer.
func headingOffset(e *dom.Node) int {
	v, _ := e.Attr("headingoffset")
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0
	}
	return max(0, min(n, deepestHeading))
}
