package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // made once, shared by every label
var labelStyle = style.New(
	style.WhiteSpace(style.WhiteSpaceNoWrap),
)

// labelLook is what the looks of a label say, each a class a program gives (Wrap, Bold,
// Caps). They weigh nothing, so any rule of a program wins over them.
func labelLook() []rule {
	label := selector.Class("kit-label")
	wrap := label.Class("kit-wrap")
	truncate := label.Class("kit-truncate")
	center := label.Class("kit-center")
	right := label.Class("kit-right")
	hidden := selector.Any().Attr(selector.Attr("hidden"))
	either := selector.Any()

	return []rule{
		typed(either.Where(wrap.Not(hidden)),
			style.Display(style.DisplayBlock),
		).also(
			either.Where(truncate.Not(hidden)),
			either.Where(center.Not(hidden)),
			either.Where(right.Not(hidden)),
		),
		typed(either.Where(wrap),
			style.WhiteSpace(style.WhiteSpaceNormal),
			style.OverflowWrap(style.OverflowWrapAnywhere),
		),
		typed(either.Where(truncate),
			style.MinWidth(style.Px(0)),
			style.Overflow(style.OverflowHidden),
			style.TextOverflow(style.TextEllipsis),
		),
		typed(either.Where(center),
			style.TextAlign(style.TextAlignCenter),
		),
		typed(either.Where(right),
			style.TextAlign(style.TextAlignRight),
		),

		typed(either.Where(selector.Class("kit-bold")),
			style.FontWeight(style.WeightBold),
		),
		typed(either.Where(selector.Class("kit-italic")),
			style.FontStyle(style.FontStyleItalic),
		),

		typed(either.Where(selector.Class("kit-caps")),
			style.FontSize(style.Px(11)),
			style.Color(style.Var(MutedColor)),
			style.TextTransform(style.TextTransformUppercase),
		),
		typed(either.Where(selector.Class("kit-form-label")),
			style.FontSize(style.Px(13)),
			style.Color(style.Var(MutedColor)),
		),
		typed(either.Where(selector.Class("kit-alert-title")),
			style.FontSize(style.Px(16)),
			style.FontWeight(style.WeightBold),
			style.Color(style.Var(LightTextColor)),
		),
		typed(either.Where(selector.Class("kit-alert-message")),
			style.FontSize(style.Px(13)),
			style.Color(style.Var(MutedColor)),
		),
	}
}
