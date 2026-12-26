package main

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// grey is the colour of the dashed lines that show where an element's box is.
const grey = "#999999"

// dashed is such a line all round an element.
func dashed() style.Group {
	return style.Border(style.Px(1), style.BorderDashed, style.Hex(grey))
}

// framed shows an element's box, its content 8 points in, with more of its own.
func framed(more ...style.Setting) ui.Arg {
	frame := []style.Setting{
		dashed(),
		style.Padding(style.Px(8)),
	}

	return ui.Styled(append(frame, more...)...)
}

// enlarged is a small picture drawn 72 points wide, its pixels kept sharp.
func enlarged() ui.Arg {
	return ui.Styled(
		style.Width(style.Px(72)),
		style.ImageRendering(style.ImageRenderingPixelated),
	)
}

// inked is an element's text in the colour hex.
func inked(hex string) ui.Arg {
	return ui.Styled(style.Color(style.Hex(hex)))
}

// field is a control as wide as its column.
func field() ui.Arg {
	return ui.Styled(style.Width(style.Percent(100)))
}

// beside is a label centred beside a control with no text.
func beside() ui.Arg {
	return ui.Styled(style.AlignSelf(style.AlignCenter))
}

// ownSize is a control of its own size, centred on its row, with more of its own.
func ownSize(more ...style.Setting) ui.Arg {
	placed := []style.Setting{
		style.AlignSelf(style.AlignCenter),
		style.JustifySelf(style.AlignStart),
	}

	return ui.Styled(append(placed, more...)...)
}

// helpPage is the look of the page in the iframe: light text on a dark ground.
func helpPage() style.Stylesheet {
	page := style.Rule(
		selector.Tag("html"),
		style.BackgroundColor(style.Hex("#1d2129")),
		style.Color(style.Hex("#d8d2c4")),
	)

	body := style.Rule(
		selector.Tag("body"),
		style.Margin(style.Px(12)),
	)

	title := style.Rule(
		selector.Tag("h3"),
		style.Margin(style.Px(0)),
		style.MarginBottom(style.Px(8)),
		style.Color(style.Hex("#e0a040")),
	)

	paragraph := style.Rule(
		selector.Tag("p"),
		style.Margin(style.Px(0)),
		style.MarginBottom(style.Px(8)),
	)

	return style.Sheet(
		"help",
		page,
		body,
		title,
		paragraph,
	)
}
