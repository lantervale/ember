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
		computed.PropBorderImageSource: borderImageSourceProp(),
		computed.PropBorderImageSlice:  borderImageSliceProp(),
		computed.PropBorderImageWidth: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().BorderImageWidth },
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		computed.PropBorderImageRepeat: describedPlain(
			func(c *computed.Computed) *[2]computed.ImageRepeat { return &c.OwnRare().BorderImageRepeat },
			flips[[2]computed.ImageRepeat](),
		).engine(),
		computed.PropMaskBoxSource: maskBoxSourceProp(),
		computed.PropMaskBoxSlice:  maskBoxSliceProp(),
		computed.PropMaskBoxWidth: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] {
				return &c.OwnRare().MaskBoxImage.Width
			},
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		computed.PropMaskBoxOutset: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] {
				return &c.OwnRare().MaskBoxImage.Outset
			},
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		computed.PropMaskBoxRepeat: describedPlain(
			func(c *computed.Computed) *[2]computed.ImageRepeat {
				return &c.OwnRare().MaskBoxImage.Repeat
			},
			flips[[2]computed.ImageRepeat](),
		).engine(),
		computed.PropMaskBorderSource: maskBorderSourceProp(),
		computed.PropMaskBorderSlice:  maskBorderSliceProp(),
		computed.PropMaskBorderWidth: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().MaskBorder.Width },
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		computed.PropMaskBorderOutset: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().MaskBorder.Outset },
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
		computed.PropMaskBorderRepeat: describedPlain(
			func(c *computed.Computed) *[2]computed.ImageRepeat {
				return &c.OwnRare().MaskBorder.Repeat
			},
			flips[[2]computed.ImageRepeat](),
		).engine(),
		computed.PropMaskBorderMode: describedKeyword(
			func(c *computed.Computed) *bool { return &c.OwnRare().MaskBorderLuminance },
		).engine(),
		computed.PropBorderImageOutset: describedOn(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().BorderImageOutset },
			(*ctx).resolveImageWidths,
			imageWidths,
		).engine(),
	}
}
