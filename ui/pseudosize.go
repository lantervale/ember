package ui

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// resolvedPseudo is the width or height of n's ::before or ::after box as Chrome's
// getComputedStyle resolves it: the size layout used, in px, of its content box, or
// of its border box under box-sizing: border-box. False for another property or
// pseudo-element, for a box not laid out or not shown, and for an inline box, whose
// computed value stands.
func (d *Document) resolvedPseudo(n *Node, pseudo, name string) (string, bool) {
	if name != "width" && name != "height" || d.tree == nil {
		return "", false
	}
	var g *Node
	switch pseudo {
	case "before":
		g = dom.Data(n).Before
	case "after":
		g = dom.Data(n).After
	}
	if g == nil || d.tree.Of[g] == nil || undisplayed(n) || !d.holds(n) {
		return "", false
	}
	st := dom.Data(g).Style
	if st == nil || st.Display == computed.Inline {
		return "", false
	}

	b := d.tree.Of[g]
	size := dom.BorderBoxOf(g)
	if st.BoxSizing != computed.BorderBox {
		size.W -= b.Border.Horizontal() + b.Padding.Horizontal()
		size.H -= b.Border.Vertical() + b.Padding.Vertical()
	}
	used := size.W
	if name == "height" {
		used = size.H
	}

	return pixelsOf(used), true
}
