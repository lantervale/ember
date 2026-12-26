package kit

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// ColorRect is a div of class "kit-color-rect" filled with c: a colour, or a variable
// that holds one, such as style.Var(AccentColor). It is as large as its box: give it a
// size with a class or the style of its parent's layout.
func ColorRect[V style.ColorValue](c V, args ...ui.Arg) *ui.Node {
	rect := html.Div(
		ui.Class("kit-color-rect"),
		ui.Styled(style.BackgroundColor(c)),
	)
	for _, arg := range args {
		arg.Apply(rect)
	}

	return rect
}
