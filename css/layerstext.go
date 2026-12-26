//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// layerSizesDeclared are the layers of background-size or mask-size.
func layerSizesDeclared(sizes []values.LayerSize) string {
	return layersText(len(sizes), func(i int) string {
		return layerSizeDeclared(sizes[i])
	})
}

func layerSizeDeclared(s values.LayerSize) string {
	switch s.Scale {
	case computed.ScaleCover:
		return kwCover
	case computed.ScaleContain:
		return kwContain
	case computed.ScaleNone:
	}

	return sizeDeclared(s.Width) + " " + sizeDeclared(s.Height)
}

// axisPositionsDeclared writes the layers of a position along one axis, start
// and end the words of the axis's ends (left and right, top and bottom): each
// an offset after the word of the end it is from, the middle center, a
// percentage or auto from the start alone (0%), as a sheet writes them (left
// 6px center, right 6px center, 0% 0%); beside an offset from an end, Chrome
// takes no percentage (right 6px 50%).
func axisPositionsDeclared(start, end string) func(layers []values.AxisPosition) string {
	middle := values.AxisPosition{Offset: values.NewSize(computed.Fixed, values.Pct(50))}

	return func(layers []values.AxisPosition) string {
		return layersText(len(layers), func(i int) string {
			if layers[i] == middle {
				return kwCenter
			}
			offset := sizeDeclared(layers[i].Offset)
			switch {
			case offset == "":
				return ""
			case layers[i].FromEnd:
				return end + " " + offset
			case offset == kwAuto, strings.HasSuffix(offset, "%"):
				return offset
			}

			return start + " " + offset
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

// layerWordsDeclared writes layers that are each one of words, "" where one is none of
// them.
func layerWordsDeclared[T comparable](words map[string]T) func(layers []T) string {
	wordOf := keywordWriter(words)

	return func(layers []T) string {
		named := make([]string, len(layers))
		for i, layer := range layers {
			named[i] = wordOf(layer)
		}
		if slices.Contains(named, "") {
			return ""
		}

		return strings.Join(named, ", ")
	}
}

func tilingWord(t computed.Tiling) string {
	for word, named := range tilings {
		if named == t {
			return word
		}
	}

	return ""
}
