package cascade

import "github.com/lantervale/ember/internal/computed"

// The two halves of WhiteSpace, white-space-collapse and text-wrap-mode,
// described in three parts: each read as its half (readwhitespace.go),
// resolved as it is, since neither needs the element, stored into the one
// field beside the other half as it stands, inherited the same way, and
// discrete when it moves.

func describedCollapse() describedFlagged[computed.Collapse, computed.Collapse] {
	resolve := func(_ *ctx, c computed.Collapse) computed.Collapse { return c }

	return describedFlagged[computed.Collapse, computed.Collapse]{
		resolve: resolve,
		store:   storeCollapse,
		inherit: inheritCollapse,
		anim:    anim{kind: discrete},
	}
}

func describedWrapMode() describedFlagged[bool, bool] {
	resolve := func(_ *ctx, wraps bool) bool { return wraps }

	return describedFlagged[bool, bool]{
		resolve: resolve,
		store:   storeWrapMode,
		inherit: inheritWrapMode,
		anim:    anim{kind: discrete},
	}
}

func storeCollapse(c *computed.Computed, collapse computed.Collapse) {
	c.WhiteSpace = computed.WhiteSpaceOf(collapse, c.WhiteSpace.Wraps())
}

func inheritCollapse(dst, src *computed.Computed) {
	dst.WhiteSpace = computed.WhiteSpaceOf(src.WhiteSpace.Collapse(), dst.WhiteSpace.Wraps())
}

func storeWrapMode(c *computed.Computed, wraps bool) {
	c.WhiteSpace = computed.WhiteSpaceOf(c.WhiteSpace.Collapse(), wraps)
}

func inheritWrapMode(dst, src *computed.Computed) {
	dst.WhiteSpace = computed.WhiteSpaceOf(dst.WhiteSpace.Collapse(), src.WhiteSpace.Wraps())
}

// textWrapProps are the white space, hyphenation and text box properties'
// engine rows.
// textWrapProps are the longhands of white-space, text-wrap and text-box,
// and the text properties beside them.
func textWrapProps() map[string]engineProp {
	return map[string]engineProp{
		computed.PropCollapse:     describedCollapse().engine(),
		computed.PropTextWrapMode: describedWrapMode().engine(),
		"text-wrap-style": describedKeyword(
			func(c *computed.Computed) *computed.WrapStyle { return &c.WrapStyle },
		).engine(),
		"hyphens": describedKeyword(
			func(c *computed.Computed) *computed.Hyphens { return &c.Hyphens },
		).engine(),
		computed.PropRubyAlign: describedKeyword(
			func(c *computed.Computed) *computed.RubyAlign { return &c.RubyAlign },
		).engine(),
		computed.PropRubyPosition: describedKeyword(
			func(c *computed.Computed) *computed.RubyPosition { return &c.RubyPosition },
		).engine(),
		"hyphenate-character": describedHyphenateCharacter().engine(),
		computed.PropBoxTrim: describedKeyword(
			func(c *computed.Computed) *computed.TextBoxTrim { return &c.TextBoxTrim },
		).engine(),
		"margin-trim": describedKeyword(
			func(c *computed.Computed) *computed.MarginTrim { return &c.MarginTrim },
		).engine(),
		computed.PropBoxEdge: describedPlain(
			func(c *computed.Computed) *computed.TextBoxEdge { return &c.TextBoxEdge },
			flips[computed.TextBoxEdge](),
		).engine(),
		"text-spacing-trim": describedKeyword(
			func(c *computed.Computed) *computed.SpacingTrim { return &c.SpacingTrim },
		).engine(),
		"text-autospace": describedKeyword(func(c *computed.Computed) *bool { return &c.Autospace }).engine(),
		"interpolate-size": describedKeyword(
			func(c *computed.Computed) *bool { return &c.KeywordSizes },
		).engine().still(),
	}
}
