package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// ratio keeps a box to the shape of a picture whatever its width is.
func ratio() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Padding(style.Px(24)),
	)

	thumb := style.Rule(
		selector.Class("thumb"),
		style.Width(style.Px(320)),
		style.AspectRatio(style.RatioOf(16, 9)),
		style.BorderRadius(style.Px(8)),
		style.BackgroundImage(style.LinearGradient(
			style.ToRight,
			style.Stop(style.Hex("#3b6ea5")),
			style.Stop(style.Hex("#e0a040")),
		)),
	)

	return look{
		sheet: style.Sheet("ratio", page, thumb),
		nodes: []*ui.Node{html.Div(ui.ID("thumb"), ui.Class("thumb"))},
	}
}
