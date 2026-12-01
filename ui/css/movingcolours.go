package css

import (
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/style"
)

// The colour longhands are written from their style while they move, in
// hexadecimal as a still colour is (computedColours).
var (
	_ = writes("color", colourOf(textColorOf), whileMoving)
	_ = writes("background-color", colourOf(backgroundOf), whileMoving)
	_ = writes("border-top-color", colourOf(borderTopOf), whileMoving)
	_ = writes("border-right-color", colourOf(borderRightOf), whileMoving)
	_ = writes("border-bottom-color", colourOf(borderBottomOf), whileMoving)
	_ = writes("border-left-color", colourOf(borderLeftOf), whileMoving)
	_ = writes("outline-color", colourOf(outlineOf), whileMoving)
	_ = writes("text-decoration-color", colourOf(decorationOf), whileMoving)
	_ = writes("column-rule-color", colourOf(columnRuleOf), whileMoving)
	_ = writes("row-rule-color", colourOf(rowRuleOf), whileMoving)
	_ = writes("caret-color", autoColourOf(caretOf, caretAuto), whileMoving)
	_ = writes("accent-color", autoColourOf(accentOf, accentAuto), whileMoving)
	_ = writes("-webkit-text-stroke-color", colourOf(strokeOf), whileMoving)
	_ = writes("-webkit-text-fill-color", colourOf(textFillOf), whileMoving)
)

func textColorOf(s *style.Computed) color.Color { return s.Color }

func backgroundOf(s *style.Computed) color.Color { return s.Background }

func borderTopOf(s *style.Computed) color.Color { return s.BorderColor.Top }

func borderRightOf(s *style.Computed) color.Color { return s.BorderColor.Right }

func borderBottomOf(s *style.Computed) color.Color { return s.BorderColor.Bottom }

func borderLeftOf(s *style.Computed) color.Color { return s.BorderColor.Left }

func outlineOf(s *style.Computed) color.Color { return s.OutlineColor }

func decorationOf(s *style.Computed) color.Color { return s.TextDecoration.Color }

func columnRuleOf(s *style.Computed) color.Color { return s.ColumnRuleColor }

func rowRuleOf(s *style.Computed) color.Color { return s.RowRuleColor }

func caretOf(s *style.Computed) color.Color { return s.CaretColor }

func caretAuto(s *style.Computed) bool { return s.CaretAuto }

func accentAuto(s *style.Computed) bool { return s.AccentAuto }

func accentOf(s *style.Computed) color.Color { return s.AccentColor }

func strokeOf(s *style.Computed) color.Color { return s.TextStroke.Color }

func textFillOf(s *style.Computed) color.Color { return s.Fill() }

// colourOf writes the colour get reads, in hexadecimal.
// autoColourOf is colourOf for a colour that may be auto, written so.
func autoColourOf(get func(s *style.Computed) color.Color, auto func(s *style.Computed) bool) func(
	s *style.Computed,
) string {
	written := colourOf(get)
	return func(s *style.Computed) string {
		if auto(s) {
			return kwAuto
		}
		return written(s)
	}
}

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

// snappedChannel is v to a thousandth of a step of 255, what float32
// keeps of a channel gone to linear and back: halfway between 0 and 255
// is 127.5, rounded up, not 127.49998.
func snappedChannel(v float32) float64 {
	steps := float64(v) * 255
	kept := math.Round(steps*1000) / 1000
	return kept / 255
}
