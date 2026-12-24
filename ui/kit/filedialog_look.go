package kit

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// fileDialogLook draws the old ember/ui's FileDialog, as mockup A: a 900×580 modal window, its
// toolbar standing for the title bar; places down a darker side, a divider, the list over a
// note and the selection's details; the type, Cancel and Open at the bottom.
func fileDialogLook() []rule {
	return slices.Concat(
		fileDialogBarsLook(),
		fileDialogPanesLook(),
		fileDialogDetailsLook(),
		fileDialogGlyphsLook(),
		fileDialogOwnWindowLook(),
	)
}

// fileDialogBarsLook draws the dialog, its toolbar and its footer's controls.
func fileDialogBarsLook() []rule {
	dialog := selector.Class("kit-file-dialog")
	window := selector.Class("kit-window").Class("kit-file-dialog")
	toolbar := dialog.Child(selector.Class("kit-toolbar"))
	footer := dialog.Child(selector.Class("kit-footer"))
	navButton := toolbar.Child(selector.Class("kit-nav-pair")).Child(selector.Class("kit-button"))

	return []rule{
		on(window,
			"width: calc(100% - 40px)",
			"height: calc(100% - 40px)",
			"max-width: 900px",
			"max-height: 580px",
			"font-size: 16px",
		),
		on(dialog.Child(selector.Class("kit-body")),
			"flex: 1",
			"min-height: 0",
			"padding: 0",
		),
		on(toolbar,
			"border-bottom: 1px solid var(--window-edge)",
		),
		on(footer,
			"border-top: 1px solid var(--window-edge)",
		),
		typed(selector.Class("kit-nav-pair"),
			style.Gap(style.Px(2)),
		),
		on(selector.Class("kit-button").Class("kit-nav"),
			"min-width: 28px",
			"padding: 0 8px",
		),
		typed(selector.Class("kit-file-search"),
			style.Width(style.Px(200)),
		),
		// One control height across the toolbar and the footer, the text at the old ember/ui's dialog
		// size, labels centred.
		on(navButton,
			"height: 30px",
			"box-sizing: border-box",
			"font-size: 16px",
		).also(
			toolbar.Child(selector.Class("kit-path-pop-up")),
			toolbar.Child(selector.Class("kit-view-toggle")),
			toolbar.Child(selector.Class("kit-search-field")),
			footer.Child(selector.Class("kit-pop-up")),
			footer.Child(selector.Class("kit-button")),
			footer.Child(selector.Class("kit-text-input")),
		),
		typed(navButton,
			style.Display(style.DisplayInlineFlex),
			style.AlignItems(style.AlignCenter),
			style.JustifyContent(style.AlignCenter),
		).also(footer.Child(selector.Class("kit-button"))),
	}
}

// fileDialogPanesLook draws the places, the list and its note.
func fileDialogPanesLook() []rule {
	main := selector.Class("kit-file-main")
	pane := selector.Class("kit-file-pane")
	list := selector.Class("kit-file-list")

	return []rule{
		on(main,
			"flex: 1",
			"min-height: 0",
			"gap: 0",
		),
		on(main.Child(selector.Class("kit-sidebar")),
			"width: 176px",
			"flex: none",
			"font-size: 16px",
		),
		on(main.Child(selector.Class("kit-divider")),
			"flex: none",
			"width: 1px",
			"align-self: stretch",
			"background-color: var(--window-edge)",
		),
		on(pane,
			"flex: 1",
			"min-width: 0",
			"min-height: 0",
			"padding: 12px",
			"gap: 8px",
		),
		on(pane.Child(list),
			"flex: 1",
			"min-height: 0",
		),
		typed(pane.Child(selector.Any().Attr(selector.Attr("hidden"))),
			style.Display(style.DisplayNone),
		),
		on(list.Class("kit-table"),
			"font-size: 16px",
		),
		typed(selector.Class("kit-file-name"),
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(6)),
		),
		on(selector.Class("kit-file-note"),
			"color: var(--muted-color)",
			"font-size: 13px",
			"text-align: center",
		),
	}
}

