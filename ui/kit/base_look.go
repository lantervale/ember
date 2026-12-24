package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// baseLook gives the palette, under its theme's names, and what the kit gives plain elements.
func baseLook() []rule {
	checkbox := selector.Tag("input").Attr(selector.Attr("type").Equals("checkbox"))
	toggle := checkbox.Attr(selector.Attr("switch"))
	progress := selector.Tag("progress")

	return []rule{
		on(selector.Any().Root(),
			"--panel-color: rgba(29, 25, 25, 0.86)",
			"--border-color: #ad9773",
			"--light-text: #f7efdd",
			"--muted-color: #b8b1a6",
			"--accent-color: #ffce76",
			"--hover-color: rgba(111, 89, 63, 0.95)",
			"--active-color: #957345",
			"--window-color: #26221f",
			"--window-bar: #2e2a26",
			"--window-edge: rgba(255, 255, 255, 0.08)",
			"--button-color: rgba(63, 53, 44, 0.95)",
			"--disabled-color: rgba(48, 48, 48, 0.8)",
			"--font-size: 15px",
		),

		on(selector.Tag("html"),
			`font-family: "Go", sans-serif`,
			"font-size: var(--font-size)",
			"color: var(--light-text)",
		),

		// Kit screens fill their window: no default 8px round the body.
		typed(selector.Tag("body"),
			style.Margin(style.Px(0)),
		),

		// Plain controls take kit's accent rather than Chrome's blue: ranges and progress bars
		// through accent-color, checked checkboxes and switches in it, a switch off and a progress
		// bar's track in kit's dark.
		on(selector.Tag("input").Attr(selector.Attr("type").Equals("range")),
			"accent-color: var(--accent-color)",
		).also(progress),
		on(checkbox.Checked(),
			"background-color: var(--accent-color)",
			"border-color: var(--accent-color)",
			"color: var(--window-color)",
		),
		typed(toggle,
			style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
			style.BackgroundColor(style.Hex("#3a332c")),
			style.Color(style.Hex("#f4ede4")),
		),
		on(toggle.Checked(),
			"background-color: var(--accent-color)",
			"color: #f4ede4",
		),
		on(progress,
			"border: 1px solid var(--border-color)",
			"border-radius: 4px",
			"background-color: rgba(0, 0, 0, 0.7)",
		),

		typed(selector.Any().Selection(),
			style.BackgroundColor(style.RGBA(255, 158, 46, 0.35)),
		),

		// Controls sharing a row are one height (kit's TestKitPagesLineUp checks it); a control, or a
		// row of them, keeping its own height carries class "own-height".
		typed(selector.Class("own-height")),
	}
}
