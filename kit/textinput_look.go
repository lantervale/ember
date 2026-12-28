package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func textInputLook() []rule {
	field := selector.Class("kit-text-input")
	search := field.Class("kit-search")
	searchField := selector.Class("kit-search-field")

	return []rule{
		typed(field,
			style.Width(style.Px(200)),
			style.MinWidth(style.Px(80)),
			style.PaddingXY(style.Px(7), style.Px(4)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.Var(FieldColor)),
			style.Color(style.Var(LightTextColor)),
			style.CaretColor(style.Var(AccentColor)),
		),
		typed(field.Placeholder(),
			style.Color(style.Var(MutedColor)),
		),
		typed(field.Hover(),
			style.BorderColor(style.Var(FieldHoverBorderColor)),
		),
		typed(field.Focus(),
			style.BorderColor(style.Var(AccentColor)),
		),
		// A read-only field keeps a dimmed border and shows no caret; a disabled one is greyed as a
		// disabled button.
		typed(field.Attr(selector.Attr("readonly")),
			style.BorderColor(style.Var(DisabledBorderColor)),
			style.CaretColor(style.Transparent),
		),
		typed(field.Disabled(),
			style.BorderColor(style.Var(DisabledBorderColor)),
			style.BackgroundColor(style.Var(DisabledColor)),
			style.Color(style.Var(MutedColor)),
		),
		typed(field.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(0)),
		),
		typed(search,
			style.PaddingLeft(style.Px(25)),
			style.BackgroundImage(style.Picture("images/magnifier.png")),
			style.BackgroundRepeat(style.NoRepeat),
			style.BackgroundPosition(style.FromStart(style.Px(6)), style.Centered),
		),
		// The search field's clear button: a muted disc with an × in the window colour, at the
		// field's right.
		typed(searchField,
			style.Position(style.PositionRelative),
			style.Display(style.DisplayInlineBlock),
		),
		typed(searchField.Child(search),
			style.PaddingRight(style.Px(25)),
		),
		typed(selector.Class("kit-search-clear"),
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
		),
	}
}
