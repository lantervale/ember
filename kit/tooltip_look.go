package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// tooltipStyle is a panel of its own: it doesn't take its element's look.
//
//nolint:gochecknoglobals // made once, shared by every tooltip
var tooltipStyle = style.New(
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
)

// tooltipLook says where a tip stands: on the side its class asks for, then where ui puts one
// that would cross the window's edge, on the other side (data-side), else held inside it
// (data-clamp). It draws the tooltip ui shows for a title too. These rules weigh nothing, so
// any rule of a program wins over them, but for the one that hides a tip.
func tooltipLook() []rule {
	holder := selector.Class("kit-has-tooltip")
	tip := selector.Class("kit-tooltip")
	at := func(side string) selector.Selector { return tip.Attr(selector.Attr("data-side").Equals(side)) }
	either := selector.Any()
	// what has a place of its own, by which the tip stands as well
	placed := []selector.Selector{
		selector.Class("kit-window"),
		selector.Class("kit-alert"),
		selector.Class("kit-menu"),
		tip,
	}
	// what keeps its own ring of the focus, on its edge or inside it
	ringed := []selector.Selector{
		selector.Class("kit-card"),
		selector.Class("kit-menu-item"),
		selector.Class("kit-sidebar"),
		selector.Class("kit-thumbnails"),
	}
	hidden := selector.Any().Attr(selector.Attr("hidden"))
	laid := func(class string) selector.Subject { return either.Where(holder.Class(class).Not(hidden)) }

	return []rule{
		// The element is a box of its own, no wider than what it holds, so that the tip stands by
		// it. One that lays its children out does so still.
		typed(shownOf("kit-has-tooltip"),
			style.Display(style.DisplayInlineBlock),
		),
		typed(either.Where(holder.Not(placed...)),
			style.Position(style.PositionRelative),
		),
		typed(either.Where(holder.Not(ringed...).FocusVisible()),
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(2)),
		),
		typed(laid("kit-row"),
			style.Display(style.DisplayInlineFlex),
		).also(
			laid("kit-column"),
			laid("kit-choice"),
			laid("kit-path-pop-up"),
		),
		typed(laid("kit-grid"),
			style.Display(style.DisplayInlineGrid),
		),
		// A tip shows only while its element is hovered or focused from the keys, whatever display a
		// game's own class gives it.
		typed(holder.Not(selector.Any().Hover()).Not(selector.Any().FocusVisible()).Child(tip),
			style.Display(style.DisplayNone),
		),
		typed(either.Where(tip.Class("kit-left")),
			style.Left(style.Auto),
			style.Right(style.Percent(100)),
			style.MarginLeft(style.Px(0)),
			style.MarginRight(style.Px(8)),
		),
		typed(either.Where(tip.Class("kit-below")),
			style.Left(style.Px(0)),
			style.Top(style.Percent(100)),
			style.MarginLeft(style.Px(0)),
			style.MarginTop(style.Px(8)),
		),
		typed(either.Where(at("left")),
			style.Left(style.Auto),
			style.Right(style.Percent(100)),
			style.MarginLeft(style.Px(0)),
			style.MarginRight(style.Px(8)),
		),
		typed(either.Where(at("right")),
			style.Left(style.Percent(100)),
			style.Right(style.Auto),
			style.MarginLeft(style.Px(8)),
			style.MarginRight(style.Px(0)),
		),
		typed(either.Where(at("above")),
			style.Top(style.Auto),
			style.Bottom(style.Percent(100)),
			style.MarginTop(style.Px(0)),
			style.MarginBottom(style.Px(8)),
		),
		typed(either.Where(tip.Attr(selector.Attr("data-clamp"))),
			style.Right(style.Auto),
			style.Bottom(style.Auto),
			style.Margin(style.Px(0)),
		),
		typed(either.Where(selector.Class("ember-title-tip")),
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
