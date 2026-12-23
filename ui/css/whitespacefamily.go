//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// The two halves of WhiteSpace, white-space-collapse and text-wrap-mode,
// described in three parts: each read as its half (readwhitespace.go),
// resolved as it is, since neither needs the element, stored into the one
// field beside the other half as it stands, inherited the same way, and
// discrete when it moves.

func describedCollapse() describedFlagged[computed.Collapse, computed.Collapse] {
	resolve := func(_ *ctx, c computed.Collapse) computed.Collapse { return c }

	return describedFlagged[computed.Collapse, computed.Collapse]{
		read:    one(readCollapse),
		resolve: resolve,
		store:   storeCollapse,
		inherit: inheritCollapse,
		anim:    anim{kind: discrete},
	}
}

func describedWrapMode() describedFlagged[bool, bool] {
	resolve := func(_ *ctx, wraps bool) bool { return wraps }

	return describedFlagged[bool, bool]{
		read:    one(readWrapMode),
		resolve: resolve,
		store:   storeWrapMode,
		inherit: inheritWrapMode,
		anim:    anim{kind: discrete},
	}
}

// collapseProp is white-space-collapse's entry of the table, the described one.
func collapseProp() prop {
	p := describedCollapse().lateProp()

	return inWords(p, kwCollapse, "preserve", "preserve-breaks", "break-spaces")
}

// textWrapModeProp is text-wrap-mode's entry of the table, the described one.
func textWrapModeProp() prop {
	p := describedWrapMode().lateProp()

	return inWords(p, kwWrap, "nowrap")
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
