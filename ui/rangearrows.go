package ui

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/control"
)

// rangeArrow is the arrow i on the range n of a browser's page, as Left for less or Right for
// more: Up is more, and Right too unless the track fills from the right. Down a vertical track
// that fills from its top, Down is more. In writing-mode sideways-lr, whose track fills from its
// bottom, Left is always more.
func (d *Document) rangeArrow(n *Node, i control.Intent) control.Intent {
	b := d.tree.Of[n]
	if b == nil || b.Style == nil {
		return i
	}

	vertical := b.Style.Mode.Vertical()
	backwards := (b.Style.Dir == computed.RTL) != b.Style.Mode.Upward()

	var more bool
	switch i {
	case control.Up, control.Down:
		upwards := !vertical || backwards
		more = (i == control.Up) == upwards
	case control.Left, control.Right:
		leftwards := b.Style.Mode.Upward() || !vertical && backwards
		more = (i == control.Left) == leftwards
	case control.None, control.Activate, control.Back, control.Home, control.End, control.PageUp, control.PageDown:
		return i
	}

	if more {
		return control.Right
	}

	return control.Left
}
