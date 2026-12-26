package kit

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// hintLook shows a hint's keyboard text, or the text of the device the nearest
// data-input-device names: html's, kept by ui, or a panel's own, which wins.
func hintLook() []rule {
	hint := selector.Class("kit-hint")
	anyDevice := selector.Any().Attr(selector.Attr("data-input-device"))

	byDefault := []rule{
		typed(hint.Child(selector.Tag(textName)),
			style.Display(style.DisplayNone),
		),
		typed(hint.Child(selector.Class("kit-hint-keyboard")),
			style.Display(style.DisplayInline),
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
			typed(device.Descendant(keyboard),
				style.Display(style.DisplayNone),
			),
			typed(device.Descendant(own),
				style.Display(style.DisplayInline),
			),
		)
		inPanel = append(inPanel,
			typed(anyDevice.Descendant(anyDevice).Descendant(own),
				style.Display(style.DisplayNone),
			),
			typed(anyDevice.Descendant(anyDevice).Descendant(keyboard),
				style.Display(style.DisplayInline),
			),
		)
		inPanelOfDevice = append(inPanelOfDevice,
			typed(anyDevice.Descendant(device).Descendant(keyboard),
				style.Display(style.DisplayNone),
			),
			typed(anyDevice.Descendant(device).Descendant(own),
				style.Display(style.DisplayInline),
			),
		)
	}

	return slices.Concat(byDefault, inHTML, inPanel, inPanelOfDevice)
}
