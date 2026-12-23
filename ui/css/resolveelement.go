//ember:token-free
package css

import (
	"math"
	"unique"

	"github.com/lantervale/ember/ui/internal/computed"
)

// The specified values of readelement.go worked out on the element.

// resolveSpacing is a letter or word spacing: a length, or a percentage of
// the font size, math worked out at the font size.
func (x *ctx) resolveSpacing(s specifiedLength) computed.Spacing {
	l := x.resolveLength(s)
	if l.Calc != (unique.Handle[computed.Calc]{}) {
		return computed.Spacing{Px: l.At(x.em)}
	}

	return computed.Spacing{Px: l.Px, Percent: l.Percent}
}

// resolvePixels is a length's pixels on the element.
func (x *ctx) resolvePixels(s specifiedLength) float32 { return x.resolveLength(s).Px }

// resolveWidth is a width's pixels: a keyword's, or a length's on the
// element.
func (x *ctx) resolveWidth(s specifiedWidth) float32 {
	if s.named {
		return s.pixels
	}

	return x.resolveLength(s.length).Px
}

// resolveThickness is a decoration's thickness: none for from-font, the
// length otherwise.
func (x *ctx) resolveThickness(s specifiedThickness) computed.Length {
	if s.fromFont {
		return computed.Length{Kind: computed.None}
	}

	return x.resolveLength(s.length)
}

// resolveCorner is a corner's two radii on the element.
func (x *ctx) resolveCorner(s specifiedCorner) computed.Size[computed.Length] {
	return computed.Size[computed.Length]{Width: x.resolveLength(s[0]), Height: x.resolveLength(s[1])}
}

// resolveTabSize is a tab size: its count of spaces worked out, or its
// length's pixels.
func (x *ctx) resolveTabSize(s specifiedTabSize) computed.TabSize {
	if s.spaces {
		d := s.count
		count := computed.Finite(d.Absolute(x.units(&d)).Resolve(0), math.MaxFloat32)

		return computed.TabSize{Spaces: count}
	}

	return computed.TabSize{Px: x.resolveLength(s.length).Px, Length: true}
}

// resolvePosition is a position's two offsets on the element.
func (x *ctx) resolvePosition(s specifiedPosition) computed.BackgroundPosition {
	return computed.BackgroundPosition{X: x.resolveLength(s.x), Y: x.resolveLength(s.y),
		FromRight: s.right, FromBottom: s.bot}
}

// resolveTolerance is fit-tolerance: normal, infinite, or its length on
// the element.
func (x *ctx) resolveTolerance(s specifiedTolerance) computed.FitTolerance {
	switch {
	case s.normal:
		return computed.FitTolerance{Normal: true}
	case s.infinite:
		return computed.FitTolerance{Infinite: true}
	}

	return computed.FitTolerance{Length: x.resolveLength(s.length)}
}

// resolveLineHeight is a line height: normal, a factor of the font size, or
// pixels, math worked out at the font size and a number's result a factor.
func (x *ctx) resolveLineHeight(s specifiedLineHeight) computed.LineHeight {
	switch s.kind {
	case lineHeightNormal:
		return computed.LineHeight{Normal: true}
	case lineHeightFactor:
		return computed.LineHeight{Factor: s.factor}
	case lineHeightMath:
		d := s.math
		v := computed.Finite(d.Absolute(x.units(&d)).Resolve(float64(x.em)), math.MaxFloat32)
		if d.Type() == typeNumber {
			return computed.LineHeight{Factor: v}
		}

		return computed.LineHeight{Px: max(v, 0)}
	case lineHeightLength:
	}

	return computed.LineHeight{Px: x.resolveLength(s.length).At(x.em)}
}

// resolveNumber is a number on the element, its math worked out.
func (x *ctx) resolveNumber(d Dim) float32 {
	return computed.Finite(d.Absolute(x.units(&d)).Resolve(1), math.MaxFloat32)
}

// resolveFraction is a number on the element clamped to 0–1.
func (x *ctx) resolveFraction(d Dim) float32 {
	return float32(clamp01(float64(x.resolveNumber(d))))
}

// resolveStretch is font-stretch's percentage, math worked out on the
// element against 100 and never below 0.
func (x *ctx) resolveStretch(s specifiedStretch) float32 {
	if s.kind == stretchMath {
		d := s.math
		percent := d.Absolute(x.units(&d)).Resolve(100)

		return computed.Finite(max(percent, 0), math.MaxFloat32)
	}

	return s.percent
}

// resolveWeight is font-weight: a number, normal, bold, or a step from
// the parent's weight.
func (x *ctx) resolveWeight(s specifiedWeight) float32 {
	p := x.parent.Font.Weight
	switch s.kind {
	case weightNormal:
		return 400
	case weightBold:
		return 700
	case weightBolder:
		switch {
		case p < 350:
			return 400
		case p < 550:
			return 700
		case p < 900:
			return 900
		}

		return p
	case weightLighter:
		switch {
		case p < 100:
			return p
		case p < 550:
			return 100
		case p < 750:
			return 400
		}

		return 700
	case weightMath:
		return clampf(x.resolveNumber(s.math), 1, 1000)
	case weightNumber:
	}

	return s.number
}
