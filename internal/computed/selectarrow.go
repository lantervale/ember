package computed

// SelectArrowSource is the select's chevron, a 10×6 PNG, as the address its
// rule names: a data: address, so the picture travels with the sheet and no
// Document has to be given it.
const SelectArrowSource = "data:image/png;base64," +
	"iVBORw0KGgoAAAANSUhEUgAAAAoAAAAGCAYAAAD68A/GAAAANElEQVR42mMIDQ39D8VJQMyAhp" +
	"Ng8gxICtEVJyHLYQhA+RhiWHVjs4UBl1XoTsHpeHTPAQD28V0F+1IY0AAAAABJRU5ErkJggg=="

// SelectArrow is the layer that draws the chevron of a select whose background the page
// wrote over, where the default's rule puts it: by the end of its line.
func SelectArrow(direction Direction) BackgroundLayer {
	const margin = 6

	return BackgroundLayer{
		Image:  Image{Source: SelectArrowSource},
		Repeat: NoRepeat,
		Position: BackgroundPosition{
			X:         Px(margin),
			Y:         Percent(50),
			FromRight: direction != RTL,
		},
	}
}
