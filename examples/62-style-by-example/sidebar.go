package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// sidebar is a fixed column beside a column that takes the rest.
func sidebar() look {
	layout := style.Rule(
		selector.Class("layout"),
		style.Display(style.DisplayGrid),
		style.GridTemplateColumns(style.Tracks(style.TrackOf(style.Px(140)), style.Fr(1))),
		style.Height(style.Percent(100)),
	)

	side := style.Rule(
		selector.Class("side"),
		style.BackgroundColor(style.Hex("#2a2f3a")),
		style.Padding(style.Px(16)),
	)

	main := style.Rule(
		selector.Class("main"),
		style.Padding(style.Px(16)),
	)

	return look{
		sheet: style.Sheet("sidebar", layout, side, main),
		nodes: []*ui.Node{
			html.Div(
				ui.Class("layout"),
				html.Div(ui.ID("side"), ui.Class("side"), kit.Label("Sidebar")),
				html.Div(ui.ID("main"), ui.Class("main"), kit.Label("The page takes the rest")),
			),
		},
	}
}
