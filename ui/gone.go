package ui

import (
	"maps"

	"github.com/lantervale/ember/ui/paint"
)

// forgetGone drops what d keeps of the nodes that left it, for d alone: where one was
// scrolled by hand, what it offers, its keys as read. What a person typed or a program gave
// is on the node itself, and goes with it.
func (d *Document) forgetGone() {
	maps.DeleteFunc(d.parsed, func(n *Node, _ parsedKeys) bool { return !d.inDocument(n) })
	maps.DeleteFunc(d.scrolls, func(n *Node, _ *paint.Scrolling) bool { return !d.inDocument(n) })
	maps.DeleteFunc(d.suggests, func(n *Node, _ *suggestions) bool { return !d.inDocument(n) })
}
