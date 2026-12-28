package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The style of a shortcode field, and of its suggestions: a panel under the field, above it
// where there is no room below, as ui says by data-side.
//
//nolint:gochecknoglobals // made once, shared by every shortcode field
var (
	shortcodeFieldStyle = style.New(
		style.Position(style.PositionRelative),
	)

	suggestionsStyle = style.New(
		style.Position(style.PositionAbsolute),
		style.Top(style.Sum(style.Percent(100), style.Px(4))),
		style.Left(style.Px(0)),
		style.ZIndex(200),
		style.FlexDirection(style.FlexColumn),
		style.Width(style.Px(240)),
		style.Padding(style.Px(4)),
		style.BackgroundColor(style.Var(PanelColor)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
		style.BorderRadius(style.Px(6)),
		style.TextShadow(style.NoShadow),

		style.When(
			style.Attribute("data-side", "above"),
			style.Top(style.Auto),
			style.Bottom(style.Sum(style.Percent(100), style.Px(4))),
		),
	)
)

// shortcodesLook lays both out, and draws each suggestion, which ui makes: its emoji, then
// its :name: muted, the picked one hovered. These rules weigh nothing, so any rule of a
// program wins over them.
func shortcodesLook() []rule {
	either := selector.Any()
	suggestion := selector.Class("ember-suggestion")

	return []rule{
		typed(shownOf("kit-shortcode-field"),
			style.Display(style.DisplayInlineBlock),
		),
		typed(shownOf("kit-suggestions"),
			style.Display(style.DisplayFlex),
		),
		typed(either.Where(suggestion),
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(6)),
			style.Height(style.Sum(style.Em(1), style.Px(8))),
			style.PaddingXY(style.Px(6), style.Px(0)),
			style.BorderRadius(style.Px(4)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		typed(either.Where(suggestion.Attr(selector.Attr("aria-selected").Equals("true"))),
			style.BackgroundColor(style.Var(HoverColor)),
		).also(either.Where(suggestion.Hover())),
		typed(either.Where(selector.Class("ember-suggestion-emoji")),
			style.Color(style.Hex("#fff")),
		),
		typed(either.Where(selector.Class("ember-suggestion-name")),
			style.Color(style.Var(MutedColor)),
		),
	}
}
