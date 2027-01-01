package agent

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// fieldAppearance has buttons and fields draw their own look, which the rules
// that hold while they do wait for.
func fieldAppearance() []rule {
	return []rule{
		givenEach(tags("button", "input", "select", "textarea"),
			appearance(computed.AppearanceAuto),
		),
	}
}

// gaugeAppearance has a progress and a meter draw their own look.
func gaugeAppearance() []rule {
	return []rule{
		givenEach(tags("progress", "meter"),
			appearance(computed.AppearanceAuto),
		),
	}
}

// controlEdges are the controls drawn from their CSS, as Chrome draws those of
// appearance: none.
func controlEdges() []rule {
	return []rule{
		givenEach(
			subjects(
				selector.Tag("button"),
				selector.Tag("select"),
				inputOf("checkbox"),
				inputOf("range"),
			),
			style.Cursor(style.CursorDefault),
		),
		givenEach(tags("input", "textarea"),
			style.Cursor(style.CursorText),
		),
		given(selector.Tag("input"),
			style.Border(style.Px(2), style.BorderInset, lightDark(style.Hex("#767676"), style.Hex("#858585"))),
			style.BackgroundColor(system("field")),
		),
		givenEach(tags("select", "textarea"),
			style.Border(style.Px(1), style.BorderSolid, lightDark(style.Hex("#767676"), style.Hex("#858585"))),
			style.BackgroundColor(system("field")),
		),
		givenEach(subjects(selector.Tag("button"), inputOf("button"), inputOf("submit"), inputOf("reset")),
			style.Border(style.Px(2), style.BorderOutset, system("buttonborder")),
			style.BackgroundColor(system("buttonface")),
		),
		givenEach(subjects(inputOf("checkbox"), inputOf("radio")),
			style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
			style.BackgroundColor(style.Transparent),
		),
	}
}

// pressedLooks are the frames of a button and of a field, their own while the page sets
// neither their border nor their background.
func pressedLooks() []rule {
	button := selector.Tag("button")
	field := selector.Tag("input")
	choice := selector.Tag("select")
	area := selector.Tag("textarea")

	return []rule{
		given(button,
			padding(style.Px(1), style.Px(6), style.Px(1)),
			style.TextAlign(style.TextAlignCenter),
		),
		given(button,
			style.Border(style.Px(1), style.BorderSolid, lightDark(style.Hex("#767676"), style.Hex("#6b6b6b"))),
			style.BorderRadius(style.Px(3)),
			style.BackgroundColor(system("buttonface")),
		).while(rules.PlainLook),
		given(button.Hover(),
			style.BackgroundColor(lightDark(style.Hex("#e5e5e5"), system("buttonface"))),
		).while(rules.PlainLook),
		given(button.Active(),
			style.BackgroundColor(lightDark(style.Hex("#f5f5f5"), system("buttonface"))),
		).while(rules.PlainLook),
		givenEach(subjects(field, choice, area),
			padding(style.Px(1), style.Px(2), style.Px(1)),
		),
		givenEach(subjects(field, choice, area),
			style.Border(style.Px(1), style.BorderSolid, lightDark(style.Hex("#767676"), style.Hex("#858585"))),
			style.BorderRadius(style.Px(2)),
			style.BackgroundColor(system("field")),
		).while(rules.PlainLook),
		givenEach(subjects(inputOf("button"), inputOf("submit"), inputOf("reset")),
			padding(style.Px(1), style.Px(6), style.Px(1)),
			style.TextAlign(style.TextAlignCenter),
			style.Cursor(style.CursorDefault),
		),
		givenEach(subjects(inputOf("button"), inputOf("submit"), inputOf("reset")),
			style.BorderColor(lightDark(style.Hex("#767676"), style.Hex("#6b6b6b"))),
			style.BorderRadius(style.Px(3)),
			style.BackgroundColor(system("buttonface")),
		).while(rules.PlainLook),
		givenEach(subjects(inputOf("button").Hover(), inputOf("submit").Hover(), inputOf("reset").Hover()),
			style.BackgroundColor(lightDark(style.Hex("#e5e5e5"), system("buttonface"))),
		).while(rules.PlainLook),
		givenEach(
			subjects(
				inputOf("button").Active(),
				inputOf("submit").Active(),
				inputOf("reset").Active(),
			),
			style.BackgroundColor(lightDark(style.Hex("#f5f5f5"), system("buttonface"))),
		).while(rules.PlainLook),
		given(inputOf("image"),
			style.Padding(style.Px(0)),
			style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
			style.BorderRadius(style.Px(0)),
			style.BackgroundColor(style.Transparent),
			style.Cursor(style.CursorPointer),
		),
	}
}

