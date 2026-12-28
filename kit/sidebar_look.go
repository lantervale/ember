package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The style of a sidebar: 13px places under muted capital titles, hovered faintly, the
// chosen one a brown band.
//
//nolint:gochecknoglobals // made once, shared by every sidebar
var (
	sidebarStyle = style.New(
		darkBarsStyle,
		style.FlexDirection(style.FlexColumn),
		style.MinWidth(style.Px(140)),
		style.Padding(style.Px(6)),
		style.Overflow(style.OverflowAuto),
		style.Color(style.Var(LightTextColor)),
		style.FontSize(style.Px(13)),
		style.TextShadow(style.NoShadow),

		style.When(
			style.FocusShown,
			style.Outline(style.Px(2), style.OutlineSolid, style.Var(AccentColor)),
			style.OutlineOffset(style.Px(-2)),
		),
	)

	sidebarSectionStyle = style.New(
		style.FlexDirection(style.FlexColumn),
	)

	// sidebarTitleStyle keeps the sections apart, the first one nearer the top.
	sidebarTitleStyle = style.New(
		style.PaddingTop(style.Px(14)),
		style.PaddingRight(style.Px(8)),
		style.PaddingBottom(style.Px(6)),
		style.PaddingLeft(style.Px(8)),
		style.Color(style.Var(MutedColor)),
		style.FontSize(style.Px(10)),
		style.LetterSpacing(style.Px(1)),
		style.TextTransform(style.TextTransformUppercase),

		style.When(
			style.Parent(style.First),
			style.PaddingTop(style.Px(8)),
		),
	)

	sidebarItemStyle = style.New(
		style.AlignItems(style.AlignCenter),
		style.Gap(style.Px(6)),
		style.PaddingXY(style.Px(8), style.Px(5)),
		style.BorderRadius(style.Px(5)),
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.Cursor(style.CursorPointer),

		style.When(
			style.Hovered,
			style.BackgroundColor(style.Var(RowHoverColor)),
		),
		style.When(
			style.Attribute("aria-selected", "true"),
			style.BackgroundColor(style.Var(SelectedColor)),
			style.Color(style.Var(SelectedTextColor)),
		),
		style.When(
			style.Attribute("aria-disabled", "true"),
			style.Color(style.Var(MutedColor)),
		),
	)
)

// sidebarLook lays a sidebar out, and shades the one a program gives the class kit-places,
// the places down a dialog, a little darker than its window.
func sidebarLook() []rule {
	shade := style.Stop(style.RGBA(0, 0, 0, 0.115))
	places := selector.Class("kit-sidebar").Class("kit-places")

	return []rule{
		typed(shownOf("kit-sidebar"),
			style.Display(style.DisplayFlex),
		).also(
			shownOf("kit-sidebar-section"),
			shownOf("kit-sidebar-item"),
		),
		typed(selector.Any().Where(places),
			style.BackgroundColor(style.Var(WindowColor)),
			style.BackgroundImage(style.LinearGradient(style.ToBottom, shade, shade)),
		),
	}
}
