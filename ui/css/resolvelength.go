//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// resolveLength is a specified length on the element: the common value's
// ems and rems in the element's font, straight; the relative units of a value
// with maths in the element's, its math functions worked out but those over a
// percentage, kept as a Calc; and a calc-size() as its multiple of the basis's
// size plus the rest.
func (x *ctx) resolveLength(s specifiedLength) computed.Length {
	if s.Sized() != nil {
		return x.resolveCalcSize(s.Sized())
	}
	if s.Kind() != computed.Fixed && s.Kind() != computed.FitContent {
		return computed.Length{Kind: s.Kind()}
	}
	maths := s.Maths()
	if maths == nil {
		return x.resolveCommonLength(s)
	}
	d := *maths
	if d.IsFlex() {
		return computed.Length{Kind: computed.Fr, Px: float32(d.Fr)}
	}

	d = d.Absolute(x.units(&d))
	l := computed.Length{Kind: s.Kind(), IsPercent: d.HasPercent()}
	if d.HasTerms() {
		l.Px, l.IsPercent, l.Calc = computed.Finite(d.Resolve(0), computed.MaxLength), true, calcOf(d)
		return l
	}
	l.Px, l.Percent = computed.Finite(d.Value(), computed.MaxLength), computed.Finite(d.Pct, computed.MaxLength)

	return l
}

// resolveCommonLength is a sum of pixels, ems, rems and a percentage on the
// element, as Absolute then Resolve of its maths give it.
func (x *ctx) resolveCommonLength(s specifiedLength) computed.Length {
	px := s.Px()
	if s.Em() != 0 || s.Rem() != 0 {
		px += s.Em()*float64(x.em) + s.Rem()*float64(x.rem)
	}
	percent, isPercent := s.Percent()

	return computed.Length{
		Kind:      s.Kind(),
		Px:        computed.Finite(px, computed.MaxLength),
		Percent:   computed.Finite(percent, computed.MaxLength),
		IsPercent: isPercent,
	}
}

// resolveCalcSize is calc-size()'s value: its calculation's multiple of size
// and the rest, from the calculation worked at size 0 and 1, on the basis's
// size.
func (x *ctx) resolveCalcSize(s *values.CalcSize) computed.Length {
	if calculation, bends := s.Bent(); bends {
		b, kept := x.resolveLength(s.Basis()), x.resolveLength(calculation)
		return computed.Length{Kind: b.Kind, Sized: true, Calc: kept.Calc}
	}
	atZero, atOne := s.Line()
	zero, one := x.resolveLength(atZero), x.resolveLength(atOne)
	scale := one.Px - zero.Px
	rest := computed.Length{Kind: computed.Fixed, Px: zero.Px, Percent: zero.Percent, IsPercent: zero.IsPercent}
	if s.Any() {
		return rest
	}

	b := x.resolveLength(s.Basis())
	if s.Basis().Keyword() {
		b.Sized, b.Scale = true, 1
	}
	if !b.Sized {
		// a length-percentage basis is that size, worked out, and keeps
		// its kind: it interpolates with lengths alone
		return computed.Length{Kind: computed.Fixed, Sized: true, Px: scale*b.Px + rest.Px,
			Percent: scale*b.Percent + rest.Percent, IsPercent: b.IsPercent || rest.IsPercent}
	}
	if computed.KeepsCalc(b) {
		line := computed.Length{Sized: true, Px: rest.Px, Percent: rest.Percent}
		return computed.SummedSizes(b.Kind, b, line, float64(scale), 1)
	}

	return computed.Length{Kind: b.Kind, Sized: true, Scale: scale * b.Scale, Px: scale*b.Px + rest.Px,
		Percent: scale*b.Percent + rest.Percent, IsPercent: b.IsPercent || rest.IsPercent}
}
