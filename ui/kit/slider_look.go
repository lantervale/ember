package kit

import "github.com/lantervale/ember/ui/selector"

func sliderLook() []rule {
	slider := selector.Class("kit-slider").Attr(selector.Attr("type").Equals("range"))

	return []rule{
		on(slider,
			"width: 160px",
			"height: 20px",
			"margin: 0",
			"background-color: rgba(0, 0, 0, 0.7)",
			"color: var(--border-color)",
			"accent-color: var(--accent-color)",
		),
		on(slider.Disabled(),
			"color: var(--muted-color)",
			"accent-color: var(--muted-color)",
		),
		on(slider.FocusVisible(),
			"outline: 2px solid var(--accent-color)",
			"outline-offset: 0",
		),
		on(slider,
			"cursor: pointer",
		),
		on(slider.Disabled(),
			"cursor: default",
		),
	}
}
