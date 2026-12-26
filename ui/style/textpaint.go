package style

// TextFillColor is the colour an element's letters are filled with, CurrentColor
// unless given: Transparent shows the background clipped to them (BackgroundText).
// Lines on the text keep its Color. What the element holds inherits it. It is
// -webkit-text-fill-color in CSS.
func TextFillColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("-webkit-text-fill-color", value)
}

// TextStrokeWidth is the thickness of the line drawn along the edge of an element's
// letters, half of it inside them: a length of 0 or more, never a percentage. What
// the element holds inherits it. It is -webkit-text-stroke-width in CSS.
func TextStrokeWidth[V BorderWidthValue](value V) Declaration {
	return declareFrom("-webkit-text-stroke-width", value, borderWidthOf)
}

// TextStrokeColor is the colour of the line TextStrokeWidth draws, CurrentColor unless
// given. What the element holds inherits it. It is -webkit-text-stroke-color in CSS.
func TextStrokeColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("-webkit-text-stroke-color", value)
}
