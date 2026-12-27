package kit

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// windowLook draws a window-coloured box, radius 10, a soft dark glow, a darker title bar with
// traffic lights and a centred title.
func windowLook() []rule {
	return slices.Concat(
		windowBoxLook(),
		windowStatesLook(),
	)
}

// windowBoxLook draws the window, its title bar and its lights.
func windowBoxLook() []rule {
	window := selector.Class("kit-window")
	bar := selector.Class("kit-window-bar")
	title := selector.Class("kit-window-title")
	lights := selector.Class("kit-window-lights")
	light := selector.Class("kit-light")

	return []rule{
		// Centred in the game window until dragged; author rules outrank the user agent's, so a
		// closed one is hidden here too.
		typed(window,
			style.Position(style.PositionFixed),
			style.Inset(style.Px(0)),
			style.Margin(style.Auto),
			style.Width(style.MaxContent),
			style.Height(style.MaxContent),
			style.Padding(style.Px(0)),
			style.Display(style.DisplayFlex),
			style.FlexDirection(style.FlexColumn),
			style.BackgroundColor(style.Var(WindowColor)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
			style.BorderRadius(style.Px(10)),
			style.BoxShadow(style.Shadow{
				Blur:   style.Px(12),
				Spread: style.Px(4),
				Color:  style.RGBA(0, 0, 0, 0.45),
			}),
			style.Color(style.Var(LightTextColor)),
			style.TextShadow(style.NoShadow),
		),
		typed(window.Not(selector.Any().Attr(selector.Attr("open"))),
			style.Display(style.DisplayNone),
		),
		// Once dragged, left and top in its style place it.
		typed(window.Attr(selector.Attr("data-placed")),
			style.Inset(style.Auto),
			style.Margin(style.Px(0)),
		),
		typed(bar,
			style.Position(style.PositionRelative),
			style.Display(style.DisplayFlex),
			style.JustifyContent(style.AlignCenter),
			style.PaddingXY(style.Px(72), style.Px(10)),
			style.BackgroundColor(style.Var(WindowBarColor)),
			style.BorderTopLeftRadius(style.Px(9)),
			style.BorderTopRightRadius(style.Px(9)),
			style.BorderBottomRightRadius(style.Px(0)),
			style.BorderBottomLeftRadius(style.Px(0)),
		),
		typed(title,
			style.FontSize(style.Px(14)),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
			style.Overflow(style.OverflowHidden),
			style.TextOverflow(style.TextOverflowEllipsis),
		),
		typed(lights,
			style.Position(style.PositionAbsolute),
			style.Left(style.Px(8)),
			style.Top(style.Px(0)),
			style.Bottom(style.Px(0)),
			style.Display(style.DisplayFlex),
			style.AlignItems(style.AlignCenter),
			style.Gap(style.Px(8)),
		),
		typed(light,
			style.Width(style.Px(12)),
			style.Height(style.Px(12)),
			style.Padding(style.Px(0)),
			style.Border(style.BorderMedium, style.BorderNone, style.CurrentColor),
			style.BorderRadius(style.Percent(50)),
			style.Cursor(style.CursorPointer),
		),
		typed(light.Class("kit-close"),
			style.BackgroundColor(style.Hex("#ff5f57")),
		),
		typed(light.Class("kit-minimise"),
			style.BackgroundColor(style.Hex("#febc2e")),
		),
		typed(light.Class("kit-zoom"),
			style.BackgroundColor(style.Hex("#28c840")),
		),
	}
}

// windowStatesLook draws the compact, minimised, zoomed and unified windows.
func windowStatesLook() []rule {
	window := selector.Class("kit-window")
	compact := window.Class("kit-compact")
	unified := window.Class("kit-unified")
	minimised := window.Attr(selector.Attr("data-minimised")).Not(selector.Any().Attr(selector.Attr("data-zoomed")))
	zoomed := window.Attr(selector.Attr("data-zoomed"))
	bar := selector.Class("kit-window-bar")
	title := selector.Class("kit-window-title")
	lights := selector.Class("kit-window-lights")
	light := selector.Class("kit-light")

	return []rule{
		typed(compact.Child(bar),
			style.PaddingXY(style.Px(58), style.Px(6)),
		),
		typed(compact.Descendant(title),
			style.FontSize(style.Px(12)),
		),
		typed(compact.Descendant(lights),
			style.Left(style.Px(6)),
			style.Gap(style.Px(6)),
		),
		typed(compact.Descendant(light),
			style.Width(style.Px(10)),
			style.Height(style.Px(10)),
		),
		typed(minimised.Child(selector.Any().Not(bar)),
			style.Display(style.DisplayNone),
		),
		typed(minimised.Child(bar),
			style.BorderRadius(style.Px(9)),
		),
		typed(zoomed,
			style.Inset(style.Px(0)),
			style.Width(style.Auto),
			style.Height(style.Auto),
			style.Margin(style.Px(0)),
			style.BorderRadius(style.Px(0)),
		),
		typed(zoomed.Child(bar),
			style.BorderRadius(style.Px(0)),
		),
		typed(unified.Child(selector.Class("kit-toolbar")),
			style.PaddingXY(style.Px(12), style.Px(10)),
			style.BackgroundColor(style.Var(WindowBarColor)),
			style.BorderTopLeftRadius(style.Px(9)),
			style.BorderTopRightRadius(style.Px(9)),
			style.BorderBottomRightRadius(style.Px(0)),
			style.BorderBottomLeftRadius(style.Px(0)),
		),
		typed(unified.Descendant(lights),
			style.Position(style.PositionStatic),
			style.MarginRight(style.Px(16)),
		),
	}
}
