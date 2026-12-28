package layout

import "github.com/lantervale/ember/internal/computed"

// lastLineAlign is how the last line of a block styled st is aligned, and each of its lines
// a forced break ends: as text-align-last says, or under auto as text-align does, a
// justified block's from its start.
func lastLineAlign(st *computed.Computed) computed.TextAlign {
	if side, named := st.AlignLast.Side(); named {
		return side
	}
	if st.TextAlign == computed.Justify {
		return computed.Start
	}

	return st.TextAlign
}

// justifies reports whether any line of the block takes room at its places: a justified one,
// or that of a ruby's base or annotation.
func (c *inlineContent) justifies() bool {
	st := c.owner.st
	if rubyLines(c.owner) && (st.RubyAlign == computed.RubySpaceAround || st.RubyAlign == computed.RubySpaceBetween) {
		return true
	}

	return st.TextAlign == computed.Justify || lastLineAlign(st) == computed.Justify
}
