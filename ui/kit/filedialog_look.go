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
		typed(dialog.Child(selector.Class("kit-body")),
			style.Flex(1, 1, style.Percent(0)),
			style.MinHeight(style.Px(0)),
			style.Padding(style.Px(0)),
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
		typed(selector.Class("kit-button").Class("kit-nav"),
			style.MinWidth(style.Px(28)),
			style.PaddingXY(style.Px(8), style.Px(0)),
		),
		typed(selector.Class("kit-file-search"),
			style.Width(style.Px(200)),
		),
		// One control height across the toolbar and the footer, the text at the old ember/ui's dialog
		// size, labels centred.
		typed(navButton,
			style.Height(style.Px(30)),
			style.BoxSizing(style.BorderBox),
			style.FontSize(style.Px(16)),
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
		typed(main,
			style.Flex(1, 1, style.Percent(0)),
			style.MinHeight(style.Px(0)),
			style.Gap(style.Px(0)),
		),
		typed(main.Child(selector.Class("kit-sidebar")),
			style.Width(style.Px(176)),
			style.Flex(0, 0, style.Auto),
			style.FontSize(style.Px(16)),
		),
		on(main.Child(selector.Class("kit-divider")),
			"flex: none",
			"width: 1px",
			"align-self: stretch",
			"background-color: var(--window-edge)",
		),
		typed(pane,
			style.Flex(1, 1, style.Percent(0)),
			style.MinWidth(style.Px(0)),
			style.MinHeight(style.Px(0)),
			style.Padding(style.Px(12)),
			style.Gap(style.Px(8)),
		),
		typed(pane.Child(list),
			style.Flex(1, 1, style.Percent(0)),
			style.MinHeight(style.Px(0)),
		),
		typed(pane.Child(selector.Any().Attr(selector.Attr("hidden"))),
			style.Display(style.DisplayNone),
		),
		typed(list.Class("kit-table"),
			style.FontSize(style.Px(16)),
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
		typed(thumb,
			style.Flex(0, 0, style.Auto),
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.JustifyContent(style.AlignCenter),
			style.Width(style.Px(56)),
			style.Height(style.Px(56)),
			style.BorderRadius(style.Px(6)),
			style.BackgroundColor(style.RGBA(255, 255, 255, 0.04)),
			style.FontSize(style.Px(32)),
		),
		typed(thumb.Child(selector.Class("kit-image")),
			style.Width(style.Px(48)),
			style.Height(style.Px(48)),
		),
		typed(selector.Class("kit-file-texts"),
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
			style.Gap(style.Px(3)),
			style.MinWidth(style.Px(0)),
		),
		typed(selector.Class("kit-file-title"),
			style.FontWeight(style.WeightBold),
			style.FontSize(style.Px(17)),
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
		typed(selector.Class("kit-file-cancel"),
			style.MinWidth(style.Px(96)),
		).also(selector.Class("kit-file-ok")),
	}
}

// fileDialogGlyphsLook draws the pictures of a file and of the two views, and the fields.
func fileDialogGlyphsLook() []rule {
	glyph := selector.Class("kit-file-glyph")
	line := glyph.Child(selector.Tag("span"))
	viewGlyph := selector.Class("kit-view-glyph")

	return []rule{
		typed(glyph,
			style.Position(style.PositionRelative),
			style.Flex(0, 0, style.Auto),
			style.Width(style.Em(0.8)),
			style.Height(style.Em(1)),
			style.Border(style.Px(1.5), style.BorderSolid, style.Hex("#8fa8d8")),
			style.BorderRadius(style.Px(2)),
		),
		typed(line,
			style.Position(style.PositionAbsolute),
			style.Left(style.Percent(20)),
			style.Right(style.Percent(20)),
			style.Height(style.Px(1.5)),
			style.BackgroundColor(style.Hex("#8fa8d8")),
		),
		typed(line.FirstChild(),
			style.Top(style.Percent(35)),
		),
		typed(line.LastChild(),
			style.Top(style.Percent(60)),
		),
		typed(viewGlyph,
			style.Display(style.DisplayGrid),
			style.Width(style.Px(14)),
			style.Height(style.Px(12)),
			style.Gap(style.Px(2)),
		),
		typed(selector.Class("kit-view-glyph-list"),
			style.GridTemplateRows(style.Repeat(3, style.Fr(1))),
		),
		typed(selector.Class("kit-view-glyph-grid"),
			style.GridTemplateColumns(style.Repeat(2, style.Fr(1))),
			style.GridTemplateRows(style.Repeat(2, style.Fr(1))),
		),
		typed(viewGlyph.Child(selector.Tag("span")),
			style.BackgroundColor(style.CurrentColor),
			style.BorderRadius(style.Px(1)),
		),
		typed(selector.Class("kit-thumbnail-picture").Class("kit-glyph-picture"),
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.JustifyContent(style.AlignCenter),
			style.FontSize(style.Px(40)),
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
		typed(own,
			style.Inset(style.Px(0)),
			style.Width(style.Auto),
			style.Height(style.Auto),
			style.MaxWidth(style.NoLimit),
			style.MaxHeight(style.NoLimit),
			style.Margin(style.Px(0)),
			style.Border(style.BorderMedium, style.BorderNone, style.CurrentColor),
			style.BorderRadius(style.Px(0)),
			style.BoxShadow(style.NoShadow),
		),
		typed(own.Descendant(selector.Class("kit-window-lights")),
			style.Display(style.DisplayNone),
		),
		typed(own.Child(selector.Class("kit-toolbar")),
			style.BorderRadius(style.Px(0)),
		),
	}
}
