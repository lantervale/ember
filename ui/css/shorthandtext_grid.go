package css

import (
	"strings"
)

// The computed values of the shorthands of gaps, alignment, flex items,
// grid lines, columns and gap rules' break, visibility and insets, written from their longhands' as
// getComputedStyle reads them: as few values as say them, "" where they
// cannot be said as one.

var _ = func() bool {
	writesShorthand(shortGap, pairText)
	writesShorthand(kwFlex, flexText)
	writesShorthand("columns", columnsText)
	writesShorthand("grid-row", gridLineText)
	writesShorthand("grid-column", gridLineText)
	writesShorthand("grid-area", gridAreaText)
	for name, long := range shorthands {
		write := familyText(name, len(long))
		if write != nil {
			writesShorthand(name, write)
		}
	}
	return true
}()

// familyText is the writer of the place-…, rule-… and …rule-inset…
// shorthands, by their name and how many longhands they set; nil for
// another shorthand.
func familyText(name string, longhands int) func(v []string) string {
	inset := strings.Contains(name, "rule-inset")
	both := strings.HasPrefix(name, "rule-")
	switch {
	case strings.HasPrefix(name, "place-"):
		return pairText
	case !inset && both && longhands == 2:
		return sameText
	case inset:
		return insetText(name, both)
	}
	return nil
}

// insetText is the writer of a rule inset shorthand: all four insets of
// a side, one part's two, or one end's two, for one side or both.
func insetText(name string, both bool) func(v []string) string {
	write := ruleInsetsText
	switch {
	case strings.HasSuffix(name, "-cap"), strings.HasSuffix(name, "-junction"):
		write = pairText
	case strings.HasSuffix(name, "-start"), strings.HasSuffix(name, "-end"):
		write = sameText
	}
	if both {
		return bothSidesText(write)
	}
	return write
}

// sameText is the one value all of v have, "" when they differ.
func sameText(v []string) string {
	for _, s := range v[1:] {
		if s != v[0] {
			return ""
		}
	}
	return v[0]
}

// bothSidesText writes a shorthand of the column and the row rules: the
// column one's, written by write, when the row one is the same, else "".
func bothSidesText(write func(v []string) string) func(v []string) string {
	return func(v []string) string {
		half := len(v) / 2
		column := write(v[:half])
		row := write(v[half:])
		if column != row {
			return ""
		}
		return column
	}
}

// flexText is flex's grow, shrink and basis, all three always.
func flexText(v []string) string { return strings.Join(v, " ") }

// columnsText is columns' width and count, an auto left out unless both
// are.
func columnsText(v []string) string {
	width, count := v[0], v[1]
	switch {
	case width == kwAuto:
		return count
	case count == kwAuto:
		return width
	}
	return width + " " + count
}

// gridLineText is grid-row or grid-column, its end left out when its
// start says it: the same name, or auto after a start that is no name.
func gridLineText(v []string) string {
	start, end := v[0], v[1]
	if impliedEnd(start, end) {
		return start
	}
	return start + " / " + end
}

// gridAreaText is grid-area's row start, column start, row end and
// column end, each end left out from the last while its start says it,
// then the column start while the row start says it.
func gridAreaText(v []string) string {
	rowStart, columnStart, rowEnd, columnEnd := v[0], v[1], v[2], v[3]
	parts := []string{rowStart, columnStart, rowEnd, columnEnd}
	if !impliedEnd(columnStart, columnEnd) {
		return strings.Join(parts, " / ")
	}
	if !impliedEnd(rowStart, rowEnd) {
		return strings.Join(parts[:3], " / ")
	}
	if !impliedEnd(rowStart, columnStart) {
		return strings.Join(parts[:2], " / ")
	}
	return rowStart
}

// impliedEnd reports whether a grid line left out after start would be
// end: start itself when it is a name alone, auto otherwise.
func impliedEnd(start, end string) bool {
	if isLineName(start) {
		return end == start
	}
	return end == kwAuto
}

// isLineName reports whether a grid line is a name alone: no number, no
// span, not auto.
func isLineName(line string) bool {
	if line == kwAuto || strings.ContainsAny(line, " ") {
		return false
	}
	c := componentsOf(line)
	return len(c) == 1 && c[0].Kind == Ident
}

// ruleInsetsText is a side's four insets, caps then junctions: one when
// all four are one, else all of them, the junctions after a slash.
func ruleInsetsText(v []string) string {
	if one := sameText(v); one != "" {
		return one
	}
	return v[0] + " " + v[1] + " / " + v[2] + " " + v[3]
}
