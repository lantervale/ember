package style

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// FilterFunction is one change to the colours of what is drawn, such as Grayscale or
// Blur, for Filter and BackdropFilter. It is made by name.
type FilterFunction = values.Filter

// Blur blurs, over radius: a length of 0 or more, and no percentage.
func Blur(radius Size) FilterFunction {
	return FilterFunction{
		Kind:   computed.Blur,
		Given:  true,
		Length: radius,
	}
}

// Brightness makes every colour amount times as bright: black at 0, unchanged at 1.
func Brightness(amount float64) FilterFunction {
	return filterBy(computed.Brightness, amount)
}

// Contrast draws every colour apart from the middle grey: that grey at 0, unchanged at 1.
func Contrast(amount float64) FilterFunction {
	return filterBy(computed.Contrast, amount)
}

// Grayscale takes the colours away: unchanged at 0, grey at 1 and over.
func Grayscale(amount float64) FilterFunction {
	return filterBy(computed.Grayscale, amount)
}

// HueRotate turns every colour round the hue circle.
func HueRotate(angle Angle) FilterFunction {
	return FilterFunction{
		Kind:   computed.HueRotate,
		Given:  true,
		Amount: angle,
	}
}

// Invert turns every colour into its opposite: unchanged at 0, opposite at 1 and over.
func Invert(amount float64) FilterFunction {
	return filterBy(computed.Invert, amount)
}

// FilterOpacity makes what is drawn clearer: nothing left at 0, unchanged at 1 and over.
// It is opacity() in CSS, and the property alone is Opacity.
func FilterOpacity(amount float64) FilterFunction {
	return filterBy(computed.OpacityFilter, amount)
}

// Saturate makes every colour amount times as vivid: grey at 0, unchanged at 1.
func Saturate(amount float64) FilterFunction {
	return filterBy(computed.Saturate, amount)
}

// Sepia turns the colours to browns: unchanged at 0, brown at 1 and over.
func Sepia(amount float64) FilterFunction {
	return filterBy(computed.Sepia, amount)
}

// DropShadow draws a shadow of the shape of what is drawn, its clear parts left out,
// moved x to the right and y down and blurred over blur: lengths, and no percentage. The
// shadow of the box itself is BoxShadow.
func DropShadow(x, y, blur Size, color AnyColor) FilterFunction {
	shadow := values.Shadow{
		Lengths: []Size{x, y, blur},
		Colour:  color,
	}

	return FilterFunction{
		Kind:   computed.DropShadow,
		Shadow: shadow,
	}
}

func filterBy(kind computed.FilterKind, amount float64) FilterFunction {
	return FilterFunction{
		Kind:   kind,
		Given:  true,
		Amount: values.Num(amount),
	}
}

// Filter changes the colours of an element and of all it holds, by each function in
// turn. With none it changes nothing.
//
//	style.Filter(style.Grayscale(1), style.Brightness(0.8))
func Filter(functions ...FilterFunction) Declaration {
	return declareFilters("filter", functions)
}

// BackdropFilter is Filter for what is seen through an element, behind it.
func BackdropFilter(functions ...FilterFunction) Declaration {
	return declareFilters("backdrop-filter", functions)
}

func declareFilters(property string, functions []FilterFunction) Declaration {
	if len(functions) == 0 {
		return declare[[]FilterFunction](property, []FilterFunction(nil))
	}

	return declare[[]FilterFunction](property, slices.Clone(functions))
}
