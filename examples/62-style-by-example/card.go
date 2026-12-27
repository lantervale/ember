package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// card is a box that stands off the page: rounded, padded and shadowed.
func card() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	raised := style.Rule(
		selector.Class("card"),
		style.BackgroundColor(style.Hex("#2a2f3a")),
		style.BorderRadius(style.Px(12)),
		style.Padding(style.Px(20)),
		style.Width(style.Px(260)),
		style.BoxShadow(style.Shadow{
			Y:     style.Px(8),
			Blur:  style.Px(24),
			Color: style.RGBA(0, 0, 0, 0.5),
		}),
	)

	return look{
		sheet: style.Sheet("card", page, raised),
		nodes: []*ui.Node{
			html.Div(
				ui.Class("card"),
				kit.Column(
					kit.Gap(8),
					kit.Label("A card"),
					kit.Label("Rounded, padded, and lifted off the page by its shadow."),
				),
			),
		},
	}
}
