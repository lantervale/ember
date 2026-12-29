package ui

import (
	"maps"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// openGroup is the disclosures of one name in one tree, of which one at most is open.
type openGroup struct {
	root *Node
	name string
}

// openGroups is which disclosure each group has open, and what a pass over the controls found.
type openGroups struct {
	holders map[openGroup]*Node
	// open are the disclosures of a name found open, turned those of them that were closed.
	open, turned []*Node
}

// groupOf is the group of the disclosure n, false for one without a name.
func groupOf(n *Node) (openGroup, bool) {
	name, _ := n.Attr("name")
	if name == "" {
		return openGroup{}, false
	}

	root := n
	for above := dom.ParentOf(root); above != nil; above = dom.ParentOf(root) {
		root = above
	}

	return openGroup{root: root, name: name}, true
}

// noteOpen has settleGroups look at the disclosure n where it is open and has a name.
func (d *Document) noteOpen(n *Node, open, turned bool) {
	if !open || !has(n, "name") {
		return
	}

	d.folds.open = append(d.folds.open, n)
	if turned {
		d.folds.turned = append(d.folds.turned, n)
	}
}

// settleGroups leaves one disclosure open in each group, as HTML has it: the one the program
// opened last in the tree, else the one that was open already, else the first. One that comes
// into the tree open, or takes the name of the others, closes when there is an open one.
func (d *Document) settleGroups() {
	g := &d.folds
	if len(g.open) == 0 && len(g.holders) == 0 {
		return
	}
	maps.DeleteFunc(g.holders, func(group openGroup, n *Node) bool {
		return !d.holdsGroup(n, group)
	})

	for _, n := range g.turned {
		d.tellShut(d.hold(n))
	}
	for _, n := range g.open {
		group, _ := groupOf(n)
		holder := g.holders[group]
		if holder == nil {
			d.hold(n)
		} else if holder != n && d.Open(n) {
			d.shut(n)
			d.tellShut(n)
		}
	}

	clear(g.open)
	clear(g.turned)
	g.open, g.turned = g.open[:0], g.turned[:0]
}

// hold has the disclosure n be the open one of its group, and is the one it closed for that, nil
// for none.
func (d *Document) hold(n *Node) *Node {
	group, named := groupOf(n)
	if !named || !d.Open(n) {
		return nil
	}

	g := &d.folds
	if g.holders == nil {
		g.holders = map[openGroup]*Node{}
	}
	before := g.holders[group]
	g.holders[group] = n

	if before == nil || before == n || !d.holdsGroup(before, group) {
		return nil
	}
	d.shut(before)

	return before
}

// holdsGroup reports whether n is open, and still of group.
func (d *Document) holdsGroup(n *Node, group openGroup) bool {
	now, named := groupOf(n)

	return named && now == group && d.Open(n)
}

func (d *Document) shut(n *Node) {
	m, ok := d.machine(n).(*control.Details)
	if !ok {
		return
	}

	m.SetOpen(false)
	d.sync(n, m)
}

func (d *Document) tellShut(n *Node) {
	if n != nil {
		d.fire(n, control.Toggled)
	}
}
