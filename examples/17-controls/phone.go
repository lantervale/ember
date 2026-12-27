package main

import (
	"github.com/lantervale/ember/ui/media"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// phone makes the settings the whole screen of a device without a mouse,
// clear of its notch and its home bar: nothing there drags a window by a
// title bar. The status line stays over them once a press raises them.
func phone() style.Stylesheet {
	onPhone := media.All(
		media.CoarsePointer(),
		media.Not(media.CanHover()),
	)
	settings := selector.ID("settings")

	screen := style.Rule(
		settings,
		style.Inset(style.Px(0)),
		style.Width(style.Auto),
		style.MaxWidth(style.NoLimit),
		style.Height(style.Auto),
		style.MaxHeight(style.NoLimit),
		style.PaddingTop(style.SafeTop()),
		style.PaddingRight(style.SafeRight()),
		style.PaddingBottom(style.SafeBottom()),
		style.PaddingLeft(style.SafeLeft()),
		style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
		style.BorderRadius(style.Px(0)),
		style.BoxShadow(style.NoShadow),
	)

	bar := style.Rule(
		settings.Descendant(selector.Class("kit-window-bar")),
		style.Display(style.DisplayNone),
	)

	status := style.Rule(
		selector.ID("status"),
		style.Left(besides(style.SafeLeft(), 20)),
		style.Bottom(besides(style.SafeBottom(), 12)),
		style.ZIndex(10),
	)

	return style.Sheet(
		"phone",
		screen.When(onPhone),
		bar.When(onPhone),
		status.When(onPhone),
	)
}

// besides is points more than what the phone covers.
func besides(covered *style.Late[style.Size], points float64) *style.Late[style.Size] {
	return style.Into(covered, func(size style.Size) style.Size {
		return style.Sum(size, style.Px(points))
	})
}
