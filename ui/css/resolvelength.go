//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// resolveLength is a specified length on the element: the common value's
// ems and rems in the element's font, straight; the relative units of a value
// with maths in the element's, its math functions worked out but those over a
// percentage, kept as a Calc; and a calc-size() as its multiple of the basis's
// size plus the rest.
func (x *ctx) resolveLength(s specifiedLength) computed.Length {
	if s.sized != nil {
		return x.resolveCalcSize(s.sized)
	}
	if s.kind != computed.Fixed && s.kind != computed.FitContent {
		return computed.Length{Kind: s.kind}
	}
	if s.dim == nil {
		return x.resolveCommonLength(s)
	}
	d := *s.dim
	if d.IsFlex() {
		return computed.Length{Kind: computed.Fr, Px: float32(d.Fr)}
	}

	d = d.Absolute(x.units(&d))
	l := computed.Length{Kind: s.kind, IsPercent: d.HasPercent()}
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
	px := s.px
	if s.em != 0 || s.rem != 0 {
		px += s.em*float64(x.em) + s.rem*float64(x.rem)
	}

	return computed.Length{
		Kind:      s.kind,
		Px:        computed.Finite(px, computed.MaxLength),
		Percent:   computed.Finite(s.pct, computed.MaxLength),
		IsPercent: s.percent,
	}
}

// resolveCalcSize is calc-size()'s value: its calculation's multiple of size
// and the rest, from the calculation worked at size 0 and 1, on the basis's
// size.
func (x *ctx) resolveCalcSize(s *specifiedCalcSize) computed.Length {
	if s.bends {
		b, kept := x.resolveLength(s.basis), x.resolveLength(s.kept)
		return computed.Length{Kind: b.Kind, Sized: true, Calc: kept.Calc}
	}
	zero, one := x.resolveLength(s.zero), x.resolveLength(s.one)
	scale := one.Px - zero.Px
	rest := computed.Length{Kind: computed.Fixed, Px: zero.Px, Percent: zero.Percent, IsPercent: zero.IsPercent}
	if s.any {
		return rest
	}

	b := x.resolveLength(s.basis)
	if s.basis.keyword() {
		b.Sized, b.Scale = true, 1
	}
	if !b.Sized {
		// a length-percentage basis is that size, worked out, and keeps
		// its kind: it interpolates with lengths alone
		return computed.Length{Kind: computed.Fixed, Sized: true, Px: scale*b.Px + rest.Px,
			Percent: scale*b.Percent + rest.Percent, IsPercent: b.IsPercent || rest.IsPercent}
	}
	if keepsCalc(b) {
		line := computed.Length{Sized: true, Px: rest.Px, Percent: rest.Percent}
		return summedSizes(b.Kind, b, line, float64(scale), 1)
	}

	return computed.Length{Kind: b.Kind, Sized: true, Scale: scale * b.Scale, Px: scale*b.Px + rest.Px,
		Percent: scale*b.Percent + rest.Percent, IsPercent: b.IsPercent || rest.IsPercent}
}
