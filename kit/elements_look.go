package kit

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// elementsLook is what the kit's own elements are before their classes say more. It
// weighs nothing, so any rule of a program wins over it. A hidden one is left alone: the
// rule that hides it is of the default look, under every rule of the kit.
func elementsLook() []rule {
	return slices.Concat(
		plainElementsLook(),
		controlElementsLook(),
		tableElementsLook(),
	)
}

// pressStyle is what a kit-press is before the style of its control, which builds on it. The
// theme says how it is laid out: a style cannot ask whether an element is hidden.
//
//nolint:gochecknoglobals // made once, shared by every kit-press
var pressStyle = style.New(
	style.TextIndent(style.Px(0)),
	style.BoxSizing(style.BorderBox),
	style.AlignContent(style.AlignCenter),
	style.TextAlign(style.TextAlignCenter),
	style.Cursor(style.CursorDefault),
)

// tickStyle is what a kit-tick is before the style of its control, which builds on it.
//
//nolint:gochecknoglobals // made once, shared by every kit-tick
var tickStyle = style.New(
	style.Appearance(style.AppearanceAuto),
	style.Cursor(style.CursorDefault),
)

// plainElementsLook lays out what holds others, and what is pressed.
func plainElementsLook() []rule {
	return []rule{
		typed(shown(boxName),
			style.Display(style.DisplayBlock),
		).also(
			shown(foldName),
			shown(foldBarName),
			shown(offerName),
			shown(dialogName),
		),
		typed(shown(pressName),
			style.Display(style.DisplayInlineBlock),
		).also(
			shown(lineName),
			shown(areaName),
			shown(checkName),
			shown(choiceName),
		),
		typed(named(lineName),
			style.TextIndent(style.Px(0)),
		).also(
			named(areaName),
			named(choiceName),
		),
	}
}

// controlElementsLook is what a control starts from: a field its text cursor on one line,
// a tick its mark, a dialog its place over the page, hidden while it is closed.
func controlElementsLook() []rule {
	open := selector.Any().Attr(selector.Attr("open"))

	return []rule{
		typed(named(lineName),
			style.AlignContent(style.AlignCenter),
			style.Overflow(style.OverflowClip),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
			style.Cursor(style.CursorText),
		),
		typed(named(areaName),
			style.Overflow(style.OverflowAuto),
			style.WhiteSpace(style.WhiteSpacePreWrap),
			style.Cursor(style.CursorText),
		),
		typed(named(choiceName),
			style.BackgroundRepeat(style.NoRepeat),
			style.AlignContent(style.AlignCenter),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
			style.Cursor(style.CursorDefault),
		),
		typed(named(dialogName),
			style.Position(style.PositionAbsolute),
			style.Left(style.Px(0)),
			style.Right(style.Px(0)),
			style.Margin(style.Auto),
			style.Width(style.FitContent),
			style.Height(style.FitContent),
		),
		typed(named(dialogName).Modal(),
			style.Position(style.PositionFixed),
			style.Top(style.Px(0)),
			style.Bottom(style.Px(0)),
			style.MaxWidth(style.Percent(100)),
			style.MaxHeight(style.Percent(100)),
			style.Overflow(style.OverflowAuto),
		),
		typed(named(dialogName).Backdrop(),
			style.BackgroundColor(style.RGBA(0, 0, 0, 0.1)),
		),
		typed(selector.Any().Where(selector.Tag(dialogName).Not(open)),
			style.Display(style.DisplayNone),
		),
	}
}

// tableElementsLook lays the parts of a table out in rows and columns.
func tableElementsLook() []rule {
	return []rule{
		typed(shown(gridName),
			style.Display(style.DisplayTable),
		),
		typed(shown(titlesName),
			style.Display(style.DisplayTableHeaderGroup),
		),
		typed(shown(rowsName),
			style.Display(style.DisplayTableRowGroup),
		),
		typed(shown(rowName),
			style.Display(style.DisplayTableRow),
		),
		typed(shown(cellName),
			style.Display(style.DisplayTableCell),
		).also(shown(titleName)),
		typed(named(rowsName),
			style.VerticalAlign(style.VerticalMiddle),
		).also(named(titlesName)),
		typed(named(rowName),
			style.VerticalAlign(style.Inherit),
		).also(
			named(cellName),
			named(titleName),
		),
	}
}

// named is the elements called name.
func named(name string) selector.Selector {
	return selector.Any().Where(selector.Tag(name))
}

// shown is the elements called name that no hidden attribute hides.
func shown(name string) selector.Subject {
	hidden := selector.Any().Attr(selector.Attr("hidden"))

	return selector.Any().Where(selector.Tag(name).Not(hidden))
}
