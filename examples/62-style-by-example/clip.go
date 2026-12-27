package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// clip cuts a picture to a circle, as an avatar is.
func clip() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	avatar := style.Rule(
		selector.Class("avatar"),
		style.Width(style.Px(160)),
		style.Height(style.Px(160)),
		style.BackgroundImage(style.LinearGradient(
			style.ToBottomRight,
			style.Stop(style.Hex("#e0a040")),
			style.Stop(style.Hex("#8a3b5e")),
		)),
		style.ClipPath(style.CircleShape(
			style.Px(70),
			style.FromStart(style.Px(80)),
			style.FromStart(style.Px(80)),
		)),
	)

	return look{
		sheet: style.Sheet("clip", page, avatar),
		nodes: []*ui.Node{html.Div(ui.ID("avatar"), ui.Class("avatar"))},
	}
}
