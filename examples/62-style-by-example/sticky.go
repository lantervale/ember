package main

import (
	"fmt"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// sticky keeps a header at the top of a list while the list scrolls under it.
func sticky() look {
	list := style.Rule(
		selector.Class("list"),
		style.Height(style.Px(260)),
		style.Overflow(style.OverflowAuto),
	)

	header := style.Rule(
		selector.Class("header"),
		style.Position(style.PositionSticky),
		style.Top(style.Px(0)),
		style.BackgroundColor(style.Hex("#3b6ea5")),
		style.Padding(style.Px(10)),
	)

	title := html.Div(ui.ID("header"), ui.Class("header"), ui.Text("Chapter list"))
	rows := html.Div(ui.ID("list"), ui.Class("list"), title)
	for n := 1; n <= 30; n++ {
		rows.Append(html.Div(ui.Text(fmt.Sprintf("Chapter %d", n))))
	}

	return look{
		sheet: style.Sheet("sticky", list, header),
		nodes: []*ui.Node{rows},
	}
}
