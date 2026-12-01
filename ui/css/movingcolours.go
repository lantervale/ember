package css

import (
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/style"
)

// The colour longhands are written from their style while they move, in
// hexadecimal as a still colour is (inSRGB).
var (
	_ = writes("color", colourOf(func(s *style.Computed) color.Color { return s.Color }), whileMoving)
	_ = writes("background-color", colourOf(func(s *style.Computed) color.Color { return s.Background }), whileMoving)
	_ = writes("border-top-color", colourOf(func(s *style.Computed) color.Color { return s.BorderColor.Top }),
		whileMoving)
	_ = writes("border-right-color", colourOf(func(s *style.Computed) color.Color { return s.BorderColor.Right }),
		whileMoving)
	_ = writes("border-bottom-color", colourOf(func(s *style.Computed) color.Color { return s.BorderColor.Bottom }),
		whileMoving)
	_ = writes("border-left-color", colourOf(func(s *style.Computed) color.Color { return s.BorderColor.Left }),
		whileMoving)
	_ = writes("outline-color", colourOf(func(s *style.Computed) color.Color { return s.OutlineColor }), whileMoving)
	_ = writes("text-decoration-color", colourOf(func(s *style.Computed) color.Color { return s.TextDecoration.Color }),
		whileMoving)
	_ = writes("column-rule-color", colourOf(func(s *style.Computed) color.Color { return s.ColumnRuleColor }),
		whileMoving)
	_ = writes("row-rule-color", colourOf(func(s *style.Computed) color.Color { return s.RowRuleColor }), whileMoving)
	_ = writes("caret-color", colourOf(func(s *style.Computed) color.Color { return s.CaretColor }), whileMoving)
	_ = writes("accent-color", colourOf(func(s *style.Computed) color.Color { return s.AccentColor }), whileMoving)
	_ = writes("-webkit-text-stroke-color", colourOf(func(s *style.Computed) color.Color { return s.TextStroke.Color }),
		whileMoving)
	_ = writes("-webkit-text-fill-color", colourOf(func(s *style.Computed) color.Color { return s.Fill() }),
		whileMoving)
)

// colourOf writes the colour get reads, in hexadecimal.
func colourOf(get func(s *style.Computed) color.Color) func(s *style.Computed) string {
	return func(s *style.Computed) string {
		linear := get(s)
		srgb := linear.SRGB()
		written := Color{
			R: snappedChannel(srgb[0]),
			G: snappedChannel(srgb[1]),
			B: snappedChannel(srgb[2]),
			A: snappedChannel(linear.A),
		}
		return "#" + hexDigits(written)
	}
}

// snappedChannel is v to a thousandth of a step of 255, what float32 keeps of a
// channel gone to linear and back: halfway between 0 and 255 is 127.5,
// rounded up, not 127.49998.
func snappedChannel(v float32) float64 {
	steps := float64(v) * 255
	kept := math.Round(steps*1000) / 1000
	return kept / 255
}
