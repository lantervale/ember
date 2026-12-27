package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// blur frosts what is behind a panel: the panel is half clear, and what shows
// through it is blurred.
func blur() look {
	scene := style.Rule(
		selector.Class("scene"),
		style.Position(style.PositionRelative),
		style.Height(style.Percent(100)),
		style.BackgroundImage(style.LinearGradient(
			style.ToBottomRight,
			style.Stop(style.Hex("#e0a040")),
			style.Stop(style.Hex("#3b6ea5")),
		)),
	)

	bubble := style.Rule(
		selector.Class("bubble"),
		style.Position(style.PositionAbsolute),
		style.Width(style.Px(90)),
		style.Height(style.Px(90)),
		style.BorderRadius(style.Percent(50)),
		style.BackgroundColor(style.Hex("#d9534f")),
	)

	first := style.Rule(
		selector.ID("first"),
		style.Left(style.Px(60)),
		style.Top(style.Px(40)),
	)

	second := style.Rule(
		selector.ID("second"),
		style.Left(style.Px(300)),
		style.Top(style.Px(150)),
		style.BackgroundColor(style.Hex("#ffffff")),
	)

	glass := style.Rule(
		selector.Class("glass"),
		style.Position(style.PositionAbsolute),
		style.Left(style.Px(80)),
		style.Top(style.Px(80)),
		style.Width(style.Px(320)),
		style.Height(style.Px(120)),
		style.Padding(style.Px(20)),
		style.BorderRadius(style.Px(16)),
		style.BackgroundColor(style.RGBA(255, 255, 255, 0.25)),
		style.BackdropFilter(style.Blur(style.Px(12))),
	)

	return look{
		sheet: style.Sheet("blur", scene, bubble, first, second, glass),
		nodes: []*ui.Node{
			html.Div(
				ui.Class("scene"),
				html.Div(ui.ID("first"), ui.Class("bubble")),
				html.Div(ui.ID("second"), ui.Class("bubble")),
				html.Div(ui.ID("glass"), ui.Class("glass"), kit.Label("Frosted glass")),
			),
		},
	}
}
