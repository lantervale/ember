package style

// The sides and corners a linear gradient goes to. ToBottom is the default.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	ToTop         = GradientLine{toward: true, side: 0}
	ToRight       = GradientLine{toward: true, side: 90}
	ToLeft        = GradientLine{toward: true, side: 270}
	ToTopLeft     = GradientLine{toward: true, corner: [2]int8{-1, -1}}
	ToTopRight    = GradientLine{toward: true, corner: [2]int8{1, -1}}
	ToBottomLeft  = GradientLine{toward: true, corner: [2]int8{-1, 1}}
	ToBottomRight = GradientLine{toward: true, corner: [2]int8{1, 1}}
)

// In is the line with its colours mixed in space.
//
//go:noinline
func (l GradientLine) In(space MixSpace) GradientLine {
	l.method = mixIn(space, nil)

	return l
}

// InHue is the line with its colours mixed in the polar space, round the hue
// circle by hue.
//
//go:noinline
func (l GradientLine) InHue(space MixSpace, hue HueWay) GradientLine {
	l.method = mixIn(space, &hue)

	return l
}
