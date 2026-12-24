//ember:token-free
package css

// imageLanguage is the language's half of a longhand of images, one image or
// layers of them: the image read in both schemes, and the text
// getComputedStyle writes an image by, from its tree with the element's
// answers, its units, its scheme and its colour, which the engine stores
// beside the image it works out (the ruling on ember#867; written on demand
// after the cut, ember#1058).
type imageLanguage struct {
	image language[specifiedImage]
	text  func(x *ctx, s specifiedImage) string
}

// imagesRead is the language of a longhand whose image is read by read,
// written by imageTextOf.
func imagesRead(read language[specifiedImage]) imageLanguage {
	return imageLanguage{
		image: read,
		text:  (*ctx).imageTextOf,
	}
}

// imageLayersLanguage is the language of background-image and mask-image:
// each layer an image, readImage.
func imageLayersLanguage() imageLanguage {
	return imagesRead(reads(readImage))
}

// layers is l's image, layer by layer on the commas.
func (l imageLanguage) layers() layerLanguage[specifiedImage] {
	return layerLanguage[specifiedImage]{each: l.image.read}
}
