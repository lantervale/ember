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

// wordLayers is a longhand whose layers are each one of words, in the
// table's shape: its engine half met with its words.
func wordLayers[T any](get func(*computed.Computed) *[]T, words map[string]T) prop {
	return stillLayers(get).lateProp(layersOf(readWordOf(words)))
}

// layerProps are the longhands of a background's and a mask's layers, but for
// their images.
func layerProps() map[string]prop {
	return map[string]prop{
		propBackgroundSize: sizeLayers(func(c *computed.Computed) *[]computed.BackgroundSize {
			return &c.BackgroundSizes
		}).lateProp(layersOf(readLayerSize)),
		propBackgroundRepeat: stillLayers(func(c *computed.Computed) *[]computed.BackgroundRepeat {
			return &c.BackgroundRepeats
		}).lateProp(layersOf(readTiling)),
		propBackgroundAttachment: wordLayers(func(c *computed.Computed) *[]computed.BackgroundAttachment {
			return &c.BackgroundAttachments
		}, layerAttachments),
		propBackgroundOrigin: wordLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.BackgroundOrigins
		}, layerOrigins),
		propBackgroundClip: wordLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.BackgroundClips
		}, layerClips),
		propBackgroundBlend: wordLayers(func(c *computed.Computed) *[]computed.BlendMode {
			return &c.BackgroundBlends
		}, blendModes),
		propBackgroundPositionX: xLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.BackgroundPositionsX
		}).lateProp(layersOf(readAxisPosition).writtenAs(axisPositionsDeclared(kwRight))),
		propBackgroundPositionY: yLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.BackgroundPositionsY
		}).lateProp(layersOf(readAxisPosition).writtenAs(axisPositionsDeclared(kwBottom))),

		propMaskSize: sizeLayers(func(c *computed.Computed) *[]computed.BackgroundSize {
			return &c.OwnRare().MaskSizes
		}).lateProp(layersOf(readLayerSize)),
		propMaskRepeat: stillLayers(func(c *computed.Computed) *[]computed.BackgroundRepeat {
			return &c.OwnRare().MaskRepeats
		}).lateProp(layersOf(readTiling)),
		propMaskOrigin: wordLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.OwnRare().MaskOrigins
		}, maskBoxes),
		propMaskClip: wordLayers(func(c *computed.Computed) *[]computed.BackgroundBox {
			return &c.OwnRare().MaskClips
		}, maskBoxes),
		propMaskMode: wordLayers(func(c *computed.Computed) *[]computed.MaskMode {
			return &c.OwnRare().MaskModes
		}, maskModes),
		propMaskComposite: wordLayers(func(c *computed.Computed) *[]computed.MaskComposite {
			return &c.OwnRare().MaskComposites
		}, maskComposites),
		propMaskPositionX: xLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.OwnRare().MaskPositionsX
		}).lateProp(layersOf(readAxisPosition).writtenAs(axisPositionsDeclared(kwRight))),
		propMaskPositionY: yLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.OwnRare().MaskPositionsY
		}).lateProp(layersOf(readAxisPosition).writtenAs(axisPositionsDeclared(kwBottom))),
	}
}
