package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The style of tabs: a centred segmented bar, 16px above the page, the chosen tab filled
// with a tint rather than ringed.
//
//nolint:gochecknoglobals // made once, shared by every bar of tabs
var (
	tabsStyle = style.New(
		style.FlexDirection(style.FlexColumn),
		style.Gap(style.Px(16)),
	)

	tabBarRowStyle = style.New(
		style.JustifyContent(style.AlignCenter),
	)

	tabStyle = style.New(
		choiceItemStyle,
		style.PaddingXY(style.Px(10), style.Px(4)),
		style.When(
			style.Attribute("aria-selected", "true"),
			style.BackgroundColor(style.Var(SelectedColor)),
			style.Color(style.Var(LightTextColor)),
		),
	)
)

// tabsLook lays the tabs over their page, and draws a choice as a file dialog's switch
// between a list and a grid, the chosen cell a grey tint. A program asks for that one by its
// class, which a style cannot; its rules weigh nothing.
func tabsLook() []rule {
	toggle := selector.Class("kit-choice").Class("kit-view-toggle")
	item := selector.Class("kit-choice-item")
	chosen := item.Attr(selector.Attr("aria-checked").Equals("true"))
	either := selector.Any()

	return []rule{
		typed(shownOf("kit-tabs"),
			style.Display(style.DisplayFlex),
		).also(
			shownOf("kit-tab-bar-row"),
		),
		typed(either.Where(toggle.Child(item)),
			style.PaddingXY(style.Px(8), style.Px(4)),
		),
		typed(either.Where(toggle.Child(chosen)),
			style.BackgroundColor(style.Var(ButtonSelectedColor)),
			style.BorderColor(style.Transparent),
			style.Color(style.Var(LightTextColor)),
		),
	}
}
