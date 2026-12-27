package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// accent is a colour the page names once; a rule can give it another value for
// the elements it picks and everything inside them.
var accent = style.Custom("accent", style.Hex("#3b6ea5")) //nolint:gochecknoglobals // named once for the program

// theme paints two panels from one variable, and the second sets it again.
func theme() look {
	page := style.Rule(
		selector.Tag("body"),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.JustifyContent(style.AlignCenter),
		style.Gap(style.Px(16)),
	)

	panel := style.Rule(
		selector.Class("panel"),
		style.Padding(style.Px(24)),
		style.BorderRadius(style.Px(10)),
		style.BackgroundColor(style.Var(accent)),
	)

	warm := style.Rule(
		selector.Class("warm"),
		style.Set(accent, style.Hex("#c0692b")),
	)

	return look{
		sheet: style.Sheet("theme", page, panel, warm),
		nodes: []*ui.Node{
			html.Div(ui.ID("first"), ui.Class("panel"), kit.Label("Cool")),
			html.Div(ui.ID("second"), ui.Class("panel"), ui.Class("warm"), kit.Label("Warm")),
		},
	}
}
