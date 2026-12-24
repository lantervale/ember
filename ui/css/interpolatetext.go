//ember:token-free
package css

import (
	"math"
	"slices"

	"github.com/lantervale/ember/internal/computed"
)

// How the longhands of a text move: its slant, its indent, the size its font is
// adjusted to and the limits of its hyphens.

const (
	// obliqueAngle is the slant of oblique given no angle, in degrees.
	obliqueAngle = 14
	// slantLimit is the furthest an oblique slants, either way.
	slantLimit = 90
)

// slantMoves is how font-style moves: a slant moves and adds by its angle,
// normal standing at 0deg, and italic flips.
func slantMoves() anim {
	return anim{
		kind: interpolated,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			from, to, ok := slantAngles(a, b)
			if !ok {
				return false
			}
			setSlant(dst, lerpf(from, to, t))

			return true
		},
		equal: func(a, b *computed.Computed) bool {
			return a.Font.Italic == b.Font.Italic && a.Font.Slant == b.Font.Slant
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			under, over, ok := slantAngles(a, b)
			if !ok {
				return false
			}
			setSlant(dst, under+over)

			return true
		},
	}
}

// slantAngles are the slants of a and b in degrees, when both move: an
// italic end flips.
func slantAngles(a, b *computed.Computed) (float32, float32, bool) {
	if a.Font.Italic && !a.Font.Slant.Oblique || b.Font.Italic && !b.Font.Slant.Oblique {
		return 0, 0, false
	}

	return a.Font.Slant.Angle, b.Font.Slant.Angle, true
}

// setSlant gives dst a slant of angle degrees, within the limit, normal
// at 0.
func setSlant(dst *computed.Computed, angle float32) {
	angle = clampf(angle, -slantLimit, slantLimit)
	if angle == 0 {
		dst.Font.Italic, dst.Font.Slant = false, computed.FontSlant{}
		return
	}
	dst.Font.Italic = true
	dst.Font.Slant = computed.FontSlant{Oblique: true, Angle: angle, Given: true}
}

// indentMoves is how text-indent moves: its length moves and adds as lengths do
// when both ends take the same keywords, and flips otherwise.
func indentMoves() anim {
	return anim{
		kind: interpolated,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			if a.IndentHanging != b.IndentHanging || a.IndentEachLine != b.IndentEachLine {
				return false
			}
			moved, ok := anyLength.lerp(a.TextIndent, b.TextIndent, t)
			if !ok {
				return false
			}
			dst.TextIndent = moved
			dst.IndentHanging, dst.IndentEachLine = a.IndentHanging, a.IndentEachLine

			return true
		},
		equal: func(a, b *computed.Computed) bool {
			return a.TextIndent == b.TextIndent && a.IndentHanging == b.IndentHanging &&
				a.IndentEachLine == b.IndentEachLine
		},
		add: func(dst, a, b *computed.Computed, accumulate bool) bool {
			if a.IndentHanging != b.IndentHanging || a.IndentEachLine != b.IndentEachLine {
				return false
			}
			sum, ok := anyLength.add(a.TextIndent, b.TextIndent, accumulate)
			if !ok {
				return false
			}
			dst.TextIndent = sum
			dst.IndentHanging, dst.IndentEachLine = a.IndentHanging, a.IndentEachLine

			return true
		},
	}
}

// sizeAdjusts interpolate and add the numbers of one metric; none, or
// two metrics, flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var sizeAdjusts = interp[computed.FontSizeAdjust]{
	lerp: func(a, b computed.FontSizeAdjust, t float32) (computed.FontSizeAdjust, bool) {
		if !a.Set || !b.Set || a.Metric != b.Metric {
			return a, false
		}
		a.Value = max(lerpf(a.Value, b.Value, t), 0)
		return a, true
	},
	equal: same[computed.FontSizeAdjust],
	add: func(a, b computed.FontSizeAdjust, _ bool) (computed.FontSizeAdjust, bool) {
		if !a.Set || !b.Set || a.Metric != b.Metric {
			return b, false
		}
		a.Value += b.Value
		return a, true
	},
}

// hyphenCharsMoving interpolates the limits one by one as integers, when
// each is a number in both or auto in both.
//
//nolint:gochecknoglobals // an interpolation, fixed
var hyphenCharsMoving = interp[computed.HyphenChars]{
	lerp: func(a, b computed.HyphenChars, t float32) (computed.HyphenChars, bool) {
		moved := computed.HyphenChars{Count: 3}
		for i := range moved.Limits {
			from, to := a.Limits[i], b.Limits[i]
			if from.Auto != to.Auto {
				return a, false
			}
			moved.Limits[i] = computed.HyphenLimit{Auto: from.Auto, N: roundInt(lerpf(float32(from.N), float32(to.N), t))}
		}
		return moved.Unsaid(), true
	},
	equal: same[computed.HyphenChars],
}

