package kit

import (
	"github.com/lantervale/ember/ui"
)

// Check is a label of class "kit-check" holding a checkbox
// of class "kit-check-box" and its text, so a click on either toggles it. args
// go to the checkbox, where ui.Checked and ui.Disabled belong; a
// disabled one greys its text too.
func Check(text string, args ...ui.Arg) *ui.Node {
	own := []ui.Arg{
		ui.Type("checkbox"),
		ui.Class("kit-check-box"),
	}
	box := newTick(checkBoxStyle, append(own, args...)...)
	label := newText(
		ui.Class("kit-check-text"),
		ui.Text(text),
	)

	return newToggle("kit-check", box, label)
}

// newToggle is the label of a check or a switch, of class class, round what is ticked and
// its text. One disabled as it is made greys its text.
func newToggle(class string, tick, text *ui.Node) *ui.Node {
	look := toggleStyle
	_, disabled := tick.Attr("disabled")
	if disabled {
		look = disabledToggleStyle
	}

	toggle := newLabel(
		ui.Class(class),
		ui.BaseStyle(look),
		tick,
		text,
	)
	if disabled {
		toggle.AddClass("kit-disabled")
	}

	return toggle
}

// CheckBox is the checkbox of a Check, for reading or setting it.
func CheckBox(check *ui.Node) *ui.Node {
	for _, c := range check.Children() {
		if c.HasClass("kit-check-box") {
			return c
		}
	}
	return nil
}
