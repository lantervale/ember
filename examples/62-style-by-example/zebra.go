package main

import (
	"fmt"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// zebra shades every other row of a list, whatever the number of rows.
func zebra() look {
	row := style.Rule(
		selector.Class("row"),
		style.Padding(style.Px(10)),
	)

	even := style.Rule(
		selector.Class("row").NthChild(2, 0),
		style.BackgroundColor(style.Hex("#2a2f3a")),
	)

	rows := html.Div(ui.ID("rows"))
	for n := 1; n <= 8; n++ {
		rows.Append(html.Div(ui.Class("row"), ui.Text(fmt.Sprintf("Row %d", n))))
	}

	return look{
		sheet: style.Sheet("zebra", row, even),
		nodes: []*ui.Node{rows},
	}
}
