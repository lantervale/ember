//ember:token-free
package css

// imageLanguage is the language's half of background-image and mask-image:
// each layer an image read in both schemes, and the text getComputedStyle
// writes an image by, from its tree with the element's answers, its units,
// its scheme and its colour, which the engine stores beside the image it
// works out (the ruling on ember#867; written on demand after the cut,
// ember#1058).
type imageLanguage struct {
	layers layerLanguage[specifiedImage]
	text   func(x *ctx, s specifiedImage) string
}

// imageLayersLanguage is the language of the image layers: each read by readImage,
// written by imageTextOf.
func imageLayersLanguage() imageLanguage {
	return imageLanguage{
		layers: layersOf(readImage),
		text:   (*ctx).imageTextOf,
	}
}
