package main

import (
	"fmt"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// grid lays tiles out in as many columns as fit, and reflows them when the
// window changes size.
func grid() look {
	tiles := style.Rule(
		selector.Class("tiles"),
		style.Display(style.DisplayGrid),
		style.GridTemplateColumns(style.AutoFill(style.MinMax(style.Px(100), style.Fr(1)))),
		style.Gap(style.Px(12)),
		style.Padding(style.Px(12)),
	)

	tile := style.Rule(
		selector.Class("tile"),
		style.BackgroundColor(style.Hex("#2a2f3a")),
		style.BorderRadius(style.Px(8)),
		style.Padding(style.Px(16)),
		style.TextAlign(style.TextAlignCenter),
	)

	all := html.Div(ui.Class("tiles"))
	for n := 1; n <= 8; n++ {
		all.Append(kit.Label(fmt.Sprintf("Tile %d", n), ui.Class("tile")))
	}

	return look{
		sheet: style.Sheet("grid", tiles, tile),
		nodes: []*ui.Node{all},
	}
}
