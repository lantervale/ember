//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// borderImageProps is the table's rows of a border image's, a mask border's
// and -webkit-mask-box-image's longhands: the source, the slice, the width,
// the outset, the repeat and the mask border's mode, the engine's half of
// each. Their texts while they move are registered by name
// (borderimage.go, maskborder.go).
func borderImageProps() map[string]engineProp {
	return map[string]engineProp{
		propBorderImageSource: borderImageSourceProp(),
		propBorderImageSlice:  borderImageSliceProp(),
		propBorderImageWidth: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().BorderImageWidth },
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		propBorderImageRepeat: describedPlain(
			func(c *computed.Computed) *[2]computed.ImageRepeat { return &c.OwnRare().BorderImageRepeat },
			flips[[2]computed.ImageRepeat](),
		).engine(),
		propMaskBoxSource: maskBoxSourceProp(),
		propMaskBoxSlice:  maskBoxSliceProp(),
		propMaskBoxWidth: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] {
				return &c.OwnRare().MaskBoxImage.Width
			},
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		propMaskBoxOutset: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] {
				return &c.OwnRare().MaskBoxImage.Outset
			},
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		propMaskBoxRepeat: describedPlain(
			func(c *computed.Computed) *[2]computed.ImageRepeat {
				return &c.OwnRare().MaskBoxImage.Repeat
			},
			flips[[2]computed.ImageRepeat](),
		).engine(),
		propMaskBorderSource: maskBorderSourceProp(),
		propMaskBorderSlice:  maskBorderSliceProp(),
		propMaskBorderWidth: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().MaskBorder.Width },
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		propMaskBorderOutset: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().MaskBorder.Outset },
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		propMaskBorderRepeat: describedPlain(
			func(c *computed.Computed) *[2]computed.ImageRepeat {
				return &c.OwnRare().MaskBorder.Repeat
			},
			flips[[2]computed.ImageRepeat](),
		).engine(),
		propMaskBorderMode: describedKeyword(
			func(c *computed.Computed) *bool { return &c.OwnRare().MaskBorderLuminance },
		).engine(),
		propBorderImageOutset: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().BorderImageOutset },
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
	}
}
