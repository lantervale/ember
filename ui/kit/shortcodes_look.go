package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// shortcodesLook draws the shortcode suggestions: a panel under the field, above it when there
// is no room below (data-side, set by ui), each emoji then its :name: muted, the picked one
// hovered.
func shortcodesLook() []rule {
	suggestions := selector.Class("kit-suggestions")
	suggestion := selector.Class("ember-suggestion")

	return []rule{
		typed(selector.Class("kit-shortcode-field"),
			style.Position(style.PositionRelative),
			style.Display(style.DisplayInlineBlock),
		),
		typed(suggestions,
			style.Position(style.PositionAbsolute),
			style.Top(style.Sum(style.Percent(100), style.Px(4))),
			style.Left(style.Px(0)),
			style.ZIndex(200),
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
			style.Width(style.Px(240)),
			style.Padding(style.Px(4)),
			style.BackgroundColor(style.Var(panelColor)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(borderColor)),
			style.BorderRadius(style.Px(6)),
			style.TextShadow(style.NoShadow),
		),
		typed(suggestions.Attr(selector.Attr("hidden")),
			style.Display(style.DisplayNone),
		),
		typed(suggestions.Attr(selector.Attr("data-side").Equals("above")),
			style.Top(style.Auto),
			style.Bottom(style.Sum(style.Percent(100), style.Px(4))),
		),
		typed(suggestion,
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(6)),
			style.Height(style.Sum(style.Em(1), style.Px(8))),
			style.PaddingXY(style.Px(6), style.Px(0)),
			style.BorderRadius(style.Px(4)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		typed(suggestion.Attr(selector.Attr("aria-selected").Equals("true")),
			style.BackgroundColor(style.Var(hoverColor)),
		).also(suggestion.Hover()),
		typed(selector.Class("ember-suggestion-emoji"),
			style.Color(style.Hex("#fff")),
		),
		typed(selector.Class("ember-suggestion-name"),
			style.Color(style.Var(mutedColor)),
		),
	}
}
