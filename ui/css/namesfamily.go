//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// The longhands that name things, quotes, hyphenate-character and the anchor
// names, described in three parts: each read as the words and strings the
// computed style keeps (readnames.go), resolved as it is, since none needs
// the element, stored in its fields, inherited whole, discrete when it moves.

// computedQuotes is quotes as the computed style keeps it: the marks, and
// none.
type computedQuotes struct {
	marks []string
	none  bool
}

// computedHyphenChar is hyphenate-character as the computed style keeps it:
// the string when chosen.
type computedHyphenChar struct {
	chosen bool
	char   string
}

// computedAnchorScope is anchor-scope as the computed style keeps it: none,
// all, or the names.
type computedAnchorScope struct {
	scope computed.AnchorScope
	names []string
}

// computedPositionAnchor is position-anchor as the computed style keeps it:
// normal, none, auto, or the name.
type computedPositionAnchor struct {
	anchor computed.PositionAnchor
	name   string
}

func describedQuotes() describedFlagged[computedQuotes, computedQuotes] {
	resolve := func(_ *ctx, q computedQuotes) computedQuotes { return q }

	return describedFlagged[computedQuotes, computedQuotes]{
		read:    readQuotes,
		resolve: resolve,
		store:   storeQuotes,
		inherit: inheritQuotes,
		anim:    anim{kind: discrete},
	}
}

func describedHyphenateCharacter() describedFlagged[computedHyphenChar, computedHyphenChar] {
	resolve := func(_ *ctx, h computedHyphenChar) computedHyphenChar { return h }

	return describedFlagged[computedHyphenChar, computedHyphenChar]{
		read:    one(readHyphenateCharacter),
		resolve: resolve,
		store:   storeHyphenChar,
		inherit: inheritHyphenChar,
		anim:    anim{kind: discrete},
	}
}

func describedAnchorNames() describedFlagged[[]string, []string] {
	resolve := func(_ *ctx, names []string) []string { return names }

	return describedFlagged[[]string, []string]{
		read:    readAnchorNames,
		resolve: resolve,
		store:   storeAnchorNames,
		inherit: inheritAnchorNames,
		anim:    anim{kind: discrete},
	}
}

func describedAnchorScope() describedFlagged[computedAnchorScope, computedAnchorScope] {
	resolve := func(_ *ctx, s computedAnchorScope) computedAnchorScope { return s }

	return describedFlagged[computedAnchorScope, computedAnchorScope]{
		read:    readAnchorScope,
		resolve: resolve,
		store:   storeAnchorScope,
		inherit: inheritAnchorScope,
		anim:    anim{kind: discrete},
	}
}

func describedPositionAnchor() describedFlagged[computedPositionAnchor, computedPositionAnchor] {
	resolve := func(_ *ctx, a computedPositionAnchor) computedPositionAnchor { return a }

	return describedFlagged[computedPositionAnchor, computedPositionAnchor]{
		read:    one(readPositionAnchor),
		resolve: resolve,
		store:   storePositionAnchor,
		inherit: inheritPositionAnchor,
		anim:    anim{kind: discrete},
	}
}

// The entries of the table, the described ones.

func quotesProp() prop             { return describedQuotes().lateProp() }
func hyphenateCharacterProp() prop { return describedHyphenateCharacter().lateProp() }
func anchorNameProp() prop         { return describedAnchorNames().lateProp() }
func anchorScopeProp() prop        { return describedAnchorScope().lateProp() }
func positionAnchorProp() prop     { return describedPositionAnchor().lateProp() }

func storeQuotes(c *computed.Computed, q computedQuotes) {
	c.Quotes = q.marks
	c.QuotesNone = q.none
}

func inheritQuotes(dst, src *computed.Computed) {
	dst.Quotes, dst.QuotesNone = src.Quotes, src.QuotesNone
}

func storeHyphenChar(c *computed.Computed, h computedHyphenChar) {
	c.HyphenChosen = h.chosen
	c.HyphenChar = h.char
}

func inheritHyphenChar(dst, src *computed.Computed) {
	dst.HyphenChar, dst.HyphenChosen = src.HyphenChar, src.HyphenChosen
}

func storeAnchorNames(c *computed.Computed, names []string) {
	c.Anchoring.Names = names
}

func inheritAnchorNames(dst, src *computed.Computed) {
	dst.Anchoring.Names = src.Anchoring.Names
}

func storeAnchorScope(c *computed.Computed, s computedAnchorScope) {
	c.Anchoring.Scope = s.scope
	c.Anchoring.ScopeNames = s.names
}

func inheritAnchorScope(dst, src *computed.Computed) {
	dst.Anchoring.Scope, dst.Anchoring.ScopeNames = src.Anchoring.Scope, src.Anchoring.ScopeNames
}

func storePositionAnchor(c *computed.Computed, a computedPositionAnchor) {
	c.Anchoring.Anchor = a.anchor
	c.Anchoring.AnchorName = a.name
}

func inheritPositionAnchor(dst, src *computed.Computed) {
	dst.Anchoring.Anchor, dst.Anchoring.AnchorName = src.Anchoring.Anchor, src.Anchoring.AnchorName
}
