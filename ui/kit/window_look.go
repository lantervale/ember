package kit

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
)

// windowLook draws a window-coloured box, radius 10, a soft dark glow, a darker title bar with
// traffic lights and a centred title.
func windowLook() []rule {
	return slices.Concat(
		windowBoxLook(),
		windowStatesLook(),
	)
}

// windowBoxLook draws the window, its title bar and its lights.
func windowBoxLook() []rule {
	window := selector.Class("kit-window")
	bar := selector.Class("kit-window-bar")
	title := selector.Class("kit-window-title")
	lights := selector.Class("kit-window-lights")
	light := selector.Class("kit-light")

	return []rule{
		// Centred in the game window until dragged; author rules outrank the user agent's, so a
		// closed one is hidden here too.
		on(window,
			"position: fixed",
			"inset: 0",
			"margin: auto",
			"width: max-content",
			"height: max-content",
			"padding: 0",
			"display: flex",
			"flex-direction: column",
			"background-color: var(--window-color)",
			"border: 1px solid var(--window-edge)",
			"border-radius: 10px",
			"box-shadow: 0 0 12px 4px rgba(0, 0, 0, 0.45)",
			"color: var(--light-text)",
			"text-shadow: none",
		),
		on(window.Not(selector.Any().Attr(selector.Attr("open"))),
			"display: none",
		),
		// Once dragged, left and top in its style place it.
		on(window.Attr(selector.Attr("data-placed")),
			"inset: auto",
			"margin: 0",
		),
		on(bar,
			"position: relative",
			"display: flex",
			"justify-content: center",
			"padding: 10px 72px",
			"background-color: var(--window-bar)",
			"border-radius: 9px 9px 0 0",
		),
		on(title,
			"font-size: 14px",
			"white-space: nowrap",
			"overflow: hidden",
			"text-overflow: ellipsis",
		),
		on(lights,
			"position: absolute",
			"left: 8px",
			"top: 0",
			"bottom: 0",
			"display: flex",
			"align-items: center",
			"gap: 8px",
		),
		on(light,
			"width: 12px",
			"height: 12px",
			"padding: 0",
			"border: none",
			"border-radius: 50%",
			"cursor: pointer",
		),
		on(light.Class("kit-close"),
			"background-color: #ff5f57",
		),
		on(light.Class("kit-minimise"),
			"background-color: #febc2e",
		),
		on(light.Class("kit-zoom"),
			"background-color: #28c840",
		),
	}
}

// windowStatesLook draws the compact, minimised, zoomed and unified windows.
func windowStatesLook() []rule {
	window := selector.Class("kit-window")
	compact := window.Class("kit-compact")
	unified := window.Class("kit-unified")
	minimised := window.Attr(selector.Attr("data-minimised")).Not(selector.Any().Attr(selector.Attr("data-zoomed")))
	zoomed := window.Attr(selector.Attr("data-zoomed"))
	bar := selector.Class("kit-window-bar")
	title := selector.Class("kit-window-title")
	lights := selector.Class("kit-window-lights")
	light := selector.Class("kit-light")

	return []rule{
		on(compact.Child(bar),
			"padding: 6px 58px",
		),
		on(compact.Descendant(title),
			"font-size: 12px",
		),
		on(compact.Descendant(lights),
			"left: 6px",
			"gap: 6px",
		),
		on(compact.Descendant(light),
			"width: 10px",
			"height: 10px",
		),
		on(minimised.Child(selector.Any().Not(bar)),
			"display: none",
		),
		on(minimised.Child(bar),
			"border-radius: 9px",
		),
		on(zoomed,
			"inset: 0",
			"width: auto",
			"height: auto",
			"margin: 0",
			"border-radius: 0",
		),
		on(zoomed.Child(bar),
			"border-radius: 0",
		),
		on(unified.Child(selector.Class("kit-toolbar")),
			"padding: 10px 12px",
			"background-color: var(--window-bar)",
			"border-radius: 9px 9px 0 0",
		),
		on(unified.Descendant(lights),
			"position: static",
			"margin-right: 16px",
		),
	}
}
