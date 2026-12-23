package agent

import "github.com/lantervale/ember/ui/selector"

// closedMenus hides a menu until it opens.
func closedMenus() []rule {
	return []rule{
		on(selector.Any().Attr(selector.Attr("role").Equals("menu")).Not(selector.Any().Attr(selector.Attr("open"))),
			"display: none",
		),
	}
}

// drawnByUI are the elements ui adds to a page: a title's tip, what a drag
// carries, the handles of a selection.
func drawnByUI() []rule {
	handle := selector.Class("ember-selection-handle")

	return []rule{
		on(selector.Class("ember-title-tip"),
			"position: fixed",
			"z-index: 2147483647",
			"pointer-events: none",
			"width: max-content",
			"max-width: 400px",
			"padding: 3px 6px",
			"border: 1px solid #c8c8c8",
			"border-radius: 4px",
			"background-color: #fff",
			"color: #222",
			"font: 12px sans-serif",
			"white-space: pre-line",
			"overflow-wrap: break-word",
			"box-shadow: 0 2px 6px rgba(0, 0, 0, 0.2)",
			"user-select: none",
		),
		on(selector.Class("ember-drag-image"),
			"position: fixed",
			"z-index: 2147483647",
			"pointer-events: none",
			"width: max-content",
			"max-width: 300px",
			"overflow: hidden",
			"white-space: pre",
			"opacity: 0.75",
			"user-select: none",
		),
		on(handle,
			"position: fixed",
			"z-index: 2147483647",
			"width: 20px",
			"height: 20px",
			"background-color: #1a73e8",
			"user-select: none",
			"border-radius: 50% 0 50% 50%",
		),
		on(handle.Attr(selector.Attr("data-side").Equals("end")),
			"border-radius: 0 50% 50% 50%",
		),
	}
}
