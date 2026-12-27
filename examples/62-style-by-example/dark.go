package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/media"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// dark follows the system's colour scheme: a light page, and the colours it
// takes while the system is dark. The window plays a dark system with -dark.
func dark() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
		style.BackgroundColor(style.Hex("#f4efe6")),
		style.Color(style.Hex("#2a2f3a")),
	)

	night := style.Rule(
		selector.Tag("body"),
		style.BackgroundColor(style.Hex("#1b2230")),
		style.Color(style.Hex("#f4efe6")),
	).When(media.Dark())

	return look{
		sheet: style.Sheet("dark", page, night),
		nodes: []*ui.Node{
			html.Div(ui.Text("Light by default, dark when the system is")),
		},
	}
}
