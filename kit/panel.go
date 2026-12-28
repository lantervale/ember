package kit

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// Panel is a box of class "kit-panel" on the panel colour, with a
// border and rounded corners. Title gives it a title bar. Classes "kit-checked" (the old ember/ui's
// toggled look) and "kit-glow" (its Glow) change it.
func Panel(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{
		ui.Class("kit-panel"),
		ui.BaseStyle(panelStyle),
	}

	return newBox(append(own, args...)...)
}

// Title is a panel's title bar, the old ember/ui's Title: a box of class "kit-panel-title". It goes
// first, before the panel's children.
func Title(text string) ui.Arg {
	return newBox(
		ui.Class("kit-panel-title"),
		ui.BaseStyle(panelTitleStyle),
		ui.Text(text),
	)
}

// CollapsiblePanel is the old ember/ui's Collapsible titled panel: a box of class "kit-panel"
// that its title bar folds. A click on the bar, or Enter or Space on it, folds the
// panel to its bar or opens it, emitting ui.Toggled for the panel; a click also emits
// ui.Clicked for the bar.
func CollapsiblePanel(title string, open bool, args ...ui.Arg) *ui.Node {
	arrow := newText(
		ui.Class("kit-fold-arrow"),
		ui.BaseStyle(foldArrowStyle),
	)
	bar := newFoldBar(
		ui.Class("kit-panel-title"),
		ui.BaseStyle(foldBarStyle),
		arrow,
		ui.Text(title),
	)
	own := []ui.Arg{
		ui.Class("kit-panel"),
		ui.BaseStyle(panelStyle),
		bar,
	}
	if open {
		own = append(own, ui.Open())
	}

	return newFold(append(own, args...)...)
}

// Card is the old ember/ui's Pressable panel of class "kit-card": a button of class "panel card" on
// the window colour, with a glow, that a click, Enter or Space presses (ui.Clicked).
func Card(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.Class("kit-panel", "kit-card")}

	return newPress(pressStyle, append(own, args...)...)
}

// HaloColor is what Glow is given: a colour, or a variable that holds one, such as
// style.Var(AccentColor).
type HaloColor interface {
	style.AnyColor | *style.Late[style.AnyColor]
}

// Glow is the old ember/ui's Glow(c, size): a halo of colour c, full at the box's
// edge and fading to nothing size px out. ui fades as (1 - d/size)², which a CSS shadow
// spread by size/4.5 and blurred by size/1.5 follows within a few percent.
func Glow[V HaloColor](c V, size float32) ui.Arg {
	halo := func(colour style.AnyColor) []style.Shadow {
		shadow := style.Shadow{
			Blur:   points(size / 1.5),
			Spread: points(size / 4.5),
			Color:  colour,
		}

		return []style.Shadow{shadow}
	}

	if late, isLate := any(c).(*style.Late[style.AnyColor]); isLate {
		return ui.Styled(style.BoxShadow(style.Into(late, halo)))
	}
	colour, _ := any(c).(style.AnyColor)

	return ui.Styled(style.BoxShadow(halo(colour)))
}
