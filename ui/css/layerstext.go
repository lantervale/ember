//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// layerSizesDeclared are the layers of background-size or mask-size.
func layerSizesDeclared(sizes []specifiedLayerSize) string {
	return layersText(len(sizes), func(i int) string {
		return layerSizeDeclared(sizes[i])
	})
}

func layerSizeDeclared(s specifiedLayerSize) string {
	switch s.Scale {
	case computed.ScaleCover:
		return kwCover
	case computed.ScaleContain:
		return kwContain
	case computed.ScaleNone:
	}

	return sizeDeclared(s.Width) + " " + sizeDeclared(s.Height)
}

// axisPositionsDeclared writes the layers of a position along one axis, end
// the word of the axis's end (right, bottom): each an offset, after its end
// where it is from there, the middle center: beside an offset from an end, Chrome
// takes no percentage (right 6px 50%).
func axisPositionsDeclared(end string) func(layers []specifiedAxisPosition) string {
	middle := specifiedAxisPosition{Offset: values.NewSize(computed.Fixed, values.Pct(50))}

	return func(layers []specifiedAxisPosition) string {
		return layersText(len(layers), func(i int) string {
			if layers[i] == middle {
				return kwCenter
			}
			offset := sizeDeclared(layers[i].Offset)
			if offset == "" {
				return ""
			}
			if layers[i].FromEnd {
				return end + " " + offset
			}

			return offset
		})
	}
}

// tilingsDeclared are the layers of background-repeat or mask-repeat.
func tilingsDeclared(layers []computed.BackgroundRepeat) string {
	return layersText(len(layers), func(i int) string {
		return tilingDeclared(layers[i])
	})
}

func tilingDeclared(r computed.BackgroundRepeat) string {
	across, down := tilingWord(r.X), tilingWord(r.Y)
	if across == down {
		return across
	}

	return across + " " + down
}

func tilingWord(t computed.Tiling) string {
	for word, named := range tilings {
		if named == t {
			return word
		}
	}

	return ""
}
