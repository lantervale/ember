package ui

import (
	"iter"

	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/paint"
)

// moving are the elements whose shown values move in this frame, and the blocks that cut
// one of them: such a block is not in its box, and fades with it.
func (d *Document) moving() iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		for n := range d.trans.Moving() {
			if !yield(n) || !d.eachBlockIn(n, yield) {
				return
			}
		}
	}
}

// eachBlockIn calls yield with the blocks that cut n, until it answers false.
func (d *Document) eachBlockIn(n *Node, yield func(*Node) bool) bool {
	b := d.boxOf(n)
	if b == nil {
		return true
	}
	for _, part := range b.Parts {
		if part.Cuts && !yield(part.Node) {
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
	for holder := range paint.HeldIn(b) {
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
