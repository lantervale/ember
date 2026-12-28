package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The styles of the text fields: what they all look like, and what each adds.
//
//nolint:gochecknoglobals // made once, shared by every field
var (
	fieldStyle = style.New(
		style.TextIndent(style.Px(0)),
		style.Cursor(style.CursorText),
		style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
		style.BorderRadius(style.Px(4)),
		style.BackgroundColor(style.Var(FieldColor)),
		style.Color(style.Var(LightTextColor)),
		style.Placeholder(
			style.Color(style.Var(MutedColor)),
		),

		style.When(
			style.Hovered,
			style.BorderColor(style.Var(FieldHoverBorderColor)),
		),
		style.When(
			style.Focused,
			style.BorderColor(style.Var(AccentColor)),
		),
		// A read-only field keeps a dimmed border and shows no caret; a disabled one is greyed as a
		// disabled button.
		style.When(
			style.Attribute("readonly", ""),
			style.BorderColor(style.Var(DisabledBorderColor)),
			style.CaretColor(style.Transparent),
		),
		style.When(
			style.Disabled,
			style.BorderColor(style.Var(DisabledBorderColor)),
			style.BackgroundColor(style.Var(DisabledColor)),
			style.Color(style.Var(MutedColor)),
		),
		style.When(
			style.FocusShown,
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(0)),
		),
	)

	// lineStyle is that of a field of one line.
	lineStyle = style.New(
		fieldStyle,
		style.AlignContent(style.AlignCenter),
		style.Overflow(style.OverflowClip),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.PaddingXY(style.Px(7), style.Px(4)),
	)

	textInputStyle = style.New(
		style.CaretColor(style.Var(AccentColor)),
		lineStyle,
		style.Width(style.Px(200)),
		style.MinWidth(style.Px(80)),
	)

	searchStyle = style.New(
		style.PaddingLeft(style.Px(25)),
		style.BackgroundRepeat(style.NoRepeat),
		style.BackgroundPosition(style.FromStart(style.Px(6)), style.Centered),
	)

	searchFieldStyle = style.New(
		style.Position(style.PositionRelative),
	)

	// clearableStyle leaves the clear button its room in the search it lies over.
	clearableStyle = style.New(
		style.PaddingRight(style.Px(25)),
	)

	// searchClearStyle is a muted disc with an × in the window's colour, at the field's right.
	searchClearStyle = style.New(
		pressStyle,
		style.Position(style.PositionAbsolute),
		style.Right(style.Px(6)),
		style.Top(style.Percent(50)),
		style.MarginTop(style.Px(-7)),
		style.Width(style.Px(14)),
		style.Height(style.Px(14)),
		style.Padding(style.Px(0)),
		style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
		style.BorderRadius(style.Percent(50)),
		style.BackgroundColor(style.Var(MutedColor)),
		style.Color(style.Var(WindowColor)),
		style.FontSize(style.Px(13)),
		style.LineHeight(style.LineHeightOf(style.Px(14))),
		style.TextAlign(style.TextAlignCenter),
		style.TextShadow(style.NoShadow),
	)
)

// textInputLook is what a field's own style cannot say: the magnifier, a picture of the
// theme's files, and the layout, as a style cannot ask whether an element is hidden.
func textInputLook() []rule {
	return []rule{
		typed(selector.Any().Where(selector.Class("kit-search")),
			style.BackgroundImage(style.Picture("images/magnifier.png")),
		),
		typed(shownOf("kit-search-field"),
			style.Display(style.DisplayInlineBlock),
		),
	}
}
