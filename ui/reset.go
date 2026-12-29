package ui

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// A reset button presses, is of type reset, and its aria-controls names a
// text field, or without one sits beside it: a click empties that field, as HTML's reset brings a form's
// fields back, and the field emits Edited and Changed; the focus stays
// where it was. One that controls a search field shows only while the
// search holds text, as a search field's clear button; in a page written
// for a browser it always shows, as there.

// resetField is the text field the reset button n empties, nil when n
// isn't one. An input of type reset presses and empties nothing: in HTML
// it resets its form, which ui does not do.
func (d *Document) resetField(n *Node) *Node {
	if n == nil || n.IsText() || dom.TagOf(n) == dom.Input || !presses(n) {
		return nil
	}
	if t, _ := n.Attr("type"); t != typeReset {
		return nil
	}
	if id, _ := n.Attr("aria-controls"); id != "" {
		if f := d.byID(id); f != nil && textOf(d.machine(f)) != nil {
			return f
		}
		return nil
	}
	if p := dom.ParentOf(n); p != nil {
		for f := range dom.ChildrenOf(p) {
			if !f.IsText() && textOf(d.machine(f)) != nil {
				return f
			}
		}
	}
	return nil
}

// reset empties the field the reset button n controls.
func (d *Document) reset(n *Node) {
	f := d.resetField(n)
	t := textOf(d.machine(f))
	if t == nil || t.Blank() {
		return
	}
	d.dropComposed(t)
	t.SetValue("")
	d.fire(f, control.Input|control.Changed)
}

// showReset hides the reset button n while the search it clears is empty. A page written for
// a browser is left as it is: the attribute would be there for its scripts to read.
func (d *Document) showReset(n *Node) {
	if d.browserPage() {
		return
	}

	f := d.resetField(n)
	t := textOf(d.machine(f))
	if t == nil || !t.Search() {
		return
	}
	switch _, hidden := n.Attr("hidden"); {
	case t.Empty() && !hidden:
		n.SetAttr("hidden", "")
	case !t.Empty() && hidden:
		n.RemoveAttr("hidden")
	}
}
