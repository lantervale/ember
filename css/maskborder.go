//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

const (
	kwRound     = "round"
	kwAlpha     = "alpha"
	kwLuminance = "luminance"
)

var (
	_ = writes(computed.PropMaskBorderSlice, maskBorderSliceText, always)
	_ = writes(computed.PropMaskBorderWidth, maskBorderWidthText, always)
	_ = writes(computed.PropMaskBorderOutset, maskBorderOutsetText, always)
	_ = writes(computed.PropMaskBorderRepeat, maskBorderRepeatText, always)
	_ = writes(computed.PropMaskBorderMode, maskBorderModeText, always)
)

func maskBorderSliceText(s *computed.Computed) string { return imageSliceText(s.MaskBorder.Image) }

func maskBorderWidthText(s *computed.Computed) string { return imageWidthsText(s.MaskBorder.Width) }

func maskBorderOutsetText(s *computed.Computed) string { return imageWidthsText(s.MaskBorder.Outset) }

func maskBorderRepeatText(s *computed.Computed) string { return imageRepeatText(s.MaskBorder.Repeat) }

func maskBorderModeText(s *computed.Computed) string {
	if s.MaskBorderLuminance {
		return kwLuminance
	}
	return kwAlpha
}

// imageSliceText is a border image's slice as getComputedStyle writes
// it: its sides as few as say them, then fill.
func imageSliceText(img computed.Image) string {
	sl := img.Slice
	sides := shortSides([4]string{sliceText(sl.Top), sliceText(sl.Right), sliceText(sl.Bottom), sliceText(sl.Left)})
	if img.Fill {
		return sides + " fill"
	}
	return sides
}

// imageSliceDeclared is a slice as declared, its sides then its fill.
func imageSliceDeclared(s values.ImageSlice) string {
	return imageSliceText(computed.Image{
		Slice: s.Sides,
		Fill:  s.Fill,
	})
}

// sliceText is one side of a slice: its number, or its percentage.
func sliceText(s computed.ImageSlice) string {
	if s.Pct {
		return decimal(s.V) + "%"
	}
	return decimal(s.V)
}

// imageWidthsText is a border image's width or outset as getComputedStyle
// writes it: numbers, lengths, percentages and auto, as few as say them.
func imageWidthsText(w computed.Sides[computed.ImageWidth]) string {
	sides := [4]string{imageWidthText(w.Top), imageWidthText(w.Right), imageWidthText(w.Bottom),
		imageWidthText(w.Left)}
	return shortSides(sides)
}

// imageWidthsDeclared is a border image's widths as declared, as few as say them; ""
// when one has no text.
func imageWidthsDeclared(widths [4]values.ImageWidth) string {
	var sides [4]string
	for i, width := range widths {
		sides[i] = imageWidthDeclared(width)
		if sides[i] == "" {
			return ""
		}
	}

	return shortSides(sides)
}

// imageWidthDeclared is one side of them: auto, a number of border widths, a
// percentage or a length.
func imageWidthDeclared(width values.ImageWidth) string {
	switch {
	case width.Auto:
		return kwAuto
	case width.Math != nil:
		return numberDeclared(*width.Math)
	case width.Times:
		return decimal(width.Value)
	case width.Pct:
		return decimal(width.Value) + "%"
	default:
		return sizeDeclared(width.Length)
	}
}

func imageWidthText(w computed.ImageWidth) string {
	switch w.Kind {
	case computed.WidthAuto:
		return kwAuto
	case computed.WidthLength:
		return decimal(w.V) + "px"
	case computed.WidthPercent:
		return decimal(w.V) + "%"
	case computed.WidthMixed:
		return mixedWidthText(w)
	case computed.WidthTimes:
	}
	return decimal(w.V)
}

// mixedWidthText writes a length and a percentage together as Chrome
// does, the percentage first: calc(7% + 6px), calc(0% + 20px); one
// whose length is 0 is its percentage alone.
func mixedWidthText(w computed.ImageWidth) string {
	if w.V == 0 {
		return decimal(w.Pct) + "%"
	}
	return "calc(" + decimal(w.Pct) + "% + " + decimal(w.V) + "px)"
}

//nolint:gochecknoglobals // lookup table
var imageRepeatNames = map[computed.ImageRepeat]string{
	computed.RepeatStretch: kwStretch,
	computed.RepeatTile:    kwRepeat,
	computed.RepeatRound:   kwRound,
	computed.RepeatSpace:   "space",
}

// imageRepeatText is a border image's repeat, one word when both are one.
func imageRepeatText(r [2]computed.ImageRepeat) string {
	across := imageRepeatNames[r[0]]
	down := imageRepeatNames[r[1]]
	if across == down {
		return across
	}
	return across + " " + down
}

// shortSides is top, right, bottom and left as few as say them.
func shortSides(v [4]string) string {
	count := 4
	switch {
	case v[3] != v[1]:
	case v[2] != v[0]:
		count = 3
	case v[1] != v[0]:
		count = 2
	default:
		count = 1
	}
	return strings.Join(v[:count], " ")
}
