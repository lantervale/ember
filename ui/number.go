package ui

import (
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/ui/control"
)

// settle readies the commit of n, where it is a number input of a program, as the old ember/ui's
// NumberField takes its text: kept within min and max on a step, and what doesn't read as a
// number back to its value. A game's field holds a number; a browser's page keeps what was typed,
// which is then :invalid and which its form refuses.
func (d *Document) settle(n *Node) {
	if d.browserPage() {
		return
	}
	if num, ok := d.machine(n).(*control.Number); ok {
		num.Settle()
	}
}

// stepNumber steps the number input n one step by Up or Down, ten with
// Shift as the old ember/ui's NumberField does. In a browser's page each
// press is a change of its own, where a program hears one as the focus
// leaves.
func (d *Document) stepNumber(n *Node, num *control.Number, i control.Intent, shift bool) {
	times := 1
	if shift {
		times = 10
	}
	for range times {
		d.fire(n, num.Do(i))
	}
	if d.browserPage() {
		d.fire(n, num.Blur())
	}
}

// wheelNumber steps the focused number input by the wheel while the
// pointer is over it, as Chrome does, Shift ten steps at a time. It
// reports whether the wheel went to it rather than to scrolling.
func (d *Document) wheelNumber(in *input.State) bool {
	w := in.Wheel().Y
	n := d.focused()
	num, ok := d.machine(n).(*control.Number)
	if w == 0 || !ok || !contains(d.hovered, n) {
		return false
	}
	i := control.Up
	if w < 0 {
		i = control.Down
	}
	d.stepNumber(n, num, i, inputfeed.Of(in).RawDown(int(input.KeyShift)))
	return true
}