// hyphenLinesMoving interpolates a number of lines as an integer; no-limit
// flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var hyphenLinesMoving = interp[computed.HyphenLines]{
	lerp: func(a, b computed.HyphenLines, t float32) (computed.HyphenLines, bool) {
		if a.NoLimit || b.NoLimit {
			return a, false
		}
		n := max(roundInt(lerpf(float32(a.N), float32(b.N), t)), 0)
		return computed.HyphenLines{N: n}, true
	},
	equal: same[computed.HyphenLines],
}

// roundInt is v to the nearest integer, halves up, as CSS rounds an
// interpolated integer.
func roundInt(v float32) int {
	return int(math.Floor(float64(v) + 0.5))
}

// baselineShiftMoving moves a length as lengths do, and adds lengths;
// a keyword flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var baselineShiftMoving = interp[computed.BaselineShift]{
	lerp: func(a, b computed.BaselineShift, t float32) (computed.BaselineShift, bool) {
		if a.Word != "" || b.Word != "" {
			return a, false
		}
		moved, ok := anyLength.lerp(a.Length, b.Length, t)

		return computed.BaselineShift{Length: moved}, ok
	},
	equal: same[computed.BaselineShift],
	add: func(a, b computed.BaselineShift, accumulate bool) (computed.BaselineShift, bool) {
		if a.Word != "" || b.Word != "" {
			return a, false
		}
		sum, ok := anyLength.add(a.Length, b.Length, accumulate)

		return computed.BaselineShift{Length: sum}, ok
	},
}

// fontVariationsMoving moves each axis's value as a number when both ends
// set the same axes; other ends flip. Adding sums the axes of ends that
// set the same ones; otherwise the added end replaces the one beneath.
//
//nolint:gochecknoglobals // an interpolation, fixed
var fontVariationsMoving = interp[[]computed.FontVariation]{
	lerp: func(a, b []computed.FontVariation, t float32) ([]computed.FontVariation, bool) {
		return axesWise(a, b, func(x, y float32) float32 { return lerpf(x, y, t) })
	},
	equal: slices.Equal[[]computed.FontVariation],
	add: func(under, over []computed.FontVariation, _ bool) ([]computed.FontVariation, bool) {
		sum, ok := axesWise(under, over, func(x, y float32) float32 { return x + y })
		if !ok {
			return over, true
		}

		return sum, true
	},
}

// axesWise combines the values of a and b axis by axis, when both set
// the same axes, sorted by tag as they compute.
func axesWise(a, b []computed.FontVariation, combine func(x, y float32) float32) ([]computed.FontVariation, bool) {
	if len(a) == 0 || len(a) != len(b) {
		return nil, false
	}
	out := make([]computed.FontVariation, len(a))
	for i := range a {
		if a[i].Tag != b[i].Tag {
			return nil, false
		}
		value := computed.Finite(float64(combine(a[i].Value, b[i].Value)), math.MaxFloat32)
		out[i] = computed.FontVariation{Tag: a[i].Tag, Value: value}
	}

	return out, true
}

// palettesMoving moves one palette into another through a palette-mix()
// of the two in oklab; past either end it is that end's palette.
//
//nolint:gochecknoglobals // an interpolation, fixed
var palettesMoving = interp[string]{
	lerp: func(a, b string, t float32) (string, bool) {
		switch {
		case t <= 0:
			return a, true
		case t >= 1:
			return b, true
		}

		return mixedPalettes(a, b, roundPercent(float64(t)*100)), true
	},
	equal: same[string],
}

// mixedPalettes is the palette-mix() of a and b with toB percent of b, as a
// computed font-palette holds it: two halves go unsaid.
func mixedPalettes(a, b string, toB float64) string {
	a, b = paletteWord(a), paletteWord(b)
	if float32(toB) == 50 {
		return "palette-mix(" + a + ", " + b + ")"
	}
	ofA := computed.Decimal(float32(100 - toB))
	ofB := computed.Decimal(float32(toB))

	return "palette-mix(" + a + " " + ofA + "%, " + b + " " + ofB + "%)"
}

// roundPercent is a percentage to the thousandth, the float32 noise of
// a progress taken off.
func roundPercent(pct float64) float64 {
	return math.Round(pct*1000) / 1000
}

// paletteWord is a computed palette as palette-mix() names it.
func paletteWord(palette string) string {
	if palette == "" {
		return computed.WordNormal
	}

	return palette
}
