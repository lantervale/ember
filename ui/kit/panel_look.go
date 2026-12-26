package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func panelLook() []rule {
	panel := selector.Class("kit-panel")
	card := panel.Class("kit-card")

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
			style.Display(style.DisplayListItem),
			style.Cursor(style.CursorPointer),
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
