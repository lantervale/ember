//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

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

// specifiedLayerSize is a layer of background-size or mask-size as declared:
// cover, contain, or a width and a height, auto where it says nothing.
type specifiedLayerSize struct {
	scale         computed.BackgroundScale
	width, height specifiedLength
}

// specifiedAxisPosition is a layer's position along one axis as declared: an
// offset from the axis's start, or from its end.
type specifiedAxisPosition struct {
	offset  specifiedLength
	fromEnd bool
}

func (x *ctx) resolveLayerSize(s specifiedLayerSize) computed.BackgroundSize {
	if s.scale != computed.ScaleNone {
		return computed.BackgroundSize{Scale: s.scale}
	}

	return computed.BackgroundSize{
		Width:  x.resolveLength(s.width),
		Height: x.resolveLength(s.height),
	}
}

func (x *ctx) resolveAlongX(s specifiedAxisPosition) computed.BackgroundPosition {
	return computed.BackgroundPosition{
		X:         x.resolveLength(s.offset),
		FromRight: s.fromEnd,
	}
}

func (x *ctx) resolveAlongY(s specifiedAxisPosition) computed.BackgroundPosition {
	return computed.BackgroundPosition{
		Y:          x.resolveLength(s.offset),
		FromBottom: s.fromEnd,
	}
}

// sizeLayers is background-size or mask-size.
func sizeLayers(get func(*computed.Computed) *[]computed.BackgroundSize) prop {
	moves := repeatable(backgroundSizes, computed.BackgroundSize{})

	return describedLayers(get, readLayerSize, (*ctx).resolveLayerSize, moves)
}

// xLayers is the position of a background's or a mask's layers along x.
func xLayers(get func(*computed.Computed) *[]computed.BackgroundPosition) prop {
	moves := repeatable(positions, xStart)

	return describedLayers(get, readAxisPosition, (*ctx).resolveAlongX, moves)
}

// yLayers is the position of a background's or a mask's layers along y.
func yLayers(get func(*computed.Computed) *[]computed.BackgroundPosition) prop {
	moves := repeatable(positions, yStart)

	return describedLayers(get, readAxisPosition, (*ctx).resolveAlongY, moves)
}

// tilingLayers is background-repeat or mask-repeat.
func tilingLayers(get func(*computed.Computed) *[]computed.BackgroundRepeat) prop {
	return stillLayers(get, readTiling)
}

// wordLayers is a longhand whose layers are each one of words.
func wordLayers[T any](get func(*computed.Computed) *[]T, words map[string]T) prop {
	return stillLayers(get, readWordOf(words))
}

// layerProps are the longhands of a background's and a mask's layers, but for
// their images.
func layerProps() map[string]prop {
	return map[string]prop{
		propBackgroundSize: sizeLayers(func(c *computed.Computed) *[]computed.BackgroundSize {
			return &c.BackgroundSizes
		}),
		propBackgroundRepeat: tilingLayers(func(c *computed.Computed) *[]computed.BackgroundRepeat {
			return &c.BackgroundRepeats
		}),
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
		}),
		propBackgroundPositionY: yLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.BackgroundPositionsY
		}),

		propMaskSize: sizeLayers(func(c *computed.Computed) *[]computed.BackgroundSize {
			return &c.OwnRare().MaskSizes
		}),
		propMaskRepeat: tilingLayers(func(c *computed.Computed) *[]computed.BackgroundRepeat {
			return &c.OwnRare().MaskRepeats
		}),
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
		}),
		propMaskPositionY: yLayers(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.OwnRare().MaskPositionsY
		}),
	}
}

//nolint:gochecknoglobals // lookup tables
var (
	layerAttachments = map[string]computed.BackgroundAttachment{
		kwScroll: computed.AttachScroll,
		kwFixed:  computed.AttachFixed,
		"local":  computed.AttachLocal,
	}
	layerOrigins = map[string]computed.BackgroundBox{
		kwPaddingBox: computed.InitialBox,
		kwBorderBox:  computed.UnderBorder,
		kwContentBox: computed.UnderContent,
	}
	layerClips = map[string]computed.BackgroundBox{
		kwBorderBox:  computed.InitialBox,
		kwPaddingBox: computed.UnderPadding,
		kwContentBox: computed.UnderContent,
		"text":       computed.UnderText,
	}
	// maskBoxes are the boxes mask-origin and mask-clip name; the border box
	// is both one's initial.
	maskBoxes = map[string]computed.BackgroundBox{
		kwBorderBox:  computed.InitialBox,
		kwPaddingBox: computed.UnderPadding,
		kwContentBox: computed.UnderContent,
		"fill-box":   computed.FillBox,
		"stroke-box": computed.StrokeBox,
		"view-box":   computed.ViewBox,
		"no-clip":    computed.NoClip,
	}
	maskModes = map[string]computed.MaskMode{
		"match-source": computed.MaskMatchSource,
		"alpha":        computed.MaskAlpha,
		"luminance":    computed.MaskLuminance,
	}
	tilings = map[string]computed.Tiling{
		kwRepeat:    computed.TileRepeat,
		"no-repeat": computed.TileNoRepeat,
		"space":     computed.TileSpace,
		kwRound:     computed.TileRound,
	}
)
