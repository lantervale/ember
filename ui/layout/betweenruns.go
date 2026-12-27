package layout

import (
	"unicode"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// splitsBefore reports whether a line may break in an emergency between run i, whose
// text starts with first, and the word of another run right before it: where the
// element that holds both wraps and has overflow-wrap, whatever the runs' own say, as
// CSS Text gives the boundary to their nearest common ancestor. A mark stays with the
// letter it is over.
func (c *inlineContent) splitsBefore(i int, first rune) bool {
	if first == ' ' || unicode.IsMark(first) {
		return false
	}
	k := c.wordBefore()
	if k < 0 || c.pieces[k].run == i {
		return false
	}

	st := c.sharedStyle(c.pieces[k].run, i)

	return wraps(st.WhiteSpace) && st.WrapsAnywhere()
}

// splitStyle is the style that lets a line break at piece i, an emergency: its run's, or
// between two runs that of the element that holds both.
func (c *inlineContent) splitStyle(i int) *computed.Computed {
	p := c.pieces[i]
	if !p.start {
		return c.runs[p.run].st
	}
	for k := i - 1; k >= 0; k-- {
		if c.pieces[k].kind == word {
			return c.sharedStyle(c.pieces[k].run, p.run)
		}
	}

	return c.owner.st
}

// sharedStyle is the style of the nearest element that holds the text of runs a and b,
// the owner's where it holds them itself.
func (c *inlineContent) sharedStyle(a, b int) *computed.Computed {
	first := c.runs[a].box.Node
	second := c.runs[b].box.Node
	if first == nil || second == nil {
		return c.owner.st
	}

	for e := first.Parent(); e != nil && e != c.owner.box.Node; e = e.Parent() {
		if holds(e, second) {
			return styleOf(e)
		}
	}

	return c.owner.st
}

// holds reports whether n is inside e.
func holds(e, n *dom.Node) bool {
	for up := n.Parent(); up != nil; up = up.Parent() {
		if up == e {
			return true
		}
	}

	return false
}
