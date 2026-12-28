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
// annotation has at most its font size there, and a base in a justified block nothing.
func (c *inlineContent) alignRuby(
	st *computed.Computed,
	l line,
	dir computed.Direction,
	free float32,
) (float32, float32) {
	if free <= 0 || st.RubyAlign == computed.RubyStart {
		return alignOffset(computed.Start.Resolve(dir), free, c.unit), 0
	}

	places := 0
	if st.RubyAlign != computed.RubyCenter {
		places = c.spreadOn(l)
	}
	around := st.RubyAlign == computed.RubySpaceAround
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
