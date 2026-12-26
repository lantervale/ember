package look

import (
	"slices"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The browns of the wood and of the text on parchment.
const (
	parchmentInk   = "#6d4b27"
	parchmentMuted = "#a3703a"
	woodLedge      = "#3b2412"
)

// silkscreen is the family of the text, its file in the pack.
const silkscreen = "Silkscreen"

// adventure is Kenney's UI Pack - Pixel Adventure over the games' layout: a red banner for
// the title, parchment cards, wooden buttons, parchment dialogs with metal corners. A
// button lightens under the pointer and sinks onto its ledge when pressed. The large tiles
// are 32 pixels, cut 8 pixels in (6 for the buttons, 10 for the dialogs' corners), the
// prompts 16 pixels, all drawn 2 points a pixel and kept sharp; the text is Silkscreen.
func adventure() style.Stylesheet {
	rules := slices.Concat(
		bannerRules(),
		parchmentRules(),
		buttonRules(),
		plateRules(),
	)

	return style.Sheet("adventure", rules...)
}

// bannerRules are the text, the sharp pictures and the title on its banner.
func bannerRules() []style.Ruleset {
	text := style.Rule(
		selector.Tag("body"),
		style.FontFamily(silkscreen),
		style.Color(style.Hex(Muted)),
	)

	sharp := style.Rule(
		selector.Any(),
		style.ImageRendering(style.ImageRenderingPixelated),
	)

	title := style.Rule(
		selector.Class("title"),
		style.Position(style.PositionRelative),
		style.BackgroundImage(style.Picture("banner.png")),
		style.BackgroundSize(style.SizeOf(style.Px(64), style.Px(64))),
	)

	ends := style.Rule(
		selector.Class("banner-left"),
		style.Position(style.PositionAbsolute),
		style.Top(style.Px(0)),
		style.Width(style.Px(64)),
		style.Height(style.Px(64)),
		style.BackgroundSize(style.SizeOf(style.Px(64), style.Px(64))),
	).Also(selector.Class("banner-right"))

	left := style.Rule(
		selector.Class("banner-left"),
		style.Left(style.Px(0)),
		style.BackgroundImage(style.Picture("banner-left.png")),
	)

	right := style.Rule(
		selector.Class("banner-right"),
		style.Right(style.Px(0)),
		style.BackgroundImage(style.Picture("banner-right.png")),
	)

	name := style.Rule(
		selector.Class("name"),
		style.Position(style.PositionRelative),
		style.Color(style.Hex(Ink)),
		style.FontSize(style.Px(26)),
	)

	return []style.Ruleset{
		text,
		sharp,
		title,
		ends,
		left,
		right,
		name,
	}
}

// parchmentRules are the cards of parchment, the numbers on them and the controls.
func parchmentRules() []style.Ruleset {
	framed := style.Rule(
		selector.Class("stat"),
		style.BorderStyle(style.BorderSolid),
		style.BorderColor(style.Transparent),
		style.Background(style.NoImage),
	).Also(
		selector.Class("new"),
		selector.Class("item"),
		selector.Tag("dialog").Class("over"),
	)

	stat := style.Rule(
		selector.Class("stat"),
		style.BorderWidth(style.Px(16)),
		style.BorderImageSource(style.Picture("parchment.png")),
		style.BorderImageSlice(style.SliceFill(style.SlicePixels(8))),
		style.PaddingXY(style.Px(2), style.Px(0)),
	)

	label := style.Rule(
		selector.Class("label"),
		style.Color(style.Hex(parchmentMuted)),
		style.FontSize(style.Px(10)),
	)

	value := style.Rule(
		selector.Class("value"),
		style.Color(style.Hex(parchmentInk)),
		style.FontSize(style.Px(20)),
	)

	key := style.Rule(
		selector.Class("key"),
		style.FontSize(style.Px(11)),
		style.Color(style.Hex(Muted)),
	)

	return []style.Ruleset{
		framed,
		stat,
		label,
		value,
		key,
	}
}

// buttonRules are the wooden buttons, on their ledge, under the pointer and pressed.
func buttonRules() []style.Ruleset {
	ledge := style.Shadow{
		Y:     style.Px(4),
		Color: style.Hex(woodLedge),
	}
	sinking := style.TransitionPart{
		Property: "transform",
		Duration: 0.06,
	}

	wooden := style.Rule(
		selector.Class("new"),
		style.BorderWidth(style.Px(12)),
		style.BorderImageSource(style.Picture("wood.png")),
		style.BorderImageSlice(style.SliceFill(style.SlicePixels(6))),
		style.Color(style.Hex(Ink)),
		style.Padding(style.Px(0)),
		style.FontSize(style.Px(14)),
		style.TextAlign(style.TextAlignCenter),
		style.BoxShadow(ledge),
		style.Transition(sinking),
	).Also(selector.Class("item"))

	lit := style.Rule(
		selector.Class("new").Hover(),
		style.BorderImageSource(style.Picture("wood-hover.png")),
		style.Color(style.Hex("#ffffff")),
	).Also(selector.Class("item").Hover())

	pressed := style.Rule(
		selector.Class("new").Active(),
		style.Transform(style.TranslateY(style.Px(4))),
		style.BoxShadow(style.NoShadow),
	).Also(selector.Class("item").Active())

	// drawn on the button's wood: round it, the menu's parchment is as cream as the ring
	focused := style.Rule(
		selector.Class("new").FocusVisible(),
		style.Outline(style.Px(3), style.OutlineSolid, style.Hex(Ink)),
		style.OutlineOffset(style.Px(-7)),
	).Also(selector.Class("item").FocusVisible())

	return []style.Ruleset{
		wooden,
		lit,
		pressed,
		focused,
	}
}

// plateRules are the dialogs, what is written in them and their sliders.
func plateRules() []style.Ruleset {
	over := style.Rule(
		selector.Tag("dialog").Class("over"),
		style.BorderWidth(style.Px(20)),
		style.BorderImageSource(style.Picture("plate.png")),
		style.BorderImageSlice(style.SliceFill(style.SlicePixels(10))),
		style.Color(style.Hex(parchmentInk)),
	)

	behind := style.Rule(
		selector.Tag("dialog").Class("over").Backdrop(),
		style.BackgroundColor(style.RGBA(10, 16, 12, 0.6)),
	)

	title := style.Rule(
		selector.Class("over-title"),
		style.FontSize(style.Px(24)),
		style.Color(style.Hex(parchmentInk)),
	)

	lines := style.Rule(
		selector.Class("over-message"),
		style.FontSize(style.Px(13)),
		style.Color(style.Hex(parchmentInk)),
	).Also(
		selector.Class("setting"),
		selector.Class("rank"),
	)

	small := style.Rule(
		selector.Class("place"),
		style.Color(style.Hex(parchmentMuted)),
	).Also(selector.Class("when"))

	volume := style.Rule(
		selector.Tag("input").Class("volume"),
		style.BackgroundColor(style.Hex(parchmentMuted)),
		style.Color(style.Hex(parchmentInk)),
		style.AccentColor(style.Hex(parchmentInk)),
	)

	volumeFocused := style.Rule(
		selector.Tag("input").Class("volume").FocusVisible(),
		style.Outline(style.Px(2), style.OutlineSolid, style.Hex(parchmentInk)),
		style.OutlineOffset(style.Px(2)),
	)

	return []style.Ruleset{
		over,
		behind,
		title,
		lines,
		small,
		volume,
		volumeFocused,
	}
}
