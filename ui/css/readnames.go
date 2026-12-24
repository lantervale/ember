package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The readers of the longhands that name things, quotes, hyphenate-character
// and the anchor names: words and strings as the computed style keeps them,
// with nothing of the element. A value of no component reads as nothing.

// readQuotes reads quotes' checked value: none, or its strings in order, an
// opening and a closing mark per depth; auto is neither, the language's own.
func readQuotes(v []Component) (values.Quotes, bool) {
	if len(v) == 0 {
		return values.Quotes{}, false
	}
	q := values.Quotes{None: isWord(v[0], kwNone)}
	for _, c := range v {
		if c.Kind == String {
			q.Marks = append(q.Marks, c.Text)
		}
	}

	return q, true
}

// readHyphenateCharacter reads hyphenate-character's value: a string, chosen,
// or auto, the language's own.
func readHyphenateCharacter(c Component) (values.HyphenChar, bool) {
	if c.Kind != String {
		return values.HyphenChar{}, true
	}

	return values.HyphenChar{Chosen: true, Char: c.Text}, true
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
func readAnchorScope(v []Component) (values.ComputedAnchorScope, bool) {
	if len(v) == 0 {
		return values.ComputedAnchorScope{}, false
	}
	switch {
	case isWord(v[0], "all"):
		return values.ComputedAnchorScope{Scope: computed.ScopeAll}, true
	case !isWord(v[0], kwNone):
		return values.ComputedAnchorScope{Scope: computed.ScopeNames, Names: dashedNames(v)}, true
	}

	return values.ComputedAnchorScope{Scope: computed.ScopeNone}, true
}

// readPositionAnchor reads position-anchor's value: none, auto, a dashed name,
// or normal for any other word.
func readPositionAnchor(c Component) (values.ComputedPositionAnchor, bool) {
	switch {
	case isWord(c, kwNone):
		return values.ComputedPositionAnchor{Anchor: computed.AnchorNone}, true
	case isWord(c, "auto"):
		return values.ComputedPositionAnchor{Anchor: computed.AnchorAuto}, true
	case dashed(c):
		return values.ComputedPositionAnchor{Anchor: computed.AnchorNamed, Name: c.Text}, true
	}

	return values.ComputedPositionAnchor{Anchor: computed.AnchorNormal}, true
}
