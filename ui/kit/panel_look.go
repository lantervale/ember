package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func panelLook() []rule {
	panel := selector.Class("kit-panel")
	card := panel.Class("kit-card")
	arrow := selector.Class("kit-fold-arrow")

	return []rule{
		typed(panel,
			style.Display(style.DisplayBlock),
			style.BackgroundColor(style.Var(PanelColor)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(6)),
		),
		typed(selector.Class("kit-panel-title"),
			style.Display(style.DisplayBlock),
			style.PaddingXY(style.Px(8), style.Px(4)),
			style.BorderRadius(style.Px(6)),
			style.BackgroundColor(style.Var(HoverColor)),
			style.Color(style.Var(AccentColor)),
		),
		typed(selector.Tag(foldName).Class("kit-panel").Child(selector.Tag(foldBarName).Class("kit-panel-title")),
			style.Cursor(style.CursorPointer),
		),
		// The arrow is a border's corner in the title's colour, to the right while the panel is
		// folded and down while it is open.
		typed(arrow,
			style.Display(style.DisplayInlineBlock),
			style.Width(style.Px(0)),
			style.Height(style.Px(0)),
			style.BorderTop(style.Em(0.3334), style.BorderSolid, style.Transparent),
			style.BorderBottom(style.Em(0.3334), style.BorderSolid, style.Transparent),
			style.BorderLeft(style.Em(0.567), style.BorderSolid, style.CurrentColor),
			style.MarginRight(style.Em(0.3663)),
			style.MarginBottom(style.Em(0.008)),
		),
		typed(selector.Tag(foldName).Attr(selector.Attr("open")).Child(selector.Tag(foldBarName)).Child(arrow),
			style.BorderTop(style.Em(0.567), style.BorderSolid, style.CurrentColor),
			style.BorderRight(style.Em(0.3334), style.BorderSolid, style.Transparent),
			style.BorderBottom(style.BorderMedium, style.BorderNone, style.CurrentColor),
			style.BorderLeft(style.Em(0.3334), style.BorderSolid, style.Transparent),
			style.MarginRight(style.Em(0.2665)),
			style.MarginBottom(style.Em(0.058)),
		),

		typed(panel.Class("kit-checked"),
			style.BackgroundColor(style.Var(HoverColor)),
			style.Border(style.Px(2), style.BorderSolid, style.Var(AccentColor)),
		),
		typed(panel.Class("kit-glow"),
			style.BoxShadow(style.Shadow{
				Blur:   style.Px(12),
				Spread: style.Px(4),
				Color:  style.RGBA(0, 0, 0, 0.45),
			}),
		),

		typed(card,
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
		),
		typed(card.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(0)),
		),
		typed(card,
			style.Cursor(style.CursorPointer),
		),
	}
}
