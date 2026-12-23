package kit

import "github.com/lantervale/ember/ui/selector"

// thumbnailsLook draws a dark rounded well of 118×112 cells, each a faint rounded card, the
// selected one amber with an accent edge.
func thumbnailsLook() []rule {
	thumbnails := selector.Class("kit-thumbnails")
	thumbnail := selector.Class("kit-thumbnail")
	selected := thumbnail.Attr(selector.Attr("aria-selected").Equals("true"))
	disabled := thumbnail.Attr(selector.Attr("aria-disabled").Equals("true"))
	picture := selector.Class("kit-thumbnail-picture")
	name := selector.Class("kit-thumbnail-name")

	return []rule{
		on(thumbnails,
			"display: grid",
			"grid-template-columns: repeat(auto-fill, 118px)",
			"grid-auto-rows: 112px",
			"padding: 6px",
			"overflow-y: auto",
			"min-height: 0",
			"background-color: #1f1b18",
			"border: 1px solid var(--window-edge)",
			"border-radius: 6px",
			"color: var(--light-text)",
			"font-size: 13px",
			"text-shadow: none",
		),
		on(thumbnails.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: -2px",
		),
		on(thumbnail,
			"display: flex",
			"flex-direction: column",
			"align-items: center",
			"margin: 5px",
			"padding: 10px 6px 0",
			"min-width: 0",
			"border-radius: 8px",
			"background-color: rgba(255, 255, 255, 0.03)",
		),
		on(selected,
			"background-color: rgba(255, 158, 46, 0.12)",
			"outline: 1.5px solid var(--accent-color)",
			"outline-offset: -1.5px",
		),
		on(picture,
			"flex: none",
			"width: 72px",
			"height: 46px",
		),
		on(name,
			"margin-top: 10px",
			"max-width: 100%",
			"font-size: 12px",
			"white-space: nowrap",
			"overflow: hidden",
			"text-overflow: ellipsis",
		),
		on(selected.Child(name),
			"font-weight: bold",
		),
		on(disabled.Child(name),
			"color: var(--muted-color)",
		),
		on(disabled.Child(picture),
			"opacity: 0.35",
		),
	}
}
