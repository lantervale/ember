package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/style"
)

// mask-border and its longhands, the standard -webkit-mask-box-image.
const (
	propMaskBorderSource = "mask-border-source"
	propMaskBorderSlice  = "mask-border-slice"
	propMaskBorderWidth  = "mask-border-width"
	propMaskBorderOutset = "mask-border-outset"
	propMaskBorderRepeat = "mask-border-repeat"
	propMaskBorderMode   = "mask-border-mode"
	kwRound              = "round"
	kwAlpha              = "alpha"
	kwLuminance          = "luminance"
)

var (
	_ = writes(propMaskBorderSlice, maskBorderSliceText, always)
	_ = writes(propMaskBorderWidth, maskBorderWidthText, always)
	_ = writes(propMaskBorderOutset, maskBorderOutsetText, always)
	_ = writes(propMaskBorderRepeat, maskBorderRepeatText, always)
	_ = writes(propMaskBorderMode, maskBorderModeText, always)
)

func maskBorderSliceText(s *style.Computed) string { return imageSliceText(s.MaskBorder.Image) }

func maskBorderWidthText(s *style.Computed) string { return imageWidthsText(s.MaskBorder.Width) }

func maskBorderOutsetText(s *style.Computed) string { return imageWidthsText(s.MaskBorder.Outset) }

func maskBorderRepeatText(s *style.Computed) string { return imageRepeatText(s.MaskBorder.Repeat) }

func maskBorderModeText(s *style.Computed) string {
	if s.MaskBorderLuminance {
		return kwLuminance
	}
	return kwAlpha
}

// imageSliceText is a border image's slice as getComputedStyle writes
// it: its sides as few as say them, then fill.
func imageSliceText(img style.Image) string {
	sl := img.Slice
	sides := shortSides([4]string{sliceText(sl.Top), sliceText(sl.Right), sliceText(sl.Bottom), sliceText(sl.Left)})
	if img.Fill {
		return sides + " fill"
	}
	return sides
}

// sliceText is one side of a slice: its number, or its percentage.
func sliceText(s style.ImageSlice) string {
	if s.Pct {
		return decimal(s.V) + "%"
	}
	return decimal(s.V)
}

// imageWidthsText is a border image's width or outset as getComputedStyle
// writes it: numbers, lengths, percentages and auto, as few as say them.
func imageWidthsText(w style.Sides[style.ImageWidth]) string {
	sides := [4]string{imageWidthText(w.Top), imageWidthText(w.Right), imageWidthText(w.Bottom),
		imageWidthText(w.Left)}
	return shortSides(sides)
}

func imageWidthText(w style.ImageWidth) string {
	switch w.Kind {
	case style.WidthAuto:
		return kwAuto
	case style.WidthLength:
		return decimal(w.V) + "px"
	case style.WidthPercent:
		return decimal(w.V) + "%"
	case style.WidthMixed:
		return mixedWidthText(w)
	case style.WidthTimes:
	}
	return decimal(w.V)
}

// mixedWidthText writes a length and a percentage together as Chrome
// does, the percentage first: calc(7% + 6px), calc(0% + 20px); one
// whose length is 0 is its percentage alone.
func mixedWidthText(w style.ImageWidth) string {
	if w.V == 0 {
		return decimal(w.Pct) + "%"
	}
	return "calc(" + decimal(w.Pct) + "% + " + decimal(w.V) + "px)"
}

//nolint:gochecknoglobals // lookup table
var imageRepeatNames = map[style.ImageRepeat]string{
	style.RepeatStretch: kwStretch,
	style.RepeatTile:    kwRepeat,
	style.RepeatRound:   kwRound,
	style.RepeatSpace:   "space",
}

// imageRepeatText is a border image's repeat, one word when both are one.
func imageRepeatText(r [2]style.ImageRepeat) string {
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
