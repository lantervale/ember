package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// readLayerSize reads a layer of background-size or mask-size.
func readLayerSize(v []Component) (specifiedLayerSize, bool) {
	v = items(v)
	switch {
	case len(v) == 0:
		return specifiedLayerSize{}, false
	case isWord(v[0], kwCover):
		return specifiedLayerSize{Scale: computed.ScaleCover}, true
	case isWord(v[0], kwContain):
		return specifiedLayerSize{Scale: computed.ScaleContain}, true
	}

	width, ok := readLength(v[0])
	if len(v) == 1 {
		return specifiedLayerSize{Width: width}, ok
	}
	height, heightOK := readLength(v[1])

	return specifiedLayerSize{Width: width, Height: height}, ok && heightOK
}

// readAxisPosition reads a layer's position along one axis: an edge, an end
// edge and an offset from it, or an offset from the start.
func readAxisPosition(v []Component) (specifiedAxisPosition, bool) {
	v = items(v)
	if len(v) == 0 {
		return specifiedAxisPosition{}, false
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

	return specifiedAxisPosition{Offset: read, FromEnd: fromEnd}, ok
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

// stillLayers is a longhand of layers that need nothing of the element and
// flip halfway when animated.
func stillLayers[T any](get func(*computed.Computed) *[]T, read func(v []Component) (T, bool)) prop {
	asRead := func(_ *ctx, layer T) T { return layer }

	return describedLayers(get, read, asRead, flips[[]T]())
}
