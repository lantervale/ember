package layout

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// The keywords of text-align-last that name no side of their own.
const (
	lastLineAuto        = "auto"
	lastLineMatchParent = "match-parent"
)

//nolint:gochecknoglobals // the sides text-align-last names
var lastLineSides = map[string]computed.TextAlign{
	"start":   computed.Start,
	"end":     computed.End,
	"left":    computed.Left,
	"right":   computed.Right,
	"center":  computed.Center,
	"justify": computed.Justify,
}

// lastLineAlign is how the last line of the block n is aligned, and each of its lines a
// forced break ends: as text-align-last says, or under auto as text-align does, a
// justified block's from its start.
func lastLineAlign(n *node) computed.TextAlign {
	word := n.st.AlignLast
	if word == lastLineMatchParent && n.box != nil {
		word = parentsLastLine(n.box.Node)
	}
	if side, named := lastLineSides[word]; named {
		return side
	}
	if n.st.TextAlign == computed.Justify {
		return computed.Start
	}

	return n.st.TextAlign
}

// parentsLastLine is what match-parent takes for the element n: its parent's
// text-align-last, start and end as the side they are in the parent's direction.
func parentsLastLine(n *dom.Node) string {
	if n == nil || n.Parent() == nil {
		return lastLineAuto
	}
	parent := n.Parent()
	st := styleOf(parent)
	word := st.AlignLast
	if word == lastLineMatchParent {
		word = parentsLastLine(parent)
	}

	if word != "start" && word != "end" {
		return word
	}
	if lastLineSides[word].Resolve(st.Dir) == computed.Right {
		return "right"
	}

	return "left"
}

// justifies reports whether any line of the block is justified.
func (c *inlineContent) justifies() bool {
	st := c.owner.st

	return st.TextAlign == computed.Justify || lastLineAlign(c.owner) == computed.Justify
}
