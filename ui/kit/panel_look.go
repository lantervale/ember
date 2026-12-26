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
			style.BackgroundColor(style.Var(panelColor)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(borderColor)),
			style.BorderRadius(style.Px(6)),
		),
		typed(selector.Class("kit-panel-title"),
			style.Display(style.DisplayBlock),
			style.PaddingXY(style.Px(8), style.Px(4)),
			style.BorderRadius(style.Px(6)),
			style.BackgroundColor(style.Var(hoverColor)),
			style.Color(style.Var(accentColor)),
		),
		typed(selector.Tag("details").Class("kit-panel").Child(selector.Tag("summary").Class("kit-panel-title")),
			style.Display(style.DisplayListItem),
			style.Cursor(style.CursorPointer),
		),

		typed(panel.Class("kit-checked"),
			style.BackgroundColor(style.Var(hoverColor)),
			style.Border(style.Px(2), style.BorderSolid, style.Var(accentColor)),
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
			style.Border(style.Px(1), style.BorderSolid, style.Var(windowEdge)),
			style.BorderRadius(style.Px(12)),
			style.BackgroundColor(style.Var(windowColor)),
			style.BoxShadow(style.Shadow{
				Blur:   style.Px(12),
				Spread: style.Px(4),
				Color:  style.RGBA(0, 0, 0, 0.4),
			}),
			style.Color(style.Var(lightText)),
			style.TextAlign(style.TextAlignLeft),
		),
		typed(card.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(accentColor)),
			style.OutlineOffset(style.Px(0)),
		),
		typed(card,
			style.Cursor(style.CursorPointer),
		),
	}
}
