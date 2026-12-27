package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// badge is a short word in a pill, as long as the word and no longer.
func badge() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Padding(style.Px(24)),
	)

	pill := style.Rule(
		selector.Class("pill"),
		style.Display(style.DisplayInlineBlock),
		style.PaddingXY(style.Px(12), style.Px(4)),
		style.BorderRadius(style.Px(999)),
		style.BackgroundColor(style.Hex("#3b6ea5")),
		style.FontSize(style.Px(14)),
	)

	return look{
		sheet: style.Sheet("badge", page, pill),
		nodes: []*ui.Node{
			html.Div(
				kit.Label("Status "),
				html.Span(ui.Class("pill"), ui.Text("new")),
				kit.Label(" "),
				html.Span(ui.Class("pill"), ui.Text("in review")),
			),
		},
	}
}
