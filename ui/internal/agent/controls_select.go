package agent

import "github.com/lantervale/ember/ui/selector"

// selects are a select's arrow, and Chrome's customizable select: an element of
// the page's font and colour, a thin border of its colour, no arrow. Its font is
// inherited longhand by longhand: a shorthand set to inherit would have every
// change restyle the children.
func selects() []rule {
	choice := selector.Tag("select")

	return []rule{
		on(choice,
			"padding-right: 20px",
			"background-image: url("+selectArrowAddress+")",
			"background-repeat: no-repeat",
			"background-position: right 6px center",
		).while(nativeLook),
		on(choice.Dir(selector.RTL),
			"padding-right: 2px",
			"padding-left: 20px",
			"background-position: left 6px center",
		).while(nativeLook),
		onEach(subjects(choice, choice.Dir(selector.RTL)),
			"display: inline-flex",
			"box-sizing: border-box",
			"min-block-size: 24px",
			"padding-block: 0.25em",
			"padding-inline: 0.5em",
			"border: 1px solid currentColor",
			"background-color: transparent",
			"background-image: none",
			"color: inherit",
			"font-style: inherit",
			"font-weight: inherit",
			"font-stretch: inherit",
			"font-size: inherit",
			"line-height: inherit",
			"font-family: inherit",
			"font-variant-caps: inherit",
			"font-variant-ligatures: inherit",
			"font-variant-numeric: inherit",
			"font-variant-east-asian: inherit",
			"font-variant-alternates: inherit",
			"font-variant-position: inherit",
			"font-feature-settings: inherit",
			"font-kerning: inherit",
		).while(baseSelectLook),
	}
}

// listBoxes lay the options of a select out as rows. A checked option wears the
// selection's colours over a page's own, important as in Chrome's sheet.
func listBoxes() []rule {
	listBox := selector.Tag("select").ListBox()
	option := selector.Tag("option")
	group := selector.Tag("optgroup")

	return []rule{
		on(listBox,
			"padding: 0",
			"border-radius: 0",
			"background-image: none",
			"overflow: hidden scroll",
			"vertical-align: text-bottom",
		),
		on(listBox.Dir(selector.RTL),
			"padding: 0",
			"border-radius: 0",
			"background-image: none",
			"overflow: hidden scroll",
			"vertical-align: text-bottom",
		).while(nativeLook),
		onEach(subjects(listBox.Descendant(option), listBox.Descendant(group)),
			"line-height: normal",
		),
		on(listBox.Descendant(group).Child(option),
			"padding-inline-start: 20px",
		),
		on(listBox.Descendant(option.Checked()),
			"background-color: light-dark(#cecece, #545454) !important",
			"color: light-dark(#101010, white) !important",
		),
		on(listBox.Focus().Descendant(option.Checked()),
			"background-color: light-dark(#b3d7ff, #99c8ff) !important",
			"color: light-dark(black, #3b3b3b) !important",
		),
		onEach(
			subjects(
				listBox.Descendant(option.Checked().Disabled()),
				listBox.Disabled().Descendant(option.Checked()),
			),
			"color: light-dark(gray, #aaa) !important",
		),
		on(listBox.Focus().Descendant(option.Checked().Disabled()),
			"background-color: light-dark(#dcdcdc, rgba(59, 59, 59, 0.3)) !important",
			"color: light-dark(black, #3b3b3b) !important",
		),
		onEach(
			subjects(
				listBox.Descendant(option.Checked()),
				listBox.Focus().Descendant(option.Checked()),
			),
			"background-color: Highlight !important",
			"color: HighlightText !important",
		).inMedia("(forced-colors: active)"),
		onEach(
			subjects(
				listBox.Descendant(option.Checked().Disabled()),
				listBox.Disabled().Descendant(option.Checked()),
				listBox.Focus().Descendant(option.Checked().Disabled()),
			),
			"background-color: GrayText !important",
			"color: Canvas !important",
		).inMedia("(forced-colors: active)"),
	}
}
