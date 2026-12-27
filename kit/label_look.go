package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func labelLook() []rule {
	label := selector.Class("kit-label")

	return []rule{
		typed(label,
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		typed(label.Class("kit-wrap"),
			style.Display(style.DisplayBlock),
			style.WhiteSpace(style.WhiteSpaceNormal),
			style.OverflowWrap(style.OverflowWrapAnywhere),
		),
		typed(label.Class("kit-truncate"),
			style.Display(style.DisplayBlock),
			style.MinWidth(style.Px(0)),
			style.Overflow(style.OverflowHidden),
			style.TextOverflow(style.TextOverflowEllipsis),
		),
		typed(label.Class("kit-center"),
			style.Display(style.DisplayBlock),
			style.TextAlign(style.TextAlignCenter),
		),
		typed(label.Class("kit-right"),
			style.Display(style.DisplayBlock),
			style.TextAlign(style.TextAlignRight),
		),

		typed(selector.Class("kit-bold"),
			style.FontWeight(style.WeightBold),
		),
		typed(selector.Class("kit-italic"),
			style.FontStyle(style.FontStyleItalic),
		),

		typed(selector.Class("kit-caps"),
			style.FontSize(style.Px(11)),
			style.Color(style.Var(MutedColor)),
			style.TextTransform(style.TextTransformUppercase),
		),
		typed(selector.Class("kit-form-label"),
			style.FontSize(style.Px(13)),
			style.Color(style.Var(MutedColor)),
		),
		typed(selector.Class("kit-alert-title"),
			style.FontSize(style.Px(16)),
			style.FontWeight(style.WeightBold),
			style.Color(style.Var(LightTextColor)),
		),
		typed(selector.Class("kit-alert-message"),
			style.FontSize(style.Px(13)),
			style.Color(style.Var(MutedColor)),
		),
	}
}
