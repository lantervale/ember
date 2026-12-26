package kit

import (
	"github.com/lantervale/ember/ui"
)

// The names of the kit's own elements, which a type selector matches.
const (
	boxName   = "kit-box"
	textName  = "kit-text"
	pressName = "kit-press"
)

// newBox is a kit-box, a block that holds others.
func newBox(args ...ui.Arg) *ui.Node { return ui.Element(boxName, args...) }

// newText is a kit-text, a run of a line.
func newText(args ...ui.Arg) *ui.Node { return ui.Element(textName, args...) }

// newPress is a kit-press, a box in a line that does what a button does.
func newPress(args ...ui.Arg) *ui.Node {
	pressed := ui.Element(pressName, ui.Press())
	for _, arg := range args {
		arg.Apply(pressed)
	}

	return pressed
}