// fieldStates are the text of a field, and a control that is disabled.
func fieldStates() []rule {
	button := selector.Tag("button")
	field := selector.Tag("input")
	choice := selector.Tag("select")
	area := selector.Tag("textarea")

	return []rule{
		given(selector.Any().Placeholder(),
			style.Color(style.Hex("#757575")),
		),
		givenEach(
			subjects(
				button.Disabled(),
				inputOf("button").Disabled(),
				inputOf("submit").Disabled(),
				inputOf("reset").Disabled(),
			),
			style.Color(lightDark(style.RGBA(16, 16, 16, 0.3), style.RGBA(255, 255, 255, 0.3))),
			style.BackgroundColor(lightDark(style.RGBA(239, 239, 239, 0.3), style.RGBA(19, 1, 1, 0.3))),
			style.BorderColor(lightDark(style.RGBA(118, 118, 118, 0.3), style.RGBA(195, 195, 195, 0.3))),
		),
		givenEach(subjects(field.Disabled(), area.Disabled()),
			style.Color(lightDark(style.Hex("#545454"), style.Hex("#aaa"))),
			style.BackgroundColor(lightDark(style.RGBA(239, 239, 239, 0.3), style.RGBA(59, 59, 59, 0.3))),
			style.BorderColor(style.RGBA(118, 118, 118, 0.3)),
		),
		given(inputOf("image").Disabled(),
			style.BackgroundColor(style.Transparent),
			style.Cursor(style.CursorDefault),
		),
		given(choice.Disabled(),
			style.Color(lightDark(gray, style.Hex("#aaa"))),
			style.BorderColor(style.RGBA(118, 118, 118, 0.3)),
			style.Opacity(0.7),
		),
		given(selector.Tag("option"),
			style.Display(style.DisplayBlock),
			padding(style.Px(0), style.Px(2), style.Px(1)),
			style.MinHeight(style.Em(1.2)),
			style.FontWeight(style.WeightNormal),
		),
		given(selector.Tag("option").Disabled(),
			style.Color(lightDark(gray, style.Hex("#aaa"))),
		),
		given(selector.Tag("optgroup"),
			style.Display(style.DisplayBlock),
			style.FontWeight(style.WeightBolder),
		),
		given(selector.Tag("optgroup").Disabled(),
			style.Color(lightDark(gray, style.Hex("#aaa"))),
		),
		givenEach(subjects(field, choice),
			style.WhiteSpace(style.WhiteSpaceNoWrap),
		),
		given(field,
			style.Overflow(style.OverflowHidden),
		),
		given(choice,
			style.Overflow(style.OverflowClip),
		),
		given(area,
			style.WhiteSpace(style.WhiteSpacePreWrap),
			style.Overflow(style.OverflowAuto),
			style.OverflowWrap(style.OverflowWrapBreakWord),
		),
	}
}

