package kit

import "github.com/lantervale/ember/ui/style"

// The palette is variables, so a program's own sheet can give a page, or a part of
// one, other colours: --accent-color, and so on.
//
//nolint:gochecknoglobals // made once, never changed: a variable is known by its declaration
var (
	panelColor    = style.Custom("panel-color", style.RGBA(29, 25, 25, 0.86))
	borderColor   = style.Custom("border-color", style.Hex("#ad9773"))
	lightText     = style.Custom("light-text", style.Hex("#f7efdd"))
	mutedColor    = style.Custom("muted-color", style.Hex("#b8b1a6"))
	accentColor   = style.Custom("accent-color", style.Hex("#ffce76"))
	hoverColor    = style.Custom("hover-color", style.RGBA(111, 89, 63, 0.95))
	activeColor   = style.Custom("active-color", style.Hex("#957345"))
	windowColor   = style.Custom("window-color", style.Hex("#26221f"))
	barColor      = style.Custom("window-bar", style.Hex("#2e2a26"))
	windowEdge    = style.Custom("window-edge", style.RGBA(255, 255, 255, 0.08))
	buttonColor   = style.Custom("button-color", style.RGBA(63, 53, 44, 0.95))
	disabledColor = style.Custom("disabled-color", style.RGBA(48, 48, 48, 0.8))
	fontSize      = style.Custom("font-size", style.Px(15))
)

// A form's widths, set on it by SetLabelWidth and SetFieldWidth.
//
//nolint:gochecknoglobals // as the palette
var (
	labelWidth = style.Custom("label-width", style.Px(0))
	fieldWidth = style.Custom("field-width", style.Auto)
)

// innerRing is a ring width pixels wide inside a box, in the colour it is given.
func innerRing(width float64) func(style.AnyColor) []style.Shadow {
	return func(colour style.AnyColor) []style.Shadow {
		ring := style.Shadow{
			Spread: style.Px(width),
			Color:  colour,
			Inset:  true,
		}

		return []style.Shadow{ring}
	}
}

// formColumns is a form's two columns: its labels', at least width wide,
// and its fields', which takes the room left.
func formColumns(width style.Size) style.TrackList {
	labels := style.MinMax(width, style.TrackOf(style.MaxContent))
	fields := style.MinMax(style.Px(0), style.Fr(1))

	return style.Tracks(labels, fields)
}
