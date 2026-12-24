//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The longhands that name things, quotes, hyphenate-character and the anchor
// names, described in three parts: each read as the words and strings the
// computed style keeps (readnames.go), resolved as it is, since none needs
// the element, stored in its fields, inherited whole, discrete when it moves.

func describedQuotes() describedFlagged[values.Quotes, values.Quotes] {
	resolve := func(_ *ctx, q values.Quotes) values.Quotes { return q }

	return describedFlagged[values.Quotes, values.Quotes]{
		resolve: resolve,
		store:   storeQuotes,
		inherit: inheritQuotes,
		anim:    anim{kind: discrete},
	}
}

func describedHyphenateCharacter() describedFlagged[values.HyphenChar, values.HyphenChar] {
	resolve := func(_ *ctx, h values.HyphenChar) values.HyphenChar { return h }

	return describedFlagged[values.HyphenChar, values.HyphenChar]{
		resolve: resolve,
		store:   storeHyphenChar,
		inherit: inheritHyphenChar,
		anim:    anim{kind: discrete},
	}
}

func describedAnchorNames() describedFlagged[[]string, []string] {
	resolve := func(_ *ctx, names []string) []string { return names }

	return describedFlagged[[]string, []string]{
		resolve: resolve,
		store:   storeAnchorNames,
		inherit: inheritAnchorNames,
		anim:    anim{kind: discrete},
	}
}

func describedAnchorScope() describedFlagged[values.ComputedAnchorScope, values.ComputedAnchorScope] {
	resolve := func(_ *ctx, s values.ComputedAnchorScope) values.ComputedAnchorScope { return s }

	return describedFlagged[values.ComputedAnchorScope, values.ComputedAnchorScope]{
		resolve: resolve,
		store:   storeAnchorScope,
		inherit: inheritAnchorScope,
		anim:    anim{kind: discrete},
	}
}

func describedPositionAnchor() describedFlagged[values.ComputedPositionAnchor, values.ComputedPositionAnchor] {
	resolve := func(_ *ctx, a values.ComputedPositionAnchor) values.ComputedPositionAnchor { return a }

	return describedFlagged[values.ComputedPositionAnchor, values.ComputedPositionAnchor]{
		resolve: resolve,
		store:   storePositionAnchor,
		inherit: inheritPositionAnchor,
		anim:    anim{kind: discrete},
	}
}

func storeQuotes(c *computed.Computed, q values.Quotes) {
	c.Quotes = q.Marks
	c.QuotesNone = q.None
}

func inheritQuotes(dst, src *computed.Computed) {
	dst.Quotes, dst.QuotesNone = src.Quotes, src.QuotesNone
}

func storeHyphenChar(c *computed.Computed, h values.HyphenChar) {
	c.HyphenChosen = h.Chosen
	c.HyphenChar = h.Char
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

func storeAnchorScope(c *computed.Computed, s values.ComputedAnchorScope) {
	c.Anchoring.Scope = s.Scope
	c.Anchoring.ScopeNames = s.Names
}

func inheritAnchorScope(dst, src *computed.Computed) {
	dst.Anchoring.Scope, dst.Anchoring.ScopeNames = src.Anchoring.Scope, src.Anchoring.ScopeNames
}

func storePositionAnchor(c *computed.Computed, a values.ComputedPositionAnchor) {
	c.Anchoring.Anchor = a.Anchor
	c.Anchoring.AnchorName = a.Name
}

func inheritPositionAnchor(dst, src *computed.Computed) {
	dst.Anchoring.Anchor, dst.Anchoring.AnchorName = src.Anchoring.Anchor, src.Anchoring.AnchorName
}
