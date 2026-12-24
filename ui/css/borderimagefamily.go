//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// borderImageProps is the table's rows of a border image's, a mask border's
// and -webkit-mask-box-image's longhands: the source, the slice, the width,
// the outset, the repeat and the mask border's mode, each its engine's half
// met with its reader. Their texts while they move are registered by name
// (borderimage.go, maskborder.go).
func borderImageProps() map[string]prop {
	return map[string]prop{
		propBorderImageSource: borderImageSourceProp(),
		propBorderImageSlice:  borderImageSliceProp(),
		propBorderImageWidth: onElement(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().BorderImageWidth },
			readImageWidths, (*ctx).resolveImageWidths, imageWidths),
		propBorderImageRepeat: plain(
			func(c *computed.Computed) *[2]computed.ImageRepeat { return &c.OwnRare().BorderImageRepeat },
			imageRepeatsOf, flips[[2]computed.ImageRepeat](),
		),
		propMaskBoxSource: maskBoxSourceProp(),
		propMaskBoxSlice:  maskBoxSliceProp(),
		propMaskBoxWidth: onElement(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] {
				return &c.OwnRare().MaskBoxImage.Width
			},
			readImageWidths, (*ctx).resolveImageWidths, imageWidths),
		propMaskBoxOutset: onElement(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] {
				return &c.OwnRare().MaskBoxImage.Outset
			},
			readImageWidths, (*ctx).resolveImageWidths, imageWidths),
		propMaskBoxRepeat: plain(func(c *computed.Computed) *[2]computed.ImageRepeat {
			return &c.OwnRare().MaskBoxImage.Repeat
		},
			imageRepeatsOf, flips[[2]computed.ImageRepeat]()),
		propMaskBorderSource: maskBorderSourceProp(),
		propMaskBorderSlice:  maskBorderSliceProp(),
		propMaskBorderWidth: onElement(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().MaskBorder.Width },
			readImageWidths, (*ctx).resolveImageWidths, imageWidths),
		propMaskBorderOutset: onElement(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().MaskBorder.Outset },
			readImageWidths, (*ctx).resolveImageWidths, imageWidths),
		propMaskBorderRepeat: plain(func(c *computed.Computed) *[2]computed.ImageRepeat {
			return &c.OwnRare().MaskBorder.Repeat
		},
			imageRepeatsOf, flips[[2]computed.ImageRepeat]()),
		propMaskBorderMode: keyword(func(c *computed.Computed) *bool { return &c.OwnRare().MaskBorderLuminance },
			map[string]bool{kwAlpha: false, kwLuminance: true}),
		propBorderImageOutset: onElement(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().BorderImageOutset },
			readImageWidths, (*ctx).resolveImageWidths, imageWidths),
	}
}
