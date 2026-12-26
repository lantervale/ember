// Package computed is the computed style: what css produces for each node and
// layout and paint read. Every value is computed: em, rem, var() and
// keywords are resolved, and only percentages (as a part of a Length) wait
// for layout's containing block. Lengths are in points (CSS px).
package computed

import "unique"

// LengthKind says how a Length sizes.
type LengthKind uint8

const (
	// Auto is the zero value, so an unset Length is auto.
	Auto LengthKind = iota
	// Fixed is Px plus Percent of the reference (calc() of px and %).
	Fixed
	MinContent
	MaxContent
	// FitContent clamps max-content to Px+Percent, fit-content(<length>);
	// with both zero it is plain fit-content.
	FitContent
	// Fr is a grid track's share, Px holding the factor.
	Fr
	// None is max-width/max-height's none.
	None
	// Stretch fills the containing block, less the box's margins.
	Stretch
)

// Ratio is aspect-ratio: W / H as written, after auto when Auto; the
// zero Ratio is auto alone.
type Ratio struct {
	W, H float32
	Auto bool
}

// Value is the ratio's width over its height, 0 for auto alone and for a
// ratio with a side of 0.
func (r Ratio) Value() float32 {
	if r.W == 0 || r.H == 0 {
		return 0
	}
	return r.W / r.H
}

// IntrinsicSize is one axis of contain-intrinsic-size: none, or a length
// when Fixed, which auto prefixes when Auto.
type IntrinsicSize struct {
	Auto  bool
	Fixed bool
	Px    float32
}

// Length is a computed length-percentage or sizing keyword.
type Length struct {
	Kind    LengthKind
	Px      float32
	Percent float32 // 0–100
	// IsPercent is set when the value had a percentage, 0% included:
	// 0% and 0px differ where the reference size is indefinite.
	IsPercent bool
	// Calc is set for a math function over percentages, min() or round()
	// say, which no Px and Percent say: Px is then its value against
	// nothing.
	Calc unique.Handle[Calc]
	// Sized is calc-size() of the sizing keyword Kind names: Scale times
	// the size that keyword gives, plus Px and Percent. Where it isn't
	// read, the length is that keyword.
	Sized bool
	// Floored is set where the property takes no negative value and only
	// the reference says whether the length is one: At is then 0 below 0.
	Floored bool
	Scale   float32
}

func Px(v float32) Length      { return Length{Kind: Fixed, Px: v} }
func Percent(v float32) Length { return Length{Kind: Fixed, Percent: v} }

// At is a Fixed length against ref, the length 100% stands for.
func (l Length) At(ref float32) float32 {
	if l.Calc != (unique.Handle[Calc]{}) {
		c := l.Calc.Value()
		return l.floor(c.At(ref))
	}
	return l.floor(l.Px + l.Percent*ref/100)
}

// floor is at, what l is against a reference, held at 0 where l is Floored.
func (l Length) floor(at float32) float32 {
	if l.Floored {
		return max(at, 0)
	}
	return at
}

// NotBelowZero is l for a property that takes no negative value, as CSS holds
// a calculation to a property's range: 0 where l is below it, Floored where
// its reference decides. A calc-size() of a keyword is left as it is: what it
// takes off is no size, and only layout knows the size it takes it off. A
// length already Floored is held where it is used, and keeps its value here.
func (l Length) NotBelowZero() Length {
	ofKeyword := l.Sized && l.Kind != Fixed

	switch {
	case ofKeyword, l.Floored:
		return l
	case l.Kind != Fixed && l.Kind != FitContent && l.Kind != Fr:
		return l
	case l.Calc != (unique.Handle[Calc]{}):
		l.Floored = true
	case l.Percent == 0:
		l.Px = max(l.Px, 0)
	case l.Px == 0:
		l.Percent = max(l.Percent, 0)
	default:
		l.Floored = l.Px < 0 || l.Percent < 0
	}
	return l
}

// Resolve is the length against a reference size, ok false when the
// length is not Fixed.
func (l Length) Resolve(ref float32) (float32, bool) {
	if l.Kind != Fixed {
		return 0, false
	}
	return l.At(ref), true
}

// Sides is one value per side, in CSS order.
type Sides[T any] struct{ Top, Right, Bottom, Left T }

// All is the same value on every side.
func All[T any](v T) Sides[T] { return Sides[T]{v, v, v, v} }

// Corners is one value per corner, in CSS order.
type Corners[T any] struct{ TopLeft, TopRight, BottomRight, BottomLeft T }

// Size is a pair of widths and heights, or columns and rows.
type Size[T any] struct{ Width, Height T }
