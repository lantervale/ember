package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// overlay pins a small badge to the corner of a box without moving anything
// else.
func overlay() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Padding(style.Px(40)),
	)

	holder := style.Rule(
		selector.Class("holder"),
		style.Position(style.PositionRelative),
		style.Width(style.Px(160)),
		style.Height(style.Px(100)),
		style.BackgroundColor(style.Hex("#2a2f3a")),
		style.BorderRadius(style.Px(8)),
	)

	dot := style.Rule(
		selector.Class("dot"),
		style.Position(style.PositionAbsolute),
		style.Top(style.Px(-8)),
		style.Right(style.Px(-8)),
		style.Width(style.Px(20)),
		style.Height(style.Px(20)),
		style.BorderRadius(style.Percent(50)),
		style.BackgroundColor(style.Hex("#d9534f")),
	)

	return look{
		sheet: style.Sheet("overlay", page, holder, dot),
		nodes: []*ui.Node{
			html.Div(
				ui.Class("holder"),
				html.Div(ui.ID("dot"), ui.Class("dot")),
			),
		},
	}
}
