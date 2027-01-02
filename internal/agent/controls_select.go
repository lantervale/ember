package agent

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// selects are a select's arrow, and Chrome's customizable select: an element of
// the page's font and colour, a thin border of its colour, no arrow. Its font is
// inherited longhand by longhand: a shorthand set to inherit would have every
// change restyle the children.
func selects() []rule {
	choice := selector.Tag("select")

	return []rule{
		given(choice,
			style.PaddingRight(style.Px(20)),
			style.BackgroundImage(style.Picture(computed.SelectArrowSource)),
			style.BackgroundRepeat(style.NoRepeat),
			style.BackgroundPosition(style.FromEnd(style.Px(6)), style.Centered),
		).while(style.NativeLook),
		given(choice.Dir(selector.RTL),
			style.PaddingRight(style.Px(2)),
			style.PaddingLeft(style.Px(20)),
			style.BackgroundPosition(style.FromStart(style.Px(6)), style.Centered),
		).while(style.NativeLook),
		givenEach(subjects(choice, choice.Dir(selector.RTL)),
			style.Display(style.DisplayInlineFlex),
			style.BoxSizing(style.BorderBox),
			minBlockSize(style.Px(24)),
			paddingBlock(style.Em(0.25), style.Em(0.25)),
			paddingInline(style.Em(0.5)),
			style.Border(style.Px(1), style.BorderSolid, style.CurrentColor),
			style.BackgroundColor(style.Transparent),
			style.BackgroundImage(style.NoImage),
			style.Color(style.Inherit),
			inherited("font-style"),
			inherited("font-weight"),
			inherited("font-stretch"),
			inherited("font-size"),
			inherited("line-height"),
			inherited("font-family"),
			inherited("font-variant-caps"),
			inherited("font-variant-ligatures"),
			inherited("font-variant-numeric"),
			inherited("font-variant-east-asian"),
			inherited("font-variant-alternates"),
			inherited("font-variant-position"),
			inherited("font-variant-emoji"),
			inherited("font-feature-settings"),
			inherited("font-kerning"),
		).while(style.BaseSelectLook),
	}
}

// listBoxes lay the options of a select out as rows. A checked option wears the
// selection's colours over a page's own, important as in Chrome's sheet.
func listBoxes() []rule {
	listBox := selector.Tag("select").ListBox()
	option := selector.Tag("option")
	group := selector.Tag("optgroup")

	return []rule{
		given(listBox,
			style.Padding(style.Px(0)),
			style.BorderRadius(style.Px(0)),
			style.BackgroundImage(style.NoImage),
			style.OverflowX(style.OverflowHidden),
			style.OverflowY(style.OverflowScroll),
			style.VerticalAlign(style.VerticalTextBottom),
		),
		given(listBox.Dir(selector.RTL),
			style.Padding(style.Px(0)),
			style.BorderRadius(style.Px(0)),
			style.BackgroundImage(style.NoImage),
			style.OverflowX(style.OverflowHidden),
			style.OverflowY(style.OverflowScroll),
			style.VerticalAlign(style.VerticalTextBottom),
		).while(style.NativeLook),
		givenEach(subjects(listBox.Descendant(option), listBox.Descendant(group)),
			lineHeight(values.LineHeight{}),
		),
		given(listBox.Descendant(group).Child(option),
			paddingInlineStart(style.Px(20)),
		),
		given(listBox.Descendant(option.Checked()),
			rules.Important(style.BackgroundColor(lightDark(style.Hex("#cecece"), style.Hex("#545454")))),
			rules.Important(style.Color(lightDark(style.Hex("#101010"), white))),
		),
		given(listBox.Focus().Descendant(option.Checked()),
			rules.Important(style.BackgroundColor(lightDark(style.Hex("#b3d7ff"), style.Hex("#99c8ff")))),
			rules.Important(style.Color(lightDark(black, style.Hex("#3b3b3b")))),
		),
		givenEach(
			subjects(
				listBox.Descendant(option.Checked().Disabled()),
				listBox.Disabled().Descendant(option.Checked()),
			),
			rules.Important(style.Color(lightDark(gray, style.Hex("#aaa")))),
		),
		given(listBox.Focus().Descendant(option.Checked().Disabled()),
			rules.Important(style.BackgroundColor(lightDark(style.Hex("#dcdcdc"), style.RGBA(59, 59, 59, 0.3)))),
			rules.Important(style.Color(lightDark(black, style.Hex("#3b3b3b")))),
		),
		givenEach(
			subjects(
				listBox.Descendant(option.Checked()),
				listBox.Focus().Descendant(option.Checked()),
			),
			rules.Important(style.BackgroundColor(system("highlight"))),
			rules.Important(style.Color(system("highlighttext"))),
		).inMedia(forcedColors),
		givenEach(
			subjects(
				listBox.Descendant(option.Checked().Disabled()),
				listBox.Disabled().Descendant(option.Checked()),
				listBox.Focus().Descendant(option.Checked().Disabled()),
			),
			rules.Important(style.BackgroundColor(system("graytext"))),
			rules.Important(style.Color(system("canvas"))),
		).inMedia(forcedColors),
	}
}
