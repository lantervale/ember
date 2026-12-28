package ui

import (
	"iter"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// moving are the elements whose shown values move in this frame, and those they hold and do
// not draw.
func (d *Document) moving() iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		for n := range d.trans.Moving() {
			if !d.withHeld(n, yield) {
				return
			}
		}
	}
}

// withHeld calls yield with n, then with the elements an inline n holds and does not draw,
// which fade with it (box.Box.Held), until it answers false.
func (d *Document) withHeld(n *Node, yield func(*Node) bool) bool {
	if !yield(n) {
		return false
	}
	st := dom.Data(n).Shown

	return st == nil || st.Display != computed.Inline || d.eachHeld(n, yield)
}

// eachHeld calls yield with what is drawn in n and Held, through the inline elements in n
// and those of no box, until it answers false.
func (d *Document) eachHeld(n *Node, yield func(*Node) bool) bool {
	for c := range dom.Drawn(n) {
		if b := d.boxOf(c); b != nil && b.Held && !yield(c) {
			return false
		}
		st := dom.Data(c).Shown
		through := st != nil && (st.Display == computed.Inline || st.Display == computed.Contents)
		if through && !d.eachHeld(c, yield) {
			return false
		}
	}

	return true
}

// moves reports whether what n shows moves in this frame.
func (d *Document) moves(n *Node) bool {
	if d.trans.Running(n) {
		return true
	}
	b := d.boxOf(n)
	if b == nil {
		return false
	}
	for holder := range b.HeldIn() {
		if d.trans.Running(holder) {
			return true
		}
	}

	return false
}

func (d *Document) boxOf(n *Node) *box.Box {
	if d.tree == nil {
		return nil
	}

	return d.tree.Of[n]
}
