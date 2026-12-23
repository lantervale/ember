package css

import "github.com/lantervale/ember/ui/internal/computed"

// The readers of the longhands that name things, quotes, hyphenate-character
// and the anchor names: words and strings as the computed style keeps them,
// with nothing of the element. A value of no component reads as nothing.

// readQuotes reads quotes' checked value: none, or its strings in order, an
// opening and a closing mark per depth; auto is neither, the language's own.
func readQuotes(v []Component) (computedQuotes, bool) {
	if len(v) == 0 {
		return computedQuotes{}, false
	}
	q := computedQuotes{none: isWord(v[0], kwNone)}
	for _, c := range v {
		if c.Kind == String {
			q.marks = append(q.marks, c.Text)
		}
	}

	return q, true
}

// readHyphenateCharacter reads hyphenate-character's value: a string, chosen,
// or auto, the language's own.
func readHyphenateCharacter(c Component) (computedHyphenChar, bool) {
	if c.Kind != String {
		return computedHyphenChar{}, true
	}

	return computedHyphenChar{chosen: true, char: c.Text}, true
}

// readAnchorNames reads anchor-name's checked value: its dashed names, none
// for none.
func readAnchorNames(v []Component) ([]string, bool) {
	if len(v) == 0 {
		return nil, false
	}

	return dashedNames(v), true
}

// readAnchorScope reads anchor-scope's checked value: none, all, or the
// dashed names it scopes.
func readAnchorScope(v []Component) (computedAnchorScope, bool) {
	if len(v) == 0 {
		return computedAnchorScope{}, false
	}
	switch {
	case isWord(v[0], "all"):
		return computedAnchorScope{scope: computed.ScopeAll}, true
	case !isWord(v[0], kwNone):
		return computedAnchorScope{scope: computed.ScopeNames, names: dashedNames(v)}, true
	}

	return computedAnchorScope{scope: computed.ScopeNone}, true
}

// readPositionAnchor reads position-anchor's value: none, auto, a dashed name,
// or normal for any other word.
func readPositionAnchor(c Component) (computedPositionAnchor, bool) {
	switch {
	case isWord(c, kwNone):
		return computedPositionAnchor{anchor: computed.AnchorNone}, true
	case isWord(c, "auto"):
		return computedPositionAnchor{anchor: computed.AnchorAuto}, true
	case dashed(c):
		return computedPositionAnchor{anchor: computed.AnchorNamed, name: c.Text}, true
	}

	return computedPositionAnchor{anchor: computed.AnchorNormal}, true
}