// fileDialogDetailsLook draws the details of the selection, and the two buttons.
func fileDialogDetailsLook() []rule {
	thumb := selector.Class("kit-file-thumb")

	return []rule{
		on(selector.Class("kit-file-info"),
			"display: flex",
			"align-items: center",
			"gap: 14px",
			"padding: 10px",
			"min-height: 56px",
			"border: 1px solid var(--window-edge)",
			"border-radius: 8px",
			"background-color: rgba(0, 0, 0, 0.18)",
		),
		on(thumb,
			"flex: none",
			"display: flex",
			"align-items: center",
			"justify-content: center",
			"width: 56px",
			"height: 56px",
			"border-radius: 6px",
			"background-color: rgba(255, 255, 255, 0.04)",
			"font-size: 32px",
		),
		typed(thumb.Child(selector.Class("kit-image")),
			style.Width(style.Px(48)),
			style.Height(style.Px(48)),
		),
		on(selector.Class("kit-file-texts"),
			"display: flex",
			"flex-direction: column",
			"gap: 3px",
			"min-width: 0",
		),
		on(selector.Class("kit-file-title"),
			"font-weight: bold",
			"font-size: 17px",
		),
		on(selector.Class("kit-file-details"),
			"color: var(--muted-color)",
			"font-size: 15px",
		),
		on(selector.Class("kit-file-path"),
			"color: var(--muted-color)",
			"font-size: 14px",
			"white-space: nowrap",
			"overflow: hidden",
			"text-overflow: ellipsis",
		),
		on(selector.Class("kit-file-hint"),
			"color: var(--muted-color)",
			"font-size: 13px",
		),
		on(selector.Class("kit-file-cancel"),
			"min-width: 96px",
		).also(selector.Class("kit-file-ok")),
	}
}

// fileDialogGlyphsLook draws the pictures of a file and of the two views, and the fields.
func fileDialogGlyphsLook() []rule {
	glyph := selector.Class("kit-file-glyph")
	line := glyph.Child(selector.Tag("span"))
	viewGlyph := selector.Class("kit-view-glyph")

	return []rule{
		on(glyph,
			"position: relative",
			"flex: none",
			"width: 0.8em",
			"height: 1em",
			"border: 1.5px solid #8fa8d8",
			"border-radius: 2px",
		),
		on(line,
			"position: absolute",
			"left: 20%",
			"right: 20%",
			"height: 1.5px",
			"background-color: #8fa8d8",
		),
		on(line.FirstChild(),
			"top: 35%",
		),
		on(line.LastChild(),
			"top: 60%",
		),
		typed(viewGlyph,
			style.Display(style.DisplayGrid),
			style.Width(style.Px(14)),
			style.Height(style.Px(12)),
			style.Gap(style.Px(2)),
		),
		on(selector.Class("kit-view-glyph-list"),
			"grid-template-rows: repeat(3, 1fr)",
		),
		on(selector.Class("kit-view-glyph-grid"),
			"grid-template-columns: repeat(2, 1fr)",
			"grid-template-rows: repeat(2, 1fr)",
		),
		typed(viewGlyph.Child(selector.Tag("span")),
			style.BackgroundColor(style.CurrentColor),
			style.BorderRadius(style.Px(1)),
		),
		on(selector.Class("kit-thumbnail-picture").Class("kit-glyph-picture"),
			"display: flex",
			"align-items: center",
			"justify-content: center",
			"font-size: 40px",
		),
		on(selector.Class("kit-file-label"),
			"color: var(--muted-color)",
			"font-size: 14px",
		),
		typed(selector.Class("kit-file-type"),
			style.Width(style.Px(220)),
		),
		typed(selector.Class("kit-file-name-field"),
			style.Width(style.Px(240)),
		),
		typed(selector.Class("kit-footer").Child(selector.Any().Attr(selector.Attr("hidden"))),
			style.Display(style.DisplayNone),
		),
	}
}

// fileDialogOwnWindowLook lines up the bars' text, then draws a dialog in a window of its own.
func fileDialogOwnWindowLook() []rule {
	dialog := selector.Class("kit-file-dialog")
	window := selector.Class("kit-window").Class("kit-file-dialog")
	own := window.Class("kit-own")
	toolbar := dialog.Child(selector.Class("kit-toolbar"))
	footer := dialog.Child(selector.Class("kit-footer"))

	return []rule{
		// The footer's text shares one baseline, the short Show label's included; the search field's
		// text sits on the toolbar's.
		typed(footer,
			style.AlignItems(style.AlignBaseline),
		),
		typed(toolbar.Child(selector.Class("kit-search-field")),
			style.PaddingTop(style.Px(1)),
		),
		// In a window of its own the dialog fills it, the OS window's frame and lights standing for
		// its own.
		on(own,
			"inset: 0",
			"width: auto",
			"height: auto",
			"max-width: none",
			"max-height: none",
			"margin: 0",
			"border: none",
			"border-radius: 0",
			"box-shadow: none",
		),
		typed(own.Descendant(selector.Class("kit-window-lights")),
			style.Display(style.DisplayNone),
		),
		typed(own.Child(selector.Class("kit-toolbar")),
			style.BorderRadius(style.Px(0)),
		),
	}
}
