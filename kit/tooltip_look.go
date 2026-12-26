package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// tooltipLook draws a panel beside its element, and the one ui shows for a title.
func tooltipLook() []rule {
	holder := selector.Class("kit-has-tooltip")
	tip := selector.Class("kit-tooltip")

	return []rule{
		// A box of its own (inline-block), so the tip has it as containing block.
		typed(holder,
			style.Position(style.PositionRelative),
			style.Display(style.DisplayInlineBlock),
		),
		// A tip doesn't take its element's look: it is a panel of its own.
		typed(tip,
			style.Position(style.PositionAbsolute),
			style.Left(style.Percent(100)),
			style.Top(style.Px(0)),
			style.MarginLeft(style.Px(8)),
			style.ZIndex(100),
			style.BackgroundColor(style.Var(PanelColor)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(6)),
			style.PaddingXY(style.Px(8), style.Px(6)),
			style.Color(style.Var(LightTextColor)),
			style.FontSize(style.Var(FontSize)),
			style.FontWeight(style.WeightNormal),
			style.FontStyle(style.FontStyleNormal),
			style.TextAlign(style.TextAlignLeft),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
			style.LetterSpacing(style.Auto),
			style.Cursor(style.CursorDefault),
		),
		// A tip shows only while its element is hovered or focused from the keys, whatever display a
		// game's own class gives it.
		typed(holder.Not(selector.Any().Hover()).Not(selector.Any().FocusVisible()).Child(tip),
			style.Display(style.DisplayNone),
		),
		typed(tip.Class("kit-left"),
			style.Left(style.Auto),
			style.Right(style.Percent(100)),
			style.MarginLeft(style.Px(0)),
			style.MarginRight(style.Px(8)),
		),
		typed(tip.Class("kit-below"),
			style.Left(style.Px(0)),
			style.Top(style.Percent(100)),
			style.MarginLeft(style.Px(0)),
			style.MarginTop(style.Px(8)),
		),
		typed(holder.FocusVisible(),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(2)),
		),
		// ui places a tip that would cross the window's edge: on the other side (data-side), else
		// held inside it (data-clamp).
		typed(tip.Attr(selector.Attr("data-side").Equals("left")),
			style.Left(style.Auto),
			style.Right(style.Percent(100)),
			style.MarginLeft(style.Px(0)),
			style.MarginRight(style.Px(8)),
		),
		typed(tip.Attr(selector.Attr("data-side").Equals("right")),
			style.Left(style.Percent(100)),
			style.Right(style.Auto),
			style.MarginLeft(style.Px(8)),
			style.MarginRight(style.Px(0)),
		),
		typed(tip.Attr(selector.Attr("data-side").Equals("above")),
			style.Top(style.Auto),
			style.Bottom(style.Percent(100)),
			style.MarginTop(style.Px(0)),
			style.MarginBottom(style.Px(8)),
		),
		typed(tip.Attr(selector.Attr("data-clamp")),
			style.Right(style.Auto),
			style.Bottom(style.Auto),
			style.Margin(style.Px(0)),
		),
		// The tooltip ui shows for a title attribute, in a tip's look.
		typed(selector.Class("ember-title-tip"),
			style.BackgroundColor(style.Var(PanelColor)),
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(6)),
			style.PaddingXY(style.Px(8), style.Px(6)),
			style.Color(style.Var(LightTextColor)),
			style.FontFamily(style.Inherit),
			style.FontSize(style.Var(FontSize)),
			style.BoxShadow(style.NoShadow),
		),
	}
}
