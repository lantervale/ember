package kit

import "github.com/lantervale/ember/ui/style"

// The palette is what the kit's look is drawn from: variables, which style.Set gives
// another value on a page, a class or one element, for it and all below. A sheet
// sets them too, as --accent-color and so on.
//
// style has functions of three of these names, such as style.AccentColor. Those set a
// property; these hold a value, which style.Var reads.
//
//nolint:gochecknoglobals // made once, never changed: a variable is known by its declaration
var (
	// PanelColor is a panel's background, --panel-color.
	PanelColor = style.Custom("panel-color", style.RGBA(29, 25, 25, 0.86))

	// BorderColor is the borders', --border-color.
	BorderColor = style.Custom("border-color", style.Hex("#ad9773"))

	// LightTextColor is the text's, --light-text.
	LightTextColor = style.Custom("light-text", style.Hex("#f7efdd"))

	// MutedColor is quieter text's, and a disabled control's, --muted-color.
	MutedColor = style.Custom("muted-color", style.Hex("#b8b1a6"))

	// AccentColor is what is chosen, in focus or under the pointer, --accent-color.
	AccentColor = style.Custom("accent-color", style.Hex("#ffce76"))

	// HoverColor is a control's background under the pointer, --hover-color.
	HoverColor = style.Custom("hover-color", style.RGBA(111, 89, 63, 0.95))

	// ActiveColor is a control's background held down, --active-color.
	ActiveColor = style.Custom("active-color", style.Hex("#957345"))

	// WindowColor is a window's background, --window-color.
	WindowColor = style.Custom("window-color", style.Hex("#26221f"))

	// WindowBarColor is a window's title bar, --window-bar.
	WindowBarColor = style.Custom("window-bar", style.Hex("#2e2a26"))

	// WindowEdgeColor is a window's edge, and the thin lines of tables, dialogs and
	// thumbnails, --window-edge.
	WindowEdgeColor = style.Custom("window-edge", style.RGBA(255, 255, 255, 0.08))

	// ButtonColor is a button's background, --button-color.
	ButtonColor = style.Custom("button-color", style.RGBA(63, 53, 44, 0.95))

	// DisabledColor is a disabled control's background, --disabled-color.
	DisabledColor = style.Custom("disabled-color", style.RGBA(48, 48, 48, 0.8))

	// FontSize is the size of the kit's text, --font-size. It is set on the page's
	// root: on a class it reaches only choices, menus and tooltips.
	FontSize = style.Custom("font-size", style.Px(15))
)

// The colours of the button besides ButtonColor. Those that say what they follow are that
// colour until one is set.
//
//nolint:gochecknoglobals // as the palette
var (
	// ButtonTextColor is a button's text, --button-text-color. It follows LightTextColor.
	ButtonTextColor = style.CustomFrom("button-text-color", LightTextColor)

	// ButtonHoverColor is a button's background under the pointer, --button-hover-color.
	// It follows HoverColor.
	ButtonHoverColor = style.CustomFrom("button-hover-color", HoverColor)

	// ButtonHoverTextColor is a button's text under the pointer,
	// --button-hover-text-color. It follows AccentColor.
	ButtonHoverTextColor = style.CustomFrom("button-hover-text-color", AccentColor)

	// ButtonActiveColor is a button's background held down, --button-active-color. It
	// follows ActiveColor.
	ButtonActiveColor = style.CustomFrom("button-active-color", ActiveColor)

	// ButtonActiveTextColor is a button's text held down, --button-active-text-color. It
	// follows AccentColor.
	ButtonActiveTextColor = style.CustomFrom("button-active-text-color", AccentColor)

	// ButtonTextShadowColor is the shadow under a button's text,
	// --button-text-shadow-color.
	ButtonTextShadowColor = style.Custom("button-text-shadow-color", style.RGBA(0, 0, 0, 0.8))
)

