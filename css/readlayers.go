package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The words of a background's and a mask's layers.
//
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

// readLayerSize reads a layer of background-size or mask-size.
func readLayerSize(v []Component) (values.LayerSize, bool) {
	v = items(v)
	switch {
	case len(v) == 0:
		return values.LayerSize{}, false
	case isWord(v[0], kwCover):
		return values.LayerSize{Scale: computed.ScaleCover}, true
	case isWord(v[0], kwContain):
		return values.LayerSize{Scale: computed.ScaleContain}, true
	}

	width, ok := readLength(v[0])
	if len(v) == 1 {
		return values.LayerSize{Width: width}, ok
	}
	height, heightOK := readLength(v[1])

	return values.LayerSize{Width: width, Height: height}, ok && heightOK
}

// readAxisPosition reads a layer's position along one axis: an edge, an end
// edge and an offset from it, or an offset from the start.
func readAxisPosition(v []Component) (values.AxisPosition, bool) {
	v = items(v)
	if len(v) == 0 {
		return values.AxisPosition{}, false
	}

	offset, fromEnd := v[0], false
	switch {
	case len(v) == 2:
		offset, fromEnd = v[1], isWord(v[0], kwRight, kwBottom, kwXEnd, kwYEnd)
	case isWord(v[0], kwCenter):
		offset = fifty
	case isWord(v[0], kwRight, kwBottom, kwXEnd, kwYEnd):
		offset = hundredPct
	case isWord(v[0], kwLeft, kwTop, kwXStart, kwYStart):
		offset = zeroPct
	}
	read, ok := readLength(offset)

	return values.AxisPosition{Offset: read, FromEnd: fromEnd}, ok
}

// readTiling reads a layer of background-repeat or mask-repeat: how the
// picture fills each axis.
func readTiling(v []Component) (computed.BackgroundRepeat, bool) {
	v = items(v)
	if len(v) == 0 {
		return computed.BackgroundRepeat{}, false
	}

	first := strings.ToLower(v[0].Text)
	switch {
	case len(v) == 2:
		x, okX := tilings[first]
		y, okY := tilings[strings.ToLower(v[1].Text)]

		return computed.BackgroundRepeat{X: x, Y: y}, okX && okY
	case first == "repeat-x":
		return computed.BackgroundRepeat{X: computed.TileRepeat, Y: computed.TileNoRepeat}, true
	case first == "repeat-y":
		return computed.BackgroundRepeat{X: computed.TileNoRepeat, Y: computed.TileRepeat}, true
	}
	both, ok := tilings[first]

	return computed.BackgroundRepeat{X: both, Y: both}, ok
}

// readWordOf reads a value of one of words.
func readWordOf[T any](words map[string]T) func(v []Component) (T, bool) {
	return func(v []Component) (T, bool) {
		v = items(v)
		if len(v) == 0 {
			var none T
			return none, false
		}
		value, ok := words[strings.ToLower(v[0].Text)]

		return value, ok
	}
}
