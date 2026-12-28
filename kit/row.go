package kit

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// Row lines its children up left to right, the old ember/ui's Row: a flex box of class "kit-row",
// 4 points apart, stretched to its height. Classes change it: "kit-justify-start",
// "kit-justify-center", "kit-justify-end" and "kit-justify-between" place the children along it,
// "kit-align-start", "kit-align-center" and "kit-align-end" across it, and "kit-toolbar", "kit-body" and
// "kit-footer" are the old ember/ui's paddings and gaps. A child of class "kit-expand" grows into the
// room left, and one of class "kit-fill" stretches across.
func Row(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{
		ui.Class("kit-row"),
		ui.BaseStyle(rowBoxStyle),
	}

	return newBox(append(own, args...)...)
}

// Column stacks its children top to bottom, the old ember/ui's Column: Row's classes, down.
func Column(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{
		ui.Class("kit-column"),
		ui.BaseStyle(columnBoxStyle),
	}

	return newBox(append(own, args...)...)
}

// Gap keeps px points between a row's, column's or grid's children, the old ember/ui's Gap.
// Gap and Padding are the element's own style, as a css.Style is: of two that set one
// property, the later argument wins. A second css.Style counts as writing the first again.
func Gap(px float32) ui.Arg {
	return ui.Styled(style.Gap(points(px)))
}

// Padding keeps px points between a container's edge and its children, the old ember/ui's Padding.
func Padding(px float32) ui.Arg {
	return ui.Styled(style.Padding(points(px)))
}

func points(v float32) style.Size { return style.Px(float64(v)) }