// The colours several controls share, beside those above.
//
//nolint:gochecknoglobals // as the palette
var (
	// FieldColor is the background of a text input, a text area and a number field,
	// --field-color.
	FieldColor = style.Custom("field-color", style.RGBA(40, 33, 25, 0.95))

	// FieldHoverBorderColor is their border under the pointer,
	// --field-hover-border-color.
	FieldHoverBorderColor = style.Custom("field-hover-border-color", style.Hex("#cdb58f"))

	// DisabledBorderColor is the border of a field that is read-only or disabled, and of
	// a disabled cell of a choice, --disabled-border-color.
	DisabledBorderColor = style.Custom("disabled-border-color", style.RGBA(173, 151, 115, 0.45))

	// TrackColor is the empty part of a slider and of a progress bar, --track-color.
	TrackColor = style.Custom("track-color", style.RGBA(0, 0, 0, 0.7))

	// SelectedColor is the selected tab, and the selected item of a sidebar,
	// --selected-color.
	SelectedColor = style.Custom("selected-color", style.Hex("#4a3826"))

	// SelectedTextColor is the text of that item, --selected-text-color.
	SelectedTextColor = style.Custom("selected-text-color", style.Hex("#fff"))

	// ButtonSelectedColor is the chosen half of a switch made of buttons, as the list and
	// the grid of a file dialog, --button-selected-color.
	ButtonSelectedColor = style.Custom("button-selected-color", style.Hex("#4a423a"))

	// WellColor is the box a table or a grid of thumbnails lies in, --well-color.
	WellColor = style.Custom("well-color", style.Hex("#1f1b18"))
)

// The colours of a switch.
//
//nolint:gochecknoglobals // as the palette
var (
	// SwitchColor is the track of a switch that is off, --switch-color. On, it is
	// AccentColor.
	SwitchColor = style.Custom("switch-color", style.Hex("#3a332c"))

	// SwitchKnobColor is its knob, --switch-knob-color.
	SwitchKnobColor = style.Custom("switch-knob-color", style.Hex("#f4ede4"))
)

// The colours of a table's rows.
//
//nolint:gochecknoglobals // as the palette
var (
	// RowStripeColor is every second row of a table, --row-stripe-color.
	RowStripeColor = style.Custom("row-stripe-color", style.RGBA(255, 255, 255, 0.025))

	// RowHoverColor is a row under the pointer, --row-hover-color.
	RowHoverColor = style.Custom("row-hover-color", style.RGBA(255, 255, 255, 0.05))

	// RowSelectedColor is the selected row, --row-selected-color.
	RowSelectedColor = style.Custom("row-selected-color", style.Hex("#e0a040"))

	// RowSelectedTextColor is the text of the selected row, --row-selected-text-color.
	RowSelectedTextColor = style.Custom("row-selected-text-color", style.Hex("#2a1a08"))

	// RowDimmedTextColor is the text of a row SetDimmed greys out,
	// --row-dimmed-text-color.
	RowDimmedTextColor = style.Custom("row-dimmed-text-color", style.Hex("#6b635a"))
)

// A form's widths, set on it by SetLabelWidth and SetFieldWidth.
//
//nolint:gochecknoglobals // as the palette
var (
	labelWidth = style.Custom("label-width", style.Px(0))
	fieldWidth = style.Custom("field-width", style.Auto)
)

// The colours of the menu. Those that say what they follow are that colour until one is
// set.
//
//nolint:gochecknoglobals // as the palette
var (
	// MenuColor is a menu's background, --menu-color.
	MenuColor = style.Custom("menu-color", style.RGB(52, 48, 44))

	// MenuItemHoverColor is a menu item under the pointer, --menu-item-hover-color. It
	// follows HoverColor.
	MenuItemHoverColor = style.CustomFrom("menu-item-hover-color", HoverColor)

	// MenuItemHoverTextColor is its text, --menu-item-hover-text-color. It follows
	// AccentColor.
	MenuItemHoverTextColor = style.CustomFrom("menu-item-hover-text-color", AccentColor)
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
