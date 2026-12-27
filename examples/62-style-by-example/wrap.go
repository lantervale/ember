package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// wrap lets a row of tags run on to the next line when the window is too
// narrow for them.
func wrap() look {
	tags := style.Rule(
		selector.Class("tags"),
		style.Display(style.DisplayFlex),
		style.FlexWrap(style.FlexWraps),
		style.Gap(style.Px(8)),
		style.Padding(style.Px(16)),
	)

	tag := style.Rule(
		selector.Class("tag"),
		style.PaddingXY(style.Px(12), style.Px(6)),
		style.BorderRadius(style.Px(6)),
		style.BackgroundColor(style.Hex("#2a2f3a")),
	)

	all := html.Div(ui.Class("tags"))
	words := []string{"lantern", "island", "night", "boat", "road", "keeper", "dusk", "harbour", "salt", "rope"}
	for _, word := range words {
		all.Append(kit.Label(word, ui.Class("tag")))
	}

	return look{
		sheet: style.Sheet("wrap", tags, tag),
		nodes: []*ui.Node{all},
	}
}
