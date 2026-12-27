package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// glow lights a word from behind with a shadow that has no offset.
func glow() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	word := style.Rule(
		selector.Class("word"),
		style.FontSize(style.Px(44)),
		style.Color(style.Hex("#ffd98a")),
		style.TextShadow([]style.Shadow{
			{Blur: style.Px(8), Color: style.Hex("#ffb23c")},
			{Blur: style.Px(24), Color: style.Hex("#ff8a00")},
		}),
	)

	return look{
		sheet: style.Sheet("glow", page, word),
		nodes: []*ui.Node{html.Div(ui.Class("word"), ui.Text("Lantern"))},
	}
}
