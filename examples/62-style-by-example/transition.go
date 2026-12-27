package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// transition moves a bar to its new width when the pointer comes over it,
// instead of jumping.
func transition() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	bar := style.Rule(
		selector.Class("bar"),
		style.Width(style.Px(120)),
		style.Height(style.Px(24)),
		style.BorderRadius(style.Px(12)),
		style.BackgroundColor(style.Hex("#3b6ea5")),
		style.Transition(style.TransitionPart{Property: "width", Duration: 0.4}),
	)

	wider := style.Rule(
		selector.Class("bar").Hover(),
		style.Width(style.Px(320)),
	)

	return look{
		sheet: style.Sheet("transition", page, bar, wider),
		nodes: []*ui.Node{html.Div(ui.ID("bar"), ui.Class("bar"))},
	}
}
