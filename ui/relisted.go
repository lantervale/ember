package ui

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// The Document keeps lists of its page: the controls, the forms, the pictures, and what
// takes the focus. They are made by a walk of all the page, once a change may have put
// something in one, taken something out or given it another place there. Where that cannot
// be told, it may have.

// unlisted are the attributes no list reads: changed, they leave each list as it is.
// An id is not one of them, as a reset button finds its field by it.
//
//nolint:gochecknoglobals // lookup table
var unlisted = map[string]bool{
	dom.ClassChanged: true,
	"[title":         true,
	"[aria-current":  true,
	"[aria-expanded": true,
	"[aria-hidden":   true,
	"[aria-label":    true,
	"[aria-pressed":  true,
	"[aria-selected": true,
}

// leavesLists reports whether a change that dom.Pipeline.Changed names key leaves the lists as
// they are, whatever the element. Of one that moved, its new parent asks (bringsListed).
func leavesLists(key string) bool {
	if key == dom.Moved || key == dom.Numbers || unlisted[key] {
		return true
	}

	return strings.HasPrefix(key, ".") || strings.HasPrefix(key, "[data-")
}

// ordersOthers reports an element that decides of others whether a list holds them: the
// first legend of a disabled fieldset, the first summary of a details.
func ordersOthers(n *Node) bool {
	return dom.TagOf(n) == dom.Legend || dom.TagOf(n) == dom.Summary || dom.TagOf(n) == dom.Details
}

// relists reports whether a change of n, or of what is below it, may move one of the lists
// since css last ran. It goes where the marks lead alone.
func (d *Document) relists(n *Node) bool {
	data := dom.Data(n)
	if data.Dirty&dom.DirtyTree != 0 && d.changeRelists(n, data.Changed) {
		return true
	}
	if data.Dirty&(dom.DirtyDescendant|dom.DirtyTree) == 0 {
		return false
	}
	for marked := dom.MarkedOf(n); marked.More(); {
		if d.relists(marked.Child()) {
			return true
		}
	}

	return false
}

// changeRelists reports whether what changed on n itself may move one of the lists.
func (d *Document) changeRelists(n *Node, changed []string) bool {
	if len(changed) == 0 {
		return true
	}
	for _, key := range changed {
		switch {
		case key == dom.Children:
			if d.takesListed(n) {
				return true
			}
			d.gone = true
		case !leavesLists(key):
			return true
		}
	}

	return false
}

// takesListed reports whether a child that n was given since css last ran brings something a
// list is to hold.
func (d *Document) takesListed(n *Node) bool {
	for c := range dom.ChildrenOf(n) {
		if d.bringsListed(c) {
			return true
		}
	}

	return false
}

// bringsListed reports whether c came into the page since css last ran with something a list
// is to hold.
func (d *Document) bringsListed(c *Node) bool {
	if c.IsText() {
		return false
	}
	data := dom.Data(c)
	came := data.Style == nil || slices.Contains(data.Changed, dom.Moved)

	return came && d.holdsListed(c)
}

// holdsListed reports whether n or an element below it is one for the lists.
func (d *Document) holdsListed(n *Node) bool {
	listed := false
	dom.Walk(n, func(below *Node) bool {
		if !listed && !below.IsText() {
			listed = d.isListed(below)
		}

		return !listed && !below.IsText()
	})

	return listed
}

// isListed reports whether the walks that make the lists do anything with n.
func (d *Document) isListed(n *Node) bool {
	if ordersOthers(n) || d.machine(n) != nil || progresses(n) || dom.ShowsItsPicture(n) {
		return true
	}
	if dom.TagOf(n) == dom.Form || dom.TagOf(n) == dom.Fieldset {
		return true
	}

	return isTab(n) || isMenuItem(n) || takesFocus(n)
}

// takesFocus reports whether n takes the focus, or would were it not disabled.
func takesFocus(n *Node) bool {
	if _, takes := focusable(n); takes {
		return true
	}

	return disabledField(n)
}
