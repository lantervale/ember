package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// gradientText fills the letters of a title with a gradient: the gradient is
// the background, cut to the text, and the text itself is clear.
func gradientText() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	title := style.Rule(
		selector.Class("title"),
		style.FontSize(style.Px(48)),
		style.FontWeight(style.Weight(700)),
		style.BackgroundImage(style.LinearGradient(
			style.ToRight,
			style.Stop(style.Hex("#e0a040")),
			style.Stop(style.Hex("#d9534f")),
		)),
		style.BackgroundClip(style.BackgroundText),
		style.TextFillColor(style.Transparent),
	)

	return look{
		sheet: style.Sheet("gradient-text", page, title),
		nodes: []*ui.Node{html.Div(ui.Class("title"), ui.Text("Lantervale"))},
	}
}
