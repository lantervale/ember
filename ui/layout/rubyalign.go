package layout

import "github.com/lantervale/ember/internal/computed"

// rubyLines reports whether the lines of owner are those of a ruby's base or annotation.
func rubyLines(owner *node) bool { return rubyOfBase(owner) != nil || isAnnotation(owner) }

// isAnnotation reports whether n is the block of an annotation in its ruby's column.
func isAnnotation(n *node) bool {
	return n.box.Node != nil && n.parent != nil && n.parent.column != nil && annotates(n.box.Node)
}

// alignRuby is align for line l of a ruby's base or annotation, by its ruby-align: where it
// starts in free room, and how much each of its places (spreadOn) takes. space-around leaves
// at each end half of what a place takes, and what Chrome makes of it in two cases: an
// annotation has at most its font size there, and a base in a justified block nothing. An
// annotation of a text-align of its own keeps it under space-around.
func (c *inlineContent) alignRuby(
	st *computed.Computed,
	l line,
	dir computed.Direction,
	free float32,
) (float32, float32) {
	if free <= 0 || st.RubyAlign == computed.RubyStart {
		return alignOffset(computed.Start.Resolve(dir), free, c.unit), 0
	}

	around := st.RubyAlign == computed.RubySpaceAround
	if side, own := c.ownSide(st); around && own {
		return alignOffset(side.Resolve(dir), free, c.unit), 0
	}

	places := 0
	if st.RubyAlign != computed.RubyCenter {
		places = c.spreadOn(l)
	}
	flush := around && c.baseOfJustified()

	switch {
	case flush && places == 0:
		return alignOffset(computed.Start.Resolve(dir), free, c.unit), 0
	case places == 0:
		return alignOffset(computed.Center.Resolve(dir), free, c.unit), 0
	case !around:
		return 0, free / float32(places)
	}

	ends := free / float32(places+1)
	if flush {
		return alignOffset(computed.Start.Resolve(dir), ends, c.unit), ends
	}
	if isAnnotation(c.owner) {
		ends = min(ends, 2*st.Font.Size)
	}

	return ends / 2, (free - ends) / float32(places)
}

// ownSide is the side the text-align of an annotation of style st sets it on, false for a
// base and for an annotation that text-align leaves to ruby-align: at the start, as Chrome's
// sheet has it, or justified.
func (c *inlineContent) ownSide(st *computed.Computed) (computed.TextAlign, bool) {
	side := lastLineAlign(st)
	left := st.TextAlign == computed.Start || st.TextAlign == computed.Justify || side == computed.Justify

	return side, isAnnotation(c.owner) && !left
}

// baseOfJustified reports whether c is the base of a ruby in a block of text-align: justify.
func (c *inlineContent) baseOfJustified() bool {
	column := c.owner
	if column.column == nil {
		column = column.parent
	}
	if isAnnotation(c.owner) || column.parent == nil {
		return false
	}

	return column.parent.st.TextAlign == computed.Justify
}
