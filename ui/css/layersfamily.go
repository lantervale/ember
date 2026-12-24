//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

const (
	kwScroll                 = "scroll"
	propBackgroundSize       = "background-size"
	propBackgroundRepeat     = "background-repeat"
	propBackgroundAttachment = "background-attachment"
	propBackgroundOrigin     = "background-origin"
	propBackgroundClip       = "background-clip"
	propBackgroundBlend      = "background-blend-mode"
	propMaskSize             = "mask-size"
	propMaskRepeat           = "mask-repeat"
	propMaskOrigin           = "mask-origin"
	propMaskClip             = "mask-clip"
	propMaskMode             = "mask-mode"
)

func (x *ctx) resolveLayerSize(s specifiedLayerSize) computed.BackgroundSize {
	if s.Scale != computed.ScaleNone {
		return computed.BackgroundSize{Scale: s.Scale}
	}

	return computed.BackgroundSize{
		Width:  x.resolveLength(s.Width),
		Height: x.resolveLength(s.Height),
	}
}

func (x *ctx) resolveAlongX(s specifiedAxisPosition) computed.BackgroundPosition {
	return computed.BackgroundPosition{
		X:         x.resolveLength(s.Offset),
		FromRight: s.FromEnd,
	}
}

func (x *ctx) resolveAlongY(s specifiedAxisPosition) computed.BackgroundPosition {
	return computed.BackgroundPosition{
		Y:          x.resolveLength(s.Offset),
		FromBottom: s.FromEnd,
	}
}

// sizeLayers is the engine's half of background-size or mask-size.
func sizeLayers(get func(*computed.Computed) *[]computed.BackgroundSize) sizeLayered {
	return sizeLayered{
		each:  (*ctx).resolveLayerSize,
		store: get,
		how:   repeatable(backgroundSizes, computed.BackgroundSize{}),
	}
}

// xLayers is the engine's half of the position of a background's or a mask's
// layers along x.
func xLayers(get func(*computed.Computed) *[]computed.BackgroundPosition) positionLayers {
	return positionLayers{each: (*ctx).resolveAlongX, store: get, how: repeatable(positions, xStart)}
}

// yLayers is the engine's half of the position of a background's or a mask's
// layers along y.
func yLayers(get func(*computed.Computed) *[]computed.BackgroundPosition) positionLayers {
	return positionLayers{each: (*ctx).resolveAlongY, store: get, how: repeatable(positions, yStart)}
}

// sizeLayered and positionLayers are the engine's halves of a background's or
// a mask's layer sizes, and of their positions along one axis.
type (
	sizeLayered    = layered[specifiedLayerSize, computed.BackgroundSize]
	positionLayers = layered[specifiedAxisPosition, computed.BackgroundPosition]
)

// layerProps are the longhands of a background's and a mask's layers, but for
// their images.
func layerProps() map[string]engineProp {
	return map[string]engineProp{
		propBackgroundSize: sizeLayers(func(c *computed.Computed) *[]computed.BackgroundSize {
			return &c.BackgroundSizes
		}).engine(),
		propBackgroundRepeat: stillLayers(func(c *computed.Computed) *[]computed.BackgroundRepeat {
			return &c.BackgroundRepeats
		}).engine(),
		propBackgroundAttachment: stillLayers(func(c *computed.Computed) *[]computed.BackgroundAttachment {
			return &c.BackgroundAttachments
		}).engine(),
		propBackgroundOrigin: stillLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.BackgroundOrigins
		}).engine(),
		propBackgroundClip: stillLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.BackgroundClips
		}).engine(),
		propBackgroundBlend: stillLayers(func(c *computed.Computed) *[]computed.BlendMode {
			return &c.BackgroundBlends
		}).engine(),
		propBackgroundPositionX: xLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.BackgroundPositionsX
		}).engine(),
		propBackgroundPositionY: yLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.BackgroundPositionsY
		}).engine(),

		propMaskSize: sizeLayers(func(c *computed.Computed) *[]computed.BackgroundSize {
			return &c.OwnRare().MaskSizes
		}).engine(),
		propMaskRepeat: stillLayers(func(c *computed.Computed) *[]computed.BackgroundRepeat {
			return &c.OwnRare().MaskRepeats
		}).engine(),
		propMaskOrigin: stillLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.OwnRare().MaskOrigins
		}).engine(),
		propMaskClip: stillLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.OwnRare().MaskClips
		}).engine(),
		propMaskMode: stillLayers(func(c *computed.Computed) *[]computed.MaskMode {
			return &c.OwnRare().MaskModes
		}).engine(),
		propMaskComposite: stillLayers(func(c *computed.Computed) *[]computed.MaskComposite {
			return &c.OwnRare().MaskComposites
		}).engine(),
		propMaskPositionX: xLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.OwnRare().MaskPositionsX
		}).engine(),
		propMaskPositionY: yLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.OwnRare().MaskPositionsY
		}).engine(),
	}
}
