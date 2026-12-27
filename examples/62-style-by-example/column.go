package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// column stacks things one under the other, in the middle of the window.
func column() look {
	stack := style.Rule(
		selector.Class("stack"),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
		style.Gap(style.Px(12)),
		style.Height(style.Percent(100)),
	)

	return look{
		sheet: style.Sheet("column", stack),
		nodes: []*ui.Node{
			html.Div(
				ui.Class("stack"),
				kit.Label("One"),
				kit.Label("Two, a little longer"),
				kit.Button("Three"),
			),
		},
	}
}
