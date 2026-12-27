package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// truncate keeps a long line to one line and ends it with an ellipsis.
func truncate() look {
	row := style.Rule(
		selector.Class("row"),
		style.Width(style.Px(220)),
		style.Padding(style.Px(12)),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.Overflow(style.OverflowHidden),
		style.TextOverflow(style.TextOverflowEllipsis),
	)

	return look{
		sheet: style.Sheet("truncate", row),
		nodes: []*ui.Node{
			html.Div(
				ui.Class("row"),
				ui.Text("The lantern keeper walked the long road to the island at dusk"),
			),
			kit.Label("The same line, in a box that is not narrow:"),
			html.Div(ui.Text("The lantern keeper walked the long road to the island at dusk")),
		},
	}
}
