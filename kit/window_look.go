package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The style of a window: a window-coloured box, a soft dark glow, a darker title bar with
// traffic lights and a centred title.
//
//nolint:gochecknoglobals // made once, shared by every window
var (
	// windowStyle is centred in the game's window until it is dragged, then where its left and
	// top say, and fills the game's window while it is zoomed.
	windowStyle = style.New(
		style.Position(style.PositionFixed),
		style.Inset(style.Px(0)),
		style.Margin(style.Auto),
		style.Width(style.MaxContent),
		style.Height(style.MaxContent),
		style.Padding(style.Px(0)),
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

		style.When(
			style.Attribute("data-placed", ""),
			style.Inset(style.Auto),
			style.Margin(style.Px(0)),
		),
		style.When(
			style.Attribute("data-zoomed", ""),
			style.Inset(style.Px(0)),
			style.Width(style.Auto),
			style.Height(style.Auto),
			style.Margin(style.Px(0)),
			style.BorderRadius(style.Px(0)),
		),
	)

	windowBarStyle = style.New(
		style.Position(style.PositionRelative),
		style.JustifyContent(style.AlignCenter),
		style.PaddingXY(style.Px(72), style.Px(10)),
		style.BackgroundColor(style.Var(WindowBarColor)),
		style.BorderTopLeftRadius(style.Px(9)),
		style.BorderTopRightRadius(style.Px(9)),
		style.BorderBottomRightRadius(style.Px(0)),
		style.BorderBottomLeftRadius(style.Px(0)),

		style.When(
			style.Parent(style.Attribute("data-minimised", "")),
			style.BorderRadius(style.Px(9)),
		),
		style.When(
			style.Parent(style.Attribute("data-zoomed", "")),
			style.BorderRadius(style.Px(0)),
		),
	)

	windowTitleStyle = style.New(
		style.FontSize(style.Px(14)),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.Overflow(style.OverflowHidden),
		style.TextOverflow(style.TextEllipsis),
	)

	windowLightsStyle = style.New(
		style.Position(style.PositionAbsolute),
		style.Left(style.Px(8)),
		style.Top(style.Px(0)),
		style.Bottom(style.Px(0)),
		style.Display(style.DisplayFlex),
		style.AlignItems(style.AlignCenter),
		style.Gap(style.Px(8)),
	)

	lightStyle = style.New(
		pressStyle,
		style.Width(style.Px(12)),
		style.Height(style.Px(12)),
		style.Padding(style.Px(0)),
		style.Border(style.BorderMedium, style.BorderNone, style.CurrentColor),
		style.BorderRadius(style.Percent(50)),
		style.Cursor(style.CursorPointer),
	)

	closeLightStyle = style.New(
		lightStyle,
		style.BackgroundColor(style.Hex("#ff5f57")),
	)

	minimiseLightStyle = style.New(
		lightStyle,
		style.BackgroundColor(style.Hex("#febc2e")),
	)

	zoomLightStyle = style.New(
		lightStyle,
		style.BackgroundColor(style.Hex("#28c840")),
	)
)

// windowLook lays a window out, and says what Compact and UnifiedToolbar, each a class,
// change in its parts, which a style cannot ask. These rules weigh nothing, so any rule of a
// program wins over them, but for the one that folds a window: whatever a program gives a
// toolbar, a minimised window shows its bar alone.
func windowLook() []rule {
	window := selector.Class("kit-window")
	compact := window.Class("kit-compact")
	unified := window.Class("kit-unified")
	minimised := window.Attr(selector.Attr("data-minimised")).Not(selector.Any().Attr(selector.Attr("data-zoomed")))
	bar := selector.Class("kit-window-bar")
	lights := selector.Class("kit-window-lights")
	either := selector.Any()

	return []rule{
		typed(shownOf("kit-window"),
			style.Display(style.DisplayFlex),
		).also(shownOf("kit-window-bar")),
		typed(either.Where(window.Modal()),
			style.MaxWidth(style.Percent(100)),
		),

		typed(either.Where(compact.Child(bar)),
			style.PaddingXY(style.Px(58), style.Px(6)),
		),
		typed(either.Where(compact.Descendant(selector.Class("kit-window-title"))),
			style.FontSize(style.Px(12)),
		),
		typed(either.Where(compact.Descendant(lights)),
			style.Left(style.Px(6)),
			style.Gap(style.Px(6)),
		),
		typed(either.Where(compact.Descendant(selector.Class("kit-light"))),
			style.Width(style.Px(10)),
			style.Height(style.Px(10)),
		),

		typed(either.Where(unified.Child(selector.Class("kit-toolbar"))),
			style.PaddingXY(style.Px(12), style.Px(10)),
			style.BackgroundColor(style.Var(WindowBarColor)),
			style.BorderTopLeftRadius(style.Px(9)),
			style.BorderTopRightRadius(style.Px(9)),
			style.BorderBottomRightRadius(style.Px(0)),
			style.BorderBottomLeftRadius(style.Px(0)),
		),
		typed(either.Where(unified.Descendant(lights)),
			style.Position(style.PositionStatic),
			style.MarginRight(style.Px(16)),
		),

		typed(minimised.Child(selector.Any().Not(bar)),
			style.Display(style.DisplayNone),
		),
	}
}
