package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	shortBackgroundPosition = "background-position"
	propBackgroundPositionX = "background-position-x"
	propBackgroundPositionY = "background-position-y"
	kwXStart                = "x-start"
	kwXEnd                  = "x-end"
	kwYStart                = "y-start"
	kwYEnd                  = "y-end"
	kwCover                 = "cover"
)

// isXSide and isYSide are the edges of background-position-x and -y:
// those of the axis, and its start and end, taken as its left and right
// or top and bottom.
func isXSide(c Component) bool { return isXEdge(c) || isWord(c, kwXStart, kwXEnd) }
func isYSide(c Component) bool { return isYEdge(c) || isWord(c, kwYStart, kwYEnd) }

// xStart and yStart are a layer of one axis's positions at that axis's
// start, 0%, the other axis left unset as each layer of the list leaves
// it: what a list moves from where it has no layer, as from initial.
//
//nolint:gochecknoglobals // values, fixed
var (
	xStart = computed.BackgroundPosition{X: computed.TopLeft.X}
	yStart = computed.BackgroundPosition{Y: computed.TopLeft.Y}
)

func backgroundPositionProps() map[string]prop {
	xs := func(c *computed.Computed) *[]computed.BackgroundPosition { return &c.BackgroundPositionsX }
	ys := func(c *computed.Computed) *[]computed.BackgroundPosition { return &c.BackgroundPositionsY }
	alongX := func(x *ctx, v []Component) computed.BackgroundPosition {
		at, end := x.positionAxis(v)
		return computed.BackgroundPosition{X: at, FromRight: end}
	}
	alongY := func(x *ctx, v []Component) computed.BackgroundPosition {
		at, end := x.positionAxis(v)
		return computed.BackgroundPosition{Y: at, FromBottom: end}
	}

	return map[string]prop{
		propBackgroundPositionX: layered(xs, alongX, repeatable(positions, xStart)),
		propBackgroundPositionY: layered(ys, alongY, repeatable(positions, yStart)),
	}
}

// axisText is one layer's offset along an axis as getComputedStyle writes
// it: from the axis's start, an offset from its end made one, so that
// right 10px reads calc(100% - 10px).
func axisText(at computed.Length, fromEnd bool) string {
	return lengthValue(fromStart(at, fromEnd))
}

// layersText is each of n layers written by write, a comma apart.
func layersText(n int, write func(i int) string) string {
	parts := make([]string, n)
	for i := range n {
		parts[i] = write(i)
	}
	return strings.Join(parts, ", ")
}

func backgroundPositionXText(s *computed.Computed) string {
	xs := s.BackgroundPositionsX
	return layersText(max(len(xs), 1), func(i int) string {
		p := layerAt(xs, i)
		return axisText(p.X, p.FromRight)
	})
}

func backgroundPositionYText(s *computed.Computed) string {
	ys := s.BackgroundPositionsY
	return layersText(max(len(ys), 1), func(i int) string {
		p := layerAt(ys, i)
		return axisText(p.Y, p.FromBottom)
	})
}

// layerAt is layer i of positions, the top left where it has none.
func layerAt(positions []computed.BackgroundPosition, i int) computed.BackgroundPosition {
	if i < len(positions) {
		return positions[i]
	}
	return computed.TopLeft
}

// backgroundPositionText writes background-position from its longhands'
// lists: each layer's x then y, as many layers as the longer list.
func backgroundPositionText(values []string) string {
	xs := strings.Split(values[0], ", ")
	ys := strings.Split(values[1], ", ")
	n := max(len(xs), len(ys))
	return layersText(n, func(i int) string {
		return xs[i%len(xs)] + " " + ys[i%len(ys)]
	})
}

// backgroundSizeText is background-size as getComputedStyle writes it:
// cover or contain, else both sides, auto alone for two autos.
func backgroundSizeText(s *computed.Computed) string {
	sizes := s.BackgroundSizes
	return layersText(max(len(sizes), 1), func(i int) string {
		var size computed.BackgroundSize
		if i < len(sizes) {
			size = sizes[i]
		}
		switch size.Scale {
		case computed.ScaleCover:
			return kwCover
		case computed.ScaleContain:
			return kwContain
		case computed.ScaleNone:
		}
		width := lengthValue(size.Width)
		height := lengthValue(size.Height)
		if width == "" || height == "" {
			return ""
		}
		if width == kwAuto && height == kwAuto {
			return kwAuto
		}
		return width + " " + height
	})
}

// objectPositionText is object-position as getComputedStyle writes it:
// each axis an offset from its start, as background-position's layers.
func objectPositionText(s *computed.Computed) string {
	p := s.ObjectPosition
	return axisText(p.X, p.FromRight) + " " + axisText(p.Y, p.FromBottom)
}

var (
	_ = writes("object-position", objectPositionText, always)
	_ = writes(propBackgroundPositionX, backgroundPositionXText, always)
	_ = writes(propBackgroundPositionY, backgroundPositionYText, always)
	_ = writes("background-size", backgroundSizeText, always)
	_ = writesShorthand(shortBackgroundPosition, backgroundPositionText)
)
