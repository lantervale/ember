package kit

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// fileDialogLook draws the old ember/ui's FileDialog, as mockup A: a 900×580 modal window, its
// toolbar standing for the title bar; places down a darker side, a divider, the list over a
// note and the selection's details; the type, Cancel and Open at the bottom. The dialog is
// made of other parts, each of which has its own style: these rules say what is different of
// them here. They weigh nothing, so any rule of a program wins over them.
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
	either := selector.Any()
	dialog := selector.Class("kit-file-dialog")
	window := selector.Class("kit-window").Class("kit-file-dialog")
	toolbar := dialog.Child(selector.Class("kit-toolbar"))
	footer := dialog.Child(selector.Class("kit-footer"))
	hidden := selector.Any().Attr(selector.Attr("hidden"))
	navButton := toolbar.Child(selector.Class("kit-nav-pair")).Child(selector.Class("kit-button"))

	return []rule{
		typed(either.Where(window),
			style.Width(style.Sum(style.Percent(100), style.Px(-40))),
			style.Height(style.Sum(style.Percent(100), style.Px(-40))),
			style.MaxWidth(style.Px(900)),
			style.MaxHeight(style.Px(580)),
			style.FontSize(style.Px(16)),
		),
		typed(either.Where(dialog.Child(selector.Class("kit-body"))),
			style.Flex(1, 1, style.Percent(0)),
			style.MinHeight(style.Px(0)),
			style.Padding(style.Px(0)),
		),
		typed(either.Where(toolbar),
			style.BorderBottom(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		),
		typed(either.Where(footer),
			style.BorderTop(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		),
		typed(either.Where(selector.Class("kit-nav-pair")),
			style.Gap(style.Px(2)),
		),
		typed(either.Where(selector.Class("kit-button").Class("kit-nav")),
			style.MinWidth(style.Px(28)),
			style.PaddingXY(style.Px(8), style.Px(0)),
		),
		typed(either.Where(selector.Class("kit-file-search")),
			style.Width(style.Px(200)),
		),
		// One control height across the toolbar and the footer, the text at the old ember/ui's dialog
		// size, labels centred.
		typed(either.Where(navButton),
			style.Height(style.Px(30)),
			style.BoxSizing(style.BorderBox),
			style.FontSize(style.Px(16)),
		).also(
			either.Where(toolbar.Child(selector.Class("kit-path-pop-up"))),
			either.Where(toolbar.Child(selector.Class("kit-view-toggle"))),
			either.Where(toolbar.Child(selector.Class("kit-search-field"))),
			either.Where(footer.Child(selector.Class("kit-pop-up"))),
			either.Where(footer.Child(selector.Class("kit-button"))),
			either.Where(footer.Child(selector.Class("kit-text-input"))),
		),
		typed(either.Where(navButton),
			style.AlignItems(style.AlignCenter),
			style.JustifyContent(style.AlignCenter),
		).also(either.Where(footer.Child(selector.Class("kit-button")))),
		typed(either.Where(navButton.Not(hidden)),
			style.Display(style.DisplayInlineFlex),
		).also(either.Where(footer.Child(selector.Class("kit-button")).Not(hidden))),
	}
}

// fileDialogPanesLook draws the places, the list and its note.
func fileDialogPanesLook() []rule {
	either := selector.Any()
	main := selector.Class("kit-file-main")
	pane := selector.Class("kit-file-pane")
	list := selector.Class("kit-file-list")

	return []rule{
		typed(either.Where(main),
			style.Flex(1, 1, style.Percent(0)),
			style.MinHeight(style.Px(0)),
			style.Gap(style.Px(0)),
		),
		typed(either.Where(main.Child(selector.Class("kit-sidebar"))),
			style.Width(style.Px(176)),
			style.Flex(0, 0, style.Auto),
			style.FontSize(style.Px(16)),
		),
		typed(either.Where(main.Child(selector.Class("kit-divider"))),
			style.Flex(0, 0, style.Auto),
			style.Width(style.Px(1)),
			style.AlignSelf(style.AlignStretch),
			style.BackgroundColor(style.Var(WindowEdgeColor)),
		),
		typed(either.Where(pane),
			style.Flex(1, 1, style.Percent(0)),
			style.MinWidth(style.Px(0)),
			style.MinHeight(style.Px(0)),
			style.Padding(style.Px(12)),
			style.Gap(style.Px(8)),
		),
		typed(either.Where(pane.Child(list)),
			style.Flex(1, 1, style.Percent(0)),
			style.MinHeight(style.Px(0)),
		),
		typed(either.Where(list.Class("kit-table")),
			style.FontSize(style.Px(16)),
		),
		typed(either.Where(selector.Class("kit-file-name")),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(6)),
		),
		typed(shownOf("kit-file-name"),
			style.Display(style.DisplayFlex),
		),
		typed(either.Where(selector.Class("kit-file-note")),
			style.Color(style.Var(MutedColor)),
			style.FontSize(style.Px(13)),
			style.TextAlign(style.TextAlignCenter),
		),
	}
}

