package agent

import "github.com/lantervale/ember/ui/selector"

// fieldAppearance has buttons and fields draw their own look, which the rules
// that hold while they do wait for.
func fieldAppearance() []rule {
	return []rule{
		onEach(tags("button", "input", "select", "textarea"),
			"appearance: auto",
		),
	}
}

// gaugeAppearance has a progress and a meter draw their own look.
func gaugeAppearance() []rule {
	return []rule{
		onEach(tags("progress", "meter"),
			"appearance: auto",
		),
	}
}

// controlEdges are the controls drawn from their CSS, as Chrome draws those of
// appearance: none.
func controlEdges() []rule {
	return []rule{
		onEach(
			subjects(
				selector.Tag("button"),
				selector.Tag("select"),
				inputOf("checkbox"),
				inputOf("range"),
			),
			"cursor: default",
		),
		onEach(tags("input", "textarea"),
			"cursor: text",
		),
		on(selector.Tag("input"),
			"border: 2px inset light-dark(#767676, #858585)",
			"background-color: Field",
		),
		onEach(tags("select", "textarea"),
			"border: 1px solid light-dark(#767676, #858585)",
			"background-color: Field",
		),
		onEach(subjects(selector.Tag("button"), inputOf("button"), inputOf("submit"), inputOf("reset")),
			"border: 2px outset ButtonBorder",
			"background-color: ButtonFace",
		),
		onEach(subjects(inputOf("checkbox"), inputOf("radio")),
			"border: 0",
			"background-color: transparent",
		),
	}
}

// pressedLooks are a button's and a field's own look, while its appearance isn't
// none.
func pressedLooks() []rule {
	button := selector.Tag("button")
	field := selector.Tag("input")
	choice := selector.Tag("select")
	area := selector.Tag("textarea")

	return []rule{
		on(button,
			"padding: 1px 6px",
			"text-align: center",
		),
		on(button,
			"border: 1px solid light-dark(#767676, #6b6b6b)",
			"border-radius: 3px",
			"background-color: ButtonFace",
		).while(nativeLook),
		on(button.Hover(),
			"background-color: light-dark(#e5e5e5, ButtonFace)",
		).while(nativeLook),
		on(button.Active(),
			"background-color: light-dark(#f5f5f5, ButtonFace)",
		).while(nativeLook),
		onEach(subjects(field, choice, area),
			"padding: 1px 2px",
		),
		onEach(subjects(field, choice, area),
			"border: 1px solid light-dark(#767676, #858585)",
			"border-radius: 2px",
			"background-color: Field",
		).while(nativeLook),
		onEach(subjects(inputOf("button"), inputOf("submit"), inputOf("reset")),
			"padding: 1px 6px",
			"text-align: center",
			"cursor: default",
		),
		onEach(subjects(inputOf("button"), inputOf("submit"), inputOf("reset")),
			"border-color: light-dark(#767676, #6b6b6b)",
			"border-radius: 3px",
			"background-color: ButtonFace",
		).while(nativeLook),
		onEach(subjects(inputOf("button").Hover(), inputOf("submit").Hover(), inputOf("reset").Hover()),
			"background-color: light-dark(#e5e5e5, ButtonFace)",
		).while(nativeLook),
		onEach(
			subjects(
				inputOf("button").Active(),
				inputOf("submit").Active(),
				inputOf("reset").Active(),
			),
			"background-color: light-dark(#f5f5f5, ButtonFace)",
		).while(nativeLook),
	}
}

