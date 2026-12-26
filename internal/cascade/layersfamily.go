package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// resolveLayerSize is one layer's size on the element, never below zero.
func (x *ctx) resolveLayerSize(s values.LayerSize) computed.BackgroundSize {
	if s.Scale != computed.ScaleNone {
		return computed.BackgroundSize{Scale: s.Scale}
	}

	return computed.BackgroundSize{
		Width:  x.resolveLength(s.Width).NotBelowZero(),
		Height: x.resolveLength(s.Height).NotBelowZero(),
	}
}

func (x *ctx) resolveAlongX(s values.AxisPosition) computed.BackgroundPosition {
	return computed.BackgroundPosition{
		X:         x.resolveLength(s.Offset),
		FromRight: s.FromEnd,
	}
}

func (x *ctx) resolveAlongY(s values.AxisPosition) computed.BackgroundPosition {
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
	sizeLayered    = layered[values.LayerSize, computed.BackgroundSize]
	positionLayers = layered[values.AxisPosition, computed.BackgroundPosition]
)

// layerProps are the longhands of a background's and a mask's layers, but for
// their images.
func layerProps() map[string]engineProp {
	return map[string]engineProp{
		computed.PropBackgroundSize: sizeLayers(func(c *computed.Computed) *[]computed.BackgroundSize {
			return &c.BackgroundSizes
		}).engine(),
		computed.PropBackgroundRepeat: stillLayers(func(c *computed.Computed) *[]computed.BackgroundRepeat {
			return &c.BackgroundRepeats
		}).engine(),
		computed.PropBackgroundAttachment: stillLayers(func(c *computed.Computed) *[]computed.BackgroundAttachment {
			return &c.BackgroundAttachments
		}).engine(),
		computed.PropBackgroundOrigin: stillLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.BackgroundOrigins
		}).engine(),
		computed.PropBackgroundClip: stillLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.BackgroundClips
		}).engine(),
		computed.PropBackgroundBlend: stillLayers(func(c *computed.Computed) *[]computed.BlendMode {
			return &c.BackgroundBlends
		}).engine(),
		computed.PropBackgroundPositionX: xLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.BackgroundPositionsX
		}).engine(),
		computed.PropBackgroundPositionY: yLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.BackgroundPositionsY
		}).engine(),

		computed.PropMaskSize: sizeLayers(func(c *computed.Computed) *[]computed.BackgroundSize {
			return &c.OwnRare().MaskSizes
		}).engine(),
		computed.PropMaskRepeat: stillLayers(func(c *computed.Computed) *[]computed.BackgroundRepeat {
			return &c.OwnRare().MaskRepeats
		}).engine(),
		computed.PropMaskOrigin: stillLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.OwnRare().MaskOrigins
		}).engine(),
		computed.PropMaskClip: stillLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.OwnRare().MaskClips
		}).engine(),
		computed.PropMaskMode: stillLayers(func(c *computed.Computed) *[]computed.MaskMode {
			return &c.OwnRare().MaskModes
		}).engine(),
		computed.PropMaskComposite: stillLayers(func(c *computed.Computed) *[]computed.MaskComposite {
			return &c.OwnRare().MaskComposites
		}).engine(),
		computed.PropMaskPositionX: xLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.OwnRare().MaskPositionsX
		}).engine(),
		computed.PropMaskPositionY: yLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.OwnRare().MaskPositionsY
		}).engine(),
	}
}

// xStart and yStart are a layer of one axis's positions at that axis's
// start, 0%, the other axis left unset as each layer of the list leaves
// it: what a list moves from where it has no layer, as from initial.
//
//nolint:gochecknoglobals // values, fixed
var (
	xStart = computed.BackgroundPosition{X: computed.TopLeft.X}
	yStart = computed.BackgroundPosition{Y: computed.TopLeft.Y}
)
