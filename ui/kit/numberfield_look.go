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
			style.Border(style.Px(1), style.BorderSolid, style.Var(borderColor)),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.RGBA(40, 33, 25, 0.95)),
			style.Color(style.Var(lightText)),
			style.Appearance(style.AppearanceTextfield),
		),
		typed(field.Placeholder(),
			style.Color(style.Var(mutedColor)),
		),
		typed(field.Hover(),
			style.BorderColor(style.Hex("#cdb58f")),
		),
		typed(field.Focus(),
			style.BorderColor(style.Var(accentColor)),
		),
		// A read-only field keeps a dimmed border and shows no caret; a disabled one is greyed as a
		// disabled button.
		typed(field.Attr(selector.Attr("readonly")),
			style.BorderColor(style.RGBA(173, 151, 115, 0.45)),
			style.CaretColor(style.Transparent),
		),
		typed(field.Disabled(),
			style.BorderColor(style.RGBA(173, 151, 115, 0.45)),
			style.BackgroundColor(style.Var(disabledColor)),
			style.Color(style.Var(mutedColor)),
		),
		typed(field.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(accentColor)),
			style.OutlineOffset(style.Px(0)),
		),
	}
}
