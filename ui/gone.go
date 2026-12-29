package ui

import (
	"maps"
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/paint"
)

// forgetGone drops what d keeps of the nodes that left it, for d alone: where one was
// scrolled by hand, what it offers, its keys as read, whether it was typed in or clicked
// last. One kept would keep all it was dropped with, as it knows its parent. What a person typed or a program gave
// is on the node itself, and goes with it.
func (d *Document) forgetGone() {
	maps.DeleteFunc(d.parsed, func(n *Node, _ parsedKeys) bool { return !d.inDocument(n) })
	maps.DeleteFunc(d.scrolls, func(n *Node, _ *paint.Scrolling) bool { return !d.inDocument(n) })
	maps.DeleteFunc(d.suggests, func(n *Node, _ *suggestions) bool { return !d.inDocument(n) })
	for _, last := range []**Node{&d.typing, &d.lastClick, &d.lastPress} {
		if !d.inDocument(*last) {
			*last = nil
		}
	}
	for _, n := range slices.Clone(d.modals) {
		if !d.inDocument(n) {
			d.endModal(n)
		}
	}
}

// endModal has the dialog n, which left the page, hold it no longer, as a browser does. It
// stays open, and shows as any other element once it is back.
func (d *Document) endModal(n *Node) {
	m, ok := d.machine(n).(*control.Dialog)
	if !ok {
		return
	}

	m.Modal = false
	d.closed(n, m)
}

// detached reports whether n is in no page: what is above it ends at no Document's root.
func detached(n *Node) bool {
	for dom.ParentOf(n) != nil {
		n = dom.ParentOf(n)
	}

	return !dom.Data(n).Root()
}

// forgetPast clears the room past list's end, which a longer one before it filled: what is
// there would be held for as long as the list is.
func forgetPast[T any](list []T) { clear(list[len(list):cap(list)]) }
