package kit

import (
	"github.com/lantervale/ember/ui"
)

// Separator is a box of class "kit-separator", a 1-point
// line in the border colour, inset 6 points at its ends, in a 9-point
// slot, as between a menu's items. Divider makes it the plain
// line across the old ember/ui's forms and dialogs, and Vertical stands it up,
// one line of text tall, between the items of a row.
func Separator(args ...ui.Arg) *ui.Node {
	line := newBox(
		ui.Class("kit-separator"),
		ui.BaseStyle(separatorStyle),
		ui.Attr("role", "separator"),
	)
	for _, arg := range args {
		arg.Apply(line)
	}

	return line
}
