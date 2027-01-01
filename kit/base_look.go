package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// baseLook gives the palette, under its theme's names, and what the kit gives plain elements.
func baseLook() []rule {
	checkbox := selector.Tag("input").Attr(selector.Attr("type").Equals("checkbox"))
	toggle := checkbox.Attr(selector.Attr("switch"))
	progress := selector.Tag("progress")

	return []rule{
		typed(selector.Any().Root(),
			style.Set(PanelColor, style.RGBA(29, 25, 25, 0.86)),
			style.Set(BorderColor, style.Hex("#ad9773")),
			style.Set(LightTextColor, style.Hex("#f7efdd")),
			style.Set(MutedColor, style.Hex("#b8b1a6")),
			style.Set(AccentColor, style.Hex("#ffce76")),
			style.Set(HoverColor, style.RGBA(111, 89, 63, 0.95)),
			style.Set(ActiveColor, style.Hex("#957345")),
			style.Set(WindowColor, style.Hex("#26221f")),
			style.Set(WindowBarColor, style.Hex("#2e2a26")),
			style.Set(WindowEdgeColor, style.RGBA(255, 255, 255, 0.08)),
			style.Set(ButtonColor, style.RGBA(63, 53, 44, 0.95)),
			style.Set(DisabledColor, style.RGBA(48, 48, 48, 0.8)),
			style.Set(FontSize, style.Px(15)),
		),

		typed(selector.Tag("html"),
			style.FontFamily([]string{"Go", "sans-serif"}),
			style.FontSize(style.Var(FontSize)),
			style.Color(style.Var(LightTextColor)),
		),

		// Kit screens fill their window: no default 8px round the body.
		typed(selector.Tag("body"),
			style.Margin(style.Px(0)),
		),

		// Plain controls take kit's accent rather than Chrome's blue: ranges and progress bars
		// through accent-color, checked checkboxes and switches in it, a switch off and a progress
		// bar's track in kit's dark.
		typed(selector.Tag("input").Attr(selector.Attr("type").Equals("range")),
			style.AccentColor(style.Var(AccentColor)),
		).also(progress),
		typed(checkbox.Checked(),
			style.BackgroundColor(style.Var(AccentColor)),
			style.BorderColor(style.Var(AccentColor)),
			style.Color(style.Var(WindowColor)),
		).also(checkbox.Indeterminate()),
		typed(toggle,
			style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
			style.BackgroundColor(style.Var(SwitchColor)),
			style.Color(style.Var(SwitchKnobColor)),
		),
		typed(toggle.Checked(),
			style.BackgroundColor(style.Var(AccentColor)),
			style.Color(style.Var(SwitchKnobColor)),
		),
		typed(progress,
			style.Border(style.Px(1), style.BorderSolid, style.Var(BorderColor)),
			style.BorderRadius(style.Px(4)),
			style.BackgroundColor(style.Var(TrackColor)),
		),

		typed(selector.Any().Selection(),
			style.BackgroundColor(style.RGBA(255, 158, 46, 0.35)),
		),

		// Controls sharing a row are one height (kit's TestKitPagesLineUp checks it); a control, or a
		// row of them, keeping its own height carries class "own-height".
		typed(selector.Class("own-height")),
	}
}