// fieldStates are the text of a field, and a control that is disabled.
func fieldStates() []rule {
	button := selector.Tag("button")
	field := selector.Tag("input")
	choice := selector.Tag("select")
	area := selector.Tag("textarea")

	return []rule{
		on(selector.Any().Placeholder(),
			"color: #757575",
		),
		onEach(
			subjects(
				button.Disabled(),
				inputOf("button").Disabled(),
				inputOf("submit").Disabled(),
				inputOf("reset").Disabled(),
			),
			"color: light-dark(rgba(16, 16, 16, 0.3), rgba(255, 255, 255, 0.3))",
			"background-color: light-dark(rgba(239, 239, 239, 0.3), rgba(19, 1, 1, 0.3))",
			"border-color: light-dark(rgba(118, 118, 118, 0.3), rgba(195, 195, 195, 0.3))",
		),
		onEach(subjects(field.Disabled(), area.Disabled()),
			"color: light-dark(#545454, #aaa)",
			"background-color: light-dark(rgba(239, 239, 239, 0.3), rgba(59, 59, 59, 0.3))",
			"border-color: rgba(118, 118, 118, 0.3)",
		),
		on(choice.Disabled(),
			"color: light-dark(gray, #aaa)",
			"border-color: rgba(118, 118, 118, 0.3)",
			"opacity: 0.7",
		),
		on(selector.Tag("option"),
			"display: block",
			"padding: 0 2px 1px",
			"min-height: 1.2em",
			"font-weight: normal",
		),
		on(selector.Tag("option").Disabled(),
			"color: light-dark(gray, #aaa)",
		),
		on(selector.Tag("optgroup"),
			"display: block",
			"font-weight: bolder",
		),
		on(selector.Tag("optgroup").Disabled(),
			"color: light-dark(gray, #aaa)",
		),
		onEach(subjects(field, choice),
			"white-space: nowrap",
		),
		on(field,
			"overflow: hidden",
		),
		on(choice,
			"overflow: clip",
		),
		on(area,
			"white-space: pre-wrap",
			"overflow: auto",
			"overflow-wrap: break-word",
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
		onEach(subjects(checkbox, radio),
			"padding: 0",
		),
		on(checkbox,
			"width: 13px",
			"height: 13px",
			"border-radius: 2px",
		).while(nativeLook),
		on(checkbox.Checked(),
			"background-color: light-dark(#0075ff, #99c8ff)",
			"border-color: light-dark(#0075ff, #99c8ff)",
			"color: light-dark(#fff, #3b3b3b)",
		).while(nativeLook),
		on(radio,
			"width: 13px",
			"height: 13px",
			"border-radius: 50%",
		).while(nativeLook),
		on(radio.Checked(),
			"border-color: light-dark(#0075ff, #99c8ff)",
			"color: light-dark(#0075ff, #99c8ff)",
		).while(nativeLook),
		onEach(subjects(checkbox.Disabled(), radio.Disabled()),
			"background-color: light-dark(#f8f8f8, #3b3b3b)",
			"border-color: light-dark(rgba(118, 118, 118, 0.3), #626262)",
		).while(nativeLook),
		on(checkbox.Checked().Disabled(),
			"background-color: light-dark(#d1d1d1, #757575)",
			"border-color: light-dark(#d1d1d1, #757575)",
			"color: light-dark(#ededed, #3b3b3b)",
		).while(nativeLook),
		on(slider.Disabled(),
			"color: light-dark(#cbcbcb, #757575)",
		),
		on(radio.Checked().Disabled(),
			"border-color: light-dark(#d1d1d1, #757575)",
			"color: light-dark(#d1d1d1, #757575)",
		).while(nativeLook),
		on(toggle,
			"width: 32px",
			"height: 18px",
			"border: 1px solid light-dark(#767676, #858585)",
			"border-radius: 9px",
			"background-color: light-dark(#efefef, #3b3b3b)",
			"color: light-dark(#767676, #858585)",
		).while(nativeLook),
		on(toggle.Checked(),
			"background-color: light-dark(#0075ff, #99c8ff)",
			"border-color: light-dark(#0075ff, #99c8ff)",
			"color: light-dark(#fff, #3b3b3b)",
		).while(nativeLook),
		on(toggle.Disabled(),
			"background-color: light-dark(#f8f8f8, #3b3b3b)",
			"border-color: light-dark(rgba(118, 118, 118, 0.3), #626262)",
			"color: light-dark(#d1d1d1, #626262)",
		).while(nativeLook),
		on(toggle.Checked().Disabled(),
			"background-color: light-dark(#d1d1d1, #757575)",
			"border-color: light-dark(#d1d1d1, #757575)",
			"color: light-dark(#f8f8f8, #3b3b3b)",
		).while(nativeLook),
	}
}

// gauges are a range, a progress and a meter, with the parts Chrome's sheet
// styles.
func gauges() []rule {
	slider := inputOf("range")
	progress := selector.Tag("progress")
	meter := selector.Tag("meter")

	return []rule{
		on(slider,
			"padding: 0",
			"border: 0",
			"background: none",
			"color: light-dark(#0075ff, #99c8ff)",
			"overflow: visible",
		),
		on(progress,
			"width: 160px",
			"height: 16px",
			"color: light-dark(#0075ff, #99c8ff)",
			"vertical-align: -0.2em",
		),
		on(meter,
			"width: 80px",
			"height: 16px",
			"vertical-align: -0.2em",
		),
		on(slider.SliderThumb(),
			"appearance: auto",
		),
		on(progress.ProgressBar(),
			"background-color: gray",
		),
		on(progress.ProgressValue(),
			"background-color: green",
		),
		on(meter.MeterBar(),
			"background: linear-gradient(to bottom, #ddd, #eee 20%, #ccc 45%, #ccc 55%, #ddd)",
		),
		on(meter.MeterOptimum(),
			"background: linear-gradient(to bottom, #ad7, #cea 20%, #7a3 45%, #7a3 55%, #ad7)",
		),
		on(meter.MeterSuboptimum(),
			"background: linear-gradient(to bottom, #fe7, #ffc 20%, #db3 45%, #db3 55%, #fe7)",
		),
		on(meter.MeterEvenLessGood(),
			"background: linear-gradient(to bottom, #f77, #fcc 20%, #d44 45%, #d44 55%, #f77)",
		),
	}
}