// fileDialogDetailsLook draws the details of the selection, and the two buttons.
func fileDialogDetailsLook() []rule {
	either := selector.Any()
	thumb := selector.Class("kit-file-thumb")

	return []rule{
		typed(either.Where(selector.Class("kit-file-info")),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(14)),
			style.Padding(style.Px(10)),
			style.MinHeight(style.Px(56)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
			style.BorderRadius(style.Px(8)),
			style.BackgroundColor(style.RGBA(0, 0, 0, 0.18)),
		),
		typed(shownOf("kit-file-info"),
			style.Display(style.DisplayFlex),
		),
		typed(either.Where(thumb),
			style.Flex(0, 0, style.Auto),
			style.AlignItems(style.AlignCenter),
			style.JustifyContent(style.AlignCenter),
			style.Width(style.Px(56)),
			style.Height(style.Px(56)),
			style.BorderRadius(style.Px(6)),
			style.BackgroundColor(style.RGBA(255, 255, 255, 0.04)),
			style.FontSize(style.Px(32)),
		),
		typed(shownOf("kit-file-thumb"),
			style.Display(style.DisplayFlex),
		),
		typed(either.Where(thumb.Child(selector.Class("kit-image"))),
			style.Width(style.Px(48)),
			style.Height(style.Px(48)),
		),
		typed(either.Where(selector.Class("kit-file-texts")),
			style.FlexDirection(style.FlexColumn),
			style.Gap(style.Px(3)),
			style.MinWidth(style.Px(0)),
		),
		typed(shownOf("kit-file-texts"),
			style.Display(style.DisplayFlex),
		),
		typed(either.Where(selector.Class("kit-file-title")),
			style.FontWeight(style.WeightBold),
			style.FontSize(style.Px(17)),
		),
		typed(either.Where(selector.Class("kit-file-details")),
			style.Color(style.Var(MutedColor)),
			style.FontSize(style.Px(15)),
		),
		typed(either.Where(selector.Class("kit-file-path")),
			style.Color(style.Var(MutedColor)),
			style.FontSize(style.Px(14)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
			style.Overflow(style.OverflowHidden),
			style.TextOverflow(style.TextEllipsis),
		),
		typed(either.Where(selector.Class("kit-file-hint")),
			style.Color(style.Var(MutedColor)),
			style.FontSize(style.Px(13)),
		),
		typed(either.Where(selector.Class("kit-file-cancel")),
			style.MinWidth(style.Px(96)),
		).also(either.Where(selector.Class("kit-file-ok"))),
	}
}

// fileDialogGlyphsLook draws the pictures of a file and of the two views, and the fields.
func fileDialogGlyphsLook() []rule {
	either := selector.Any()
	glyph := selector.Class("kit-file-glyph")
	line := glyph.Child(selector.Tag(textName))
	viewGlyph := selector.Class("kit-view-glyph")

	return []rule{
		typed(either.Where(glyph),
			style.Position(style.PositionRelative),
			style.Flex(0, 0, style.Auto),
			style.Width(style.Em(0.8)),
			style.Height(style.Em(1)),
			style.Border(style.Px(1.5), style.BorderSolid, style.Hex("#8fa8d8")),
			style.BorderRadius(style.Px(2)),
		),
		typed(either.Where(line),
			style.Position(style.PositionAbsolute),
			style.Left(style.Percent(20)),
			style.Right(style.Percent(20)),
			style.Height(style.Px(1.5)),
			style.BackgroundColor(style.Hex("#8fa8d8")),
		),
		typed(either.Where(line.FirstChild()),
			style.Top(style.Percent(35)),
		),
		typed(either.Where(line.LastChild()),
			style.Top(style.Percent(60)),
		),
		typed(either.Where(viewGlyph),
			style.Width(style.Px(14)),
			style.Height(style.Px(12)),
			style.Gap(style.Px(2)),
		),
		typed(shownOf("kit-view-glyph"),
			style.Display(style.DisplayGrid),
		),
		typed(either.Where(selector.Class("kit-view-glyph-list")),
			style.GridTemplateRows(style.Repeat(3, style.Fr(1))),
		),
		typed(either.Where(selector.Class("kit-view-glyph-grid")),
			style.GridTemplateColumns(style.Repeat(2, style.Fr(1))),
			style.GridTemplateRows(style.Repeat(2, style.Fr(1))),
		),
		typed(either.Where(viewGlyph.Child(selector.Tag(textName))),
			style.BackgroundColor(style.CurrentColor),
			style.BorderRadius(style.Px(1)),
		),
		typed(either.Where(selector.Class("kit-thumbnail-picture").Class("kit-glyph-picture")),
			style.AlignItems(style.AlignCenter),
			style.JustifyContent(style.AlignCenter),
			style.FontSize(style.Px(40)),
		),
		typed(shownOf("kit-glyph-picture"),
			style.Display(style.DisplayFlex),
		),
		typed(either.Where(selector.Class("kit-file-label")),
			style.Color(style.Var(MutedColor)),
			style.FontSize(style.Px(14)),
		),
		typed(either.Where(selector.Class("kit-file-type")),
			style.Width(style.Px(220)),
		),
		typed(either.Where(selector.Class("kit-file-name-field")),
			style.Width(style.Px(240)),
		),
	}
}

// fileDialogOwnWindowLook lines up the bars' text, then draws a dialog in a window of its own.
func fileDialogOwnWindowLook() []rule {
	either := selector.Any()
	dialog := selector.Class("kit-file-dialog")
	window := selector.Class("kit-window").Class("kit-file-dialog")
	own := window.Class("kit-own")
	toolbar := dialog.Child(selector.Class("kit-toolbar"))
	footer := dialog.Child(selector.Class("kit-footer"))

	return []rule{
		// The footer's text shares one baseline, the short Show label's included; the search field's
		// text sits on the toolbar's.
		typed(either.Where(footer),
			style.AlignItems(style.AlignBaseline),
		),
		typed(either.Where(toolbar.Child(selector.Class("kit-search-field"))),
			style.PaddingTop(style.Px(1)),
		),
		// In a window of its own the dialog fills it, the OS window's frame and lights standing for
		// its own.
		typed(either.Where(own),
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
		typed(either.Where(own.Descendant(selector.Class("kit-window-lights"))),
			style.Display(style.DisplayNone),
		),
		typed(either.Where(own.Child(selector.Class("kit-toolbar"))),
			style.BorderRadius(style.Px(0)),
		),
	}
}

// ownWindowBase is what the page round the dialog needs in a window of its own, under Base:
// every element in the page but its html and body is the kit's.
//
//nolint:gochecknoglobals // made once, shared by every dialog's window
var ownWindowBase = sync.OnceValue(func() style.Stylesheet {
	hidden := selector.Any().Attr(selector.Attr("hidden"))

	return style.Sheet("kit-own-window",
		style.Rule(selector.Tag("html"),
			style.Display(style.DisplayBlock),
		).Also(selector.Tag("body")),
		style.Rule(hidden,
			style.Display(style.DisplayNone),
		),
	)
})
