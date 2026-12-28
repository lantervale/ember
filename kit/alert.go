package kit

import (
	"github.com/lantervale/ember/ui"
)

// Alert is a dialog of class "kit-alert" asking title,
// explained by message, answered by buttons, with the old ember/ui's icon above.
// Show it with Document.ShowModal: the page behind it is inert and the
// focus stays in it, starting on its "kit-primary" button, which Enter
// presses, else on its first button that isn't "kit-destructive", so Enter
// never destroys by default; Escape cancels. Its title is its aria-label,
// so automation names it by its heading. A button answers it: it closes and
// ui.Closed{Node: alert, Value} reports the button's value (its text
// unless ui.Value sets one), Escape an empty one. "kit-destructive" buttons
// stand on the left, the others on the right.
func Alert(title, message string, buttons ...*ui.Node) *ui.Node {
	left := newBox(
		ui.Class("kit-alert-buttons-left"),
		ui.BaseStyle(alertSideStyle),
	)
	right := newBox(
		ui.Class("kit-alert-buttons-right"),
		ui.BaseStyle(alertSideStyle),
	)
	var first, primary *ui.Node
	for _, b := range buttons {
		b.SetAttr("formmethod", "dialog")
		if _, ok := b.Attr("value"); !ok {
			b.SetAttr("value", b.Text())
		}
		if b.HasClass("kit-primary") && primary == nil {
			primary = b
		}
		if !b.HasClass("kit-destructive") && first == nil {
			first = b
		}
		if b.HasClass("kit-destructive") {
			left.Append(b)
		} else {
			right.Append(b)
		}
	}
	if primary == nil {
		primary = first
	}
	if primary != nil {
		primary.SetAttr("autofocus", "")
	}
	icon := newBox(
		ui.Class("kit-alert-icon"),
		ui.BaseStyle(alertIconStyle),
		ui.Text("!"),
	)
	heading := newBox(
		ui.Class("kit-alert-title"),
		ui.BaseStyle(alertTextStyle),
		ui.Text(title),
	)
	explained := newBox(
		ui.Class("kit-alert-message"),
		ui.BaseStyle(alertTextStyle),
		ui.Text(message),
	)
	answers := newBox(
		ui.Class("kit-alert-buttons"),
		ui.BaseStyle(alertButtonsStyle),
		left,
		right,
	)

	return newDialog(
		ui.Class("kit-alert"),
		ui.BaseStyle(alertStyle),
		ui.Attr("aria-label", title),
		icon,
		heading,
		explained,
		answers,
	)
}

// SetAlert changes an Alert's title, its aria-label with it, and its
// message, so one alert asks again about something else.
func SetAlert(alert *ui.Node, title, message string) {
	alert.SetAttr("aria-label", title)
	for _, k := range alert.Children() {
		switch {
		case k.HasClass("kit-alert-title"):
			k.SetText(title)
		case k.HasClass("kit-alert-message"):
			k.SetText(message)
		}
	}
}
