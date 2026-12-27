package main

import (
	"embed"

	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

//go:embed frost.css wood.css wood.png fonts
var files embed.FS

// emberLook is a warm look written in Go: the kit's palette, its variables,
// set again for a dialog of class "ember", and a heavier frame.
func emberLook() style.Stylesheet {
	look := style.Rule(
		selector.Class("ember"),
		style.Set(kit.PanelColor, style.Hex("#2a1a12")),
		style.Set(kit.BorderColor, style.Hex("#b5652a")),
		style.Set(kit.ButtonColor, style.Hex("#4a2a18")),
		style.Set(kit.HoverColor, style.Hex("#6a3a20")),
		style.Set(kit.AccentColor, style.Hex("#ff9a3c")),
		style.Color(style.Hex("#f2e6c9")),
		style.FontSize(style.Px(17)),
		style.Padding(style.Px(20)),
		style.BorderWidth(style.Px(2)),
		style.BorderRadius(style.Px(4)),
	)

	return style.Sheet("ember", look)
}
