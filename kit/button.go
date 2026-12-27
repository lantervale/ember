package kit

import (
	"github.com/lantervale/ember/ui"
)

// Button is a button of class "kit-button" showing text.
// Primary and Destructive are the call to action and the dangerous one; ui.Disabled() greys it out.
func Button(text string, args ...ui.Arg) *ui.Node {
	button := newPress(
		ui.Class("kit-button"),
		ui.DefaultStyle(buttonStyle),
		ui.Type("submit"),
		ui.Text(text),
	)
	for _, arg := range args {
		arg.Apply(button)
	}

	return button
}
