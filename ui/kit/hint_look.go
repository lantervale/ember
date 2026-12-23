package kit

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
)

// hintLook shows a hint's keyboard text, or the text of the device the nearest
// data-input-device names: html's, kept by ui, or a panel's own, which wins.
func hintLook() []rule {
	hint := selector.Class("kit-hint")
	anyDevice := selector.Any().Attr(selector.Attr("data-input-device"))

	byDefault := []rule{
		on(hint.Child(selector.Tag("span")),
			"display: none",
		),
		on(hint.Child(selector.Class("kit-hint-keyboard")),
			"display: inline",
		),
	}

	// A panel's own device inside html's: two attributes outweigh one, and the
	// panel's rules come last.
	var inHTML, inPanel, inPanelOfDevice []rule
	for _, name := range []string{"mouse", "gamepad", "touch"} {
		device := selector.Any().Attr(selector.Attr("data-input-device").Equals(name))
		hinted := hint.Class("kit-has-" + name)
		keyboard := hinted.Child(selector.Class("kit-hint-keyboard"))
		own := hinted.Child(selector.Class("kit-hint-" + name))

		inHTML = append(inHTML,
			on(device.Descendant(keyboard), "display: none"),
			on(device.Descendant(own), "display: inline"),
		)
		inPanel = append(inPanel,
			on(anyDevice.Descendant(anyDevice).Descendant(own), "display: none"),
			on(anyDevice.Descendant(anyDevice).Descendant(keyboard), "display: inline"),
		)
		inPanelOfDevice = append(inPanelOfDevice,
			on(anyDevice.Descendant(device).Descendant(keyboard), "display: none"),
			on(anyDevice.Descendant(device).Descendant(own), "display: inline"),
		)
	}

	return slices.Concat(byDefault, inHTML, inPanel, inPanelOfDevice)
}
