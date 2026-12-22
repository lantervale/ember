package css

import "github.com/lantervale/ember/ui/internal/computed"

// border-image-slice is written from its style, moving or still, as
// mask-border's is. border-image-width is written from its style while
// it moves, and as declared while still: its style keeps a calc() of a length and a
// percentage as the length alone. border-image-repeat is written from
// its style, moving or still, as mask-border's is (maskborder.go), and so
// is border-image-outset, lengths and numbers only.
var (
	_ = writes("border-image-slice", borderImageSliceText, always)
	_ = writes("border-image-width", borderImageWidthText, whileMoving)
	_ = writes("border-image-repeat", borderImageRepeatText, always)
	_ = writes(propBorderImageOutset, borderImageOutsetText, always)
)

func borderImageSliceText(s *computed.Computed) string { return imageSliceText(s.BorderImage) }

func borderImageWidthText(s *computed.Computed) string { return imageWidthsText(s.BorderImageWidth) }

func borderImageRepeatText(s *computed.Computed) string { return imageRepeatText(s.BorderImageRepeat) }

func borderImageOutsetText(s *computed.Computed) string { return imageWidthsText(s.BorderImageOutset) }

// borderImageSource is border-image-source: a picture by its address, or
// a gradient, kept as a background image's is (backgroundImage).
func borderImageSource() prop {
	return prop{
		set: func(x *ctx, v []Component) {
			img := backgroundImage(x, v)
			if isImageFunction(v[0]) {
				// A border image is cut from a picture: an image() of a
				// colour is the composed picture of that colour.
				img.Source, img.Gradient = x.imageFunctionSource(v[0]), nil
			}
			border := &x.c.OwnRare().BorderImage
			border.Source = img.Source
			border.Gradient = img.Gradient
			border.Text = img.Text
		},
		inherit: func(dst, src *computed.Computed) {
			border := &dst.OwnRare().BorderImage
			border.Source = src.BorderImage.Source
			border.Gradient = src.BorderImage.Gradient
			border.Text = src.BorderImage.Text
		},
		anim: anim{kind: discrete},
	}
}
