package kit

import "github.com/lantervale/ember/ui"

// rangeName is the name of the kit's element that holds a number.
const rangeName = "kit-range"

// Slider is an element of class "kit-slider" that holds a number, value
// at first, between 0 and 100 unless Range bounds it and on its Step,
// dragged, clicked or stepped by the arrow keys.
func Slider(value float64, args ...ui.Arg) *ui.Node {
	slider := ui.Element(rangeName,
		ui.Range(),
		ui.Class("kit-slider"),
		ui.BaseStyle(sliderStyle),
		ui.Value(format(value)),
	)
	for _, arg := range args {
		arg.Apply(slider)
	}

	return slider
}
