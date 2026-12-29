package ui

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// controlOf is the control n stands for: n itself when it is one, else the only control of
// that kind n holds, as a kit.Switch holds its check and a kit.Table its grid. With none, or
// more than one, it is n.
func (d *Document) controlOf(n *Node, kind func(*Node) bool) *Node {
	if n == nil || n.IsText() || kind(n) || d.machine(n) != nil {
		return n
	}

	var held []*Node
	for c := range dom.ChildrenOf(n) {
		dom.Walk(c, func(c *Node) bool {
			if !kind(c) {
				return len(held) < 2
			}
			held = append(held, c)
			return false
		})
	}

	if len(held) != 1 {
		return n
	}
	return held[0]
}

// checks reports whether n is checked or not: a checkbox, a radio or a menu's item.
func (d *Document) checks(n *Node) bool {
	if isMenuItem(n) || d.isRadio(n) {
		return true
	}
	_, ok := d.machine(n).(*control.Checkbox)
	return ok
}

// selectsOne reports whether one of n's children is selected: a select, a tablist, a grid or a
// listbox.
func (d *Document) selectsOne(n *Node) bool {
	if roleOf(n) == roleTablist || isGrid(n) || isListbox(n) {
		return true
	}
	_, ok := d.machine(n).(*control.Select)
	return ok
}

// holdsValue reports whether n has a value a program sets: a field, a select, a range or a
// check.
func (d *Document) holdsValue(n *Node) bool {
	switch m := d.machine(n).(type) {
	case *control.Select, *control.Range, *control.Checkbox, *control.Radio:
		return true
	default:
		return textOf(m) != nil
	}
}
