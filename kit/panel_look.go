package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The style of a panel, of its title bar, and of a card, a panel that is pressed.
//
//nolint:gochecknoglobals // made once, shared by every panel
var (
	panelStyle = style.New(
		style.BackgroundColor(style.Var(PanelColor)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
		style.BorderRadius(style.Px(6)),
	)

	panelTitleStyle = style.New(
		style.PaddingXY(style.Px(8), style.Px(4)),
		style.BorderRadius(style.Px(6)),
		style.BackgroundColor(style.Var(HoverColor)),
		style.Color(style.Var(AccentColor)),
	)

	// foldBarStyle is the title bar of a panel it folds.
	foldBarStyle = style.New(
		panelTitleStyle,
		style.Cursor(style.CursorPointer),
	)

	// foldArrowStyle is a border's corner in the title's colour, to the right while the panel
	// is folded and down while it is open.
	foldArrowStyle = style.New(
		style.Display(style.DisplayInlineBlock),
		style.Width(style.Px(0)),
		style.Height(style.Px(0)),
		style.BorderTop(style.Em(0.3334), style.BorderSolid, style.Transparent),
		style.BorderBottom(style.Em(0.3334), style.BorderSolid, style.Transparent),
		style.BorderLeft(style.Em(0.567), style.BorderSolid, style.CurrentColor),
		style.MarginRight(style.Em(0.3113)),
		style.MarginBottom(style.Em(0)),

		style.When(
			style.Parent(style.Parent(style.Attribute("open", ""))),
			style.BorderTop(style.Em(0.567), style.BorderSolid, style.CurrentColor),
			style.BorderRight(style.Em(0.3334), style.BorderSolid, style.Transparent),
			style.BorderBottom(style.BorderMedium, style.BorderNone, style.CurrentColor),
			style.BorderLeft(style.Em(0.3334), style.BorderSolid, style.Transparent),
			style.MarginRight(style.Em(0.2113)),
			style.MarginBottom(style.Em(0.09)),
		),
	)

	cardStyle = style.New(
		pressStyle,
		style.PaddingXY(style.Px(24), style.Px(20)),
		style.Border(style.Px(1), style.BorderSolid, style.Var(WindowEdgeColor)),
		style.BorderRadius(style.Px(12)),
		style.BackgroundColor(style.Var(WindowColor)),
		style.BoxShadow(style.Shadow{
			Blur:   style.Px(12),
			Spread: style.Px(4),
			Color:  style.RGBA(0, 0, 0, 0.4),
		}),
		style.Color(style.Var(LightTextColor)),
		style.TextAlign(style.TextAlignLeft),
		style.Cursor(style.CursorPointer),

		style.When(
			style.FocusShown,
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(0)),
		),
	)
)

// panelLook lays a panel out, and says the two looks a program gives one by a class, which a
// style cannot ask: Checked and the halo of kit-glow. A card has its own edge and halo, and
// neither changes it. These rules weigh nothing, so any rule of a program wins over them.
func panelLook() []rule {
	card := selector.Class("kit-card")
	panel := selector.Class("kit-panel").Not(card)
	either := selector.Any()

	return []rule{
		typed(shownOf("kit-panel"),
			style.Display(style.DisplayBlock),
		),
		typed(either.Where(panel.Class("kit-checked")),
			style.BackgroundColor(style.Var(HoverColor)),
			style.Border(style.Px(2), style.BorderSolid, style.Var(AccentColor)),
		),
		typed(either.Where(panel.Class("kit-glow")),
			style.BoxShadow(style.Shadow{
				Blur:   style.Px(12),
				Spread: style.Px(4),
				Color:  style.RGBA(0, 0, 0, 0.45),
			}),
		),
	}
}
