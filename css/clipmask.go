//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

var (
	_ = writes("clip", clipText, always)
	_ = writes(computed.PropMaskPositionX, maskPositionXText, always)
	_ = writes(computed.PropMaskPositionY, maskPositionYText, always)
	_ = writesShorthand(computed.PropMaskPosition, maskPositionText)
)

func clipText(s *computed.Computed) string { return clipRectValue(s.Clip) }

// clipRectValue is clip as getComputedStyle writes it: auto, or rect() of
// its four edges, each in pixels or auto.
func clipRectValue(c computed.ClipRect) string {
	if !c.Set {
		return kwAuto
	}
	edges := []string{
		clipEdgeText(c.Edges.Top, c.Auto.Top),
		clipEdgeText(c.Edges.Right, c.Auto.Right),
		clipEdgeText(c.Edges.Bottom, c.Auto.Bottom),
		clipEdgeText(c.Edges.Left, c.Auto.Left),
	}
	return "rect(" + strings.Join(edges, ", ") + ")"
}

func clipEdgeText(v float32, auto bool) string {
	if auto {
		return kwAuto
	}
	return decimal(v) + "px"
}

// maskPositionXText is -webkit-mask-position-x as getComputedStyle writes
// it: each layer's offset from the left, one from the right as 100% less
// it.
func maskPositionXText(s *computed.Computed) string {
	offsets := make([]string, len(s.MaskPositionsX))
	for i, p := range s.MaskPositionsX {
		offsets[i] = edgeOffsetText(p.X, p.FromRight)
	}
	return strings.Join(offsets, ", ")
}

func maskPositionYText(s *computed.Computed) string {
	offsets := make([]string, len(s.MaskPositionsY))
	for i, p := range s.MaskPositionsY {
		offsets[i] = edgeOffsetText(p.Y, p.FromBottom)
	}
	return strings.Join(offsets, ", ")
}

// edgeOffsetText is an offset from the start edge, or from the end one
// when fromEnd, written from the start: 100% less it.
func edgeOffsetText(l computed.Length, fromEnd bool) string {
	if !fromEnd {
		return lengthValue(l)
	}
	if l.IsPercent && l.Px == 0 {
		return decimal(100-l.Percent) + "%"
	}
	return lengthPercentValue(-l.Px, 100-l.Percent, true)
}

// maskPositionText is mask-position from its longhands: each layer's x
// and y, the layers by commas; "" when they hold as many layers no more.
func maskPositionText(v []string) string {
	xs := strings.Split(v[0], ", ")
	ys := strings.Split(v[1], ", ")
	if len(xs) != len(ys) {
		return ""
	}
	layers := make([]string, len(xs))
	for i := range xs {
		layers[i] = xs[i] + " " + ys[i]
	}
	return strings.Join(layers, ", ")
}
