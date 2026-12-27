package main

import (
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// button answers the pointer and the keyboard: a colour while it is hovered, a
// ring while the keyboard has it. The second button has the focus from the start.
func button() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
	)

	resting := style.Rule(
		selector.Class("go"),
		style.BackgroundColor(style.Hex("#3b6ea5")),
		style.Color(style.Hex("#ffffff")),
		style.Padding(style.Px(12)),
		style.BorderRadius(style.Px(8)),
	)

	hovered := style.Rule(
		selector.Class("go").Hover(),
		style.BackgroundColor(style.Hex("#4f86c2")),
	)

	focused := style.Rule(
		selector.Class("go").FocusVisible(),
		style.Outline(style.Px(3), style.OutlineSolid, style.Hex("#ffcc66")),
		style.OutlineOffset(style.Px(3)),
	)

	return look{
		sheet: style.Sheet("button", page, resting, hovered, focused),
		nodes: []*ui.Node{
			kit.Row(
				kit.Gap(16),
				kit.Button("Hover me", ui.ID("hover"), ui.Class("go")),
				kit.Button("Focused", ui.ID("focus"), ui.Class("go"), ui.Attr("autofocus", "")),
			),
		},
	}
}
