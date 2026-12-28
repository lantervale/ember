package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// numberFieldLook draws a narrow text input, without Chrome's spin buttons.
func numberFieldLook() []rule {
	field := selector.Class("kit-number-field")

	return []rule{
		typed(field,
			style.Width(style.Px(72)),
			style.MinWidth(style.Px(56)),
			style.PaddingXY(style.Px(7), style.Px(4)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.Var(FieldColor)),
			style.Color(style.Var(LightTextColor)),
			style.Appearance(style.AppearanceTextfield),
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
	}
}