// ticks are a checkbox, a radio and a switch. Their colours, disabled too, are
// Chrome's own, measured on its controls at 2x (2026-11-03, the dark ones
// 2026-11-22); its switch, unrendered there, follows the checkbox's.
func ticks() []rule {
	toggle := inputOf("checkbox").Attr(selector.Attr("switch"))
	checkbox := inputOf("checkbox")
	radio := inputOf("radio")
	slider := inputOf("range")

	return []rule{
		givenEach(subjects(checkbox, radio),
			style.Padding(style.Px(0)),
		),
		given(checkbox,
			style.Width(style.Px(13)),
			style.Height(style.Px(13)),
			style.BorderRadius(style.Px(2)),
		).while(style.NativeLook),
		givenEach(subjects(checkbox.Checked(), checkbox.Indeterminate()),
			style.BackgroundColor(lightDark(style.Hex("#0075ff"), style.Hex("#99c8ff"))),
			style.BorderColor(lightDark(style.Hex("#0075ff"), style.Hex("#99c8ff"))),
			style.Color(lightDark(style.Hex("#fff"), style.Hex("#3b3b3b"))),
		).while(style.NativeLook),
		given(radio,
			style.Width(style.Px(13)),
			style.Height(style.Px(13)),
			style.BorderRadius(style.Percent(50)),
		).while(style.NativeLook),
		given(radio.Checked(),
			style.BorderColor(lightDark(style.Hex("#0075ff"), style.Hex("#99c8ff"))),
			style.Color(lightDark(style.Hex("#0075ff"), style.Hex("#99c8ff"))),
		).while(style.NativeLook),
		givenEach(subjects(checkbox.Disabled(), radio.Disabled()),
			style.BackgroundColor(lightDark(style.Hex("#f8f8f8"), style.Hex("#3b3b3b"))),
			style.BorderColor(lightDark(style.RGBA(118, 118, 118, 0.3), style.Hex("#626262"))),
		).while(style.NativeLook),
		givenEach(subjects(checkbox.Checked().Disabled(), checkbox.Indeterminate().Disabled()),
			style.BackgroundColor(lightDark(style.Hex("#d1d1d1"), style.Hex("#757575"))),
			style.BorderColor(lightDark(style.Hex("#d1d1d1"), style.Hex("#757575"))),
			style.Color(lightDark(style.Hex("#ededed"), style.Hex("#3b3b3b"))),
		).while(style.NativeLook),
		given(slider.Disabled(),
			style.Color(lightDark(style.Hex("#cbcbcb"), style.Hex("#757575"))),
		),
		given(radio.Checked().Disabled(),
			style.BorderColor(lightDark(style.Hex("#d1d1d1"), style.Hex("#757575"))),
			style.Color(lightDark(style.Hex("#d1d1d1"), style.Hex("#757575"))),
		).while(style.NativeLook),
		given(toggle,
			style.Width(style.Px(32)),
			style.Height(style.Px(18)),
			style.Border(style.Px(1), style.BorderSolid, lightDark(style.Hex("#767676"), style.Hex("#858585"))),
			style.BorderRadius(style.Px(9)),
			style.BackgroundColor(lightDark(style.Hex("#efefef"), style.Hex("#3b3b3b"))),
			style.Color(lightDark(style.Hex("#767676"), style.Hex("#858585"))),
		).while(style.NativeLook),
		given(toggle.Checked(),
			style.BackgroundColor(lightDark(style.Hex("#0075ff"), style.Hex("#99c8ff"))),
			style.BorderColor(lightDark(style.Hex("#0075ff"), style.Hex("#99c8ff"))),
			style.Color(lightDark(style.Hex("#fff"), style.Hex("#3b3b3b"))),
		).while(style.NativeLook),
		given(toggle.Disabled(),
			style.BackgroundColor(lightDark(style.Hex("#f8f8f8"), style.Hex("#3b3b3b"))),
			style.BorderColor(lightDark(style.RGBA(118, 118, 118, 0.3), style.Hex("#626262"))),
			style.Color(lightDark(style.Hex("#d1d1d1"), style.Hex("#626262"))),
		).while(style.NativeLook),
		given(toggle.Checked().Disabled(),
			style.BackgroundColor(lightDark(style.Hex("#d1d1d1"), style.Hex("#757575"))),
			style.BorderColor(lightDark(style.Hex("#d1d1d1"), style.Hex("#757575"))),
			style.Color(lightDark(style.Hex("#f8f8f8"), style.Hex("#3b3b3b"))),
		).while(style.NativeLook),
	}
}

// gauges are a range, a progress and a meter, with the parts Chrome's sheet
// styles.
func gauges() []rule {
	slider := inputOf("range")
	progress := selector.Tag("progress")
	meter := selector.Tag("meter")

	return []rule{
		given(slider,
			style.Padding(style.Px(0)),
			style.Border(style.Px(0), style.BorderNone, style.CurrentColor),
			noBackground(),
			style.Color(lightDark(style.Hex("#0075ff"), style.Hex("#99c8ff"))),
			style.Overflow(style.OverflowVisible),
		),
		given(progress,
			style.Width(style.Px(160)),
			style.Height(style.Px(16)),
			style.Color(lightDark(style.Hex("#0075ff"), style.Hex("#99c8ff"))),
			style.VerticalAlign(style.RaisedBy(style.Em(-0.2))),
		),
		given(meter,
			style.Width(style.Px(80)),
			style.Height(style.Px(16)),
			style.VerticalAlign(style.RaisedBy(style.Em(-0.2))),
		),
		given(slider.SliderThumb(),
			appearance(computed.AppearanceAuto),
		),
		given(progress.ProgressBar(),
			style.BackgroundColor(gray),
		),
		given(progress.ProgressValue(),
			style.BackgroundColor(green),
		),
		given(meter.MeterBar(),
			shine("#ddd", "#eee", "#ccc"),
		),
		given(meter.MeterOptimum(),
			shine("#ad7", "#cea", "#7a3"),
		),
		given(meter.MeterSuboptimum(),
			shine("#fe7", "#ffc", "#db3"),
		),
		given(meter.MeterEvenLessGood(),
			shine("#f77", "#fcc", "#d44"),
		),
	}
}
