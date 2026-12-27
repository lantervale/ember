package main

import (
	"math"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// pulse fades a dot in and out for ever, the way a "live" light does.
func pulse() look {
	fade := style.Keyframes(
		"fade",
		style.Frame(0, style.Opacity(1)),
		style.Frame(0.5, style.Opacity(0.25)),
		style.Frame(1, style.Opacity(1)),
	)

	page := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	dot := style.Rule(
		selector.Class("live"),
		style.Width(style.Px(40)),
		style.Height(style.Px(40)),
		style.BorderRadius(style.Percent(50)),
		style.BackgroundColor(style.Hex("#d9534f")),
		style.Animation(style.AnimationPart{
			Keyframes:  fade,
			Duration:   1.2,
			Iterations: float32(math.Inf(1)),
		}),
	)

	return look{
		sheet: style.Sheet("pulse", page, dot).WithKeyframes(fade),
		nodes: []*ui.Node{html.Div(ui.ID("live"), ui.Class("live"))},
	}
}
