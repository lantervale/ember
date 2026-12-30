package cascade

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
)

// How the longhands of a size move: the sizes, through calc-size() where one is, the
// ratio and the tolerance of a grid's lanes.

// sizeProp is a size longhand that interpolates through calc-size(), a
// keyword as the interpolate-size of the style it moves to allows.
func sizeProp(get func(*computed.Computed) *computed.Length) engineProp {
	p := describedLength(get, sizeLength).engine()
	p.anim.lerp = func(dst, a, b *computed.Computed, t float32) bool {
		v, ok := lerpSizes(*get(a), *get(b), t, b.KeywordSizes)
		if ok {
			*get(dst) = v
		}
		return ok
	}
	p.anim.add = func(dst, a, b *computed.Computed, _ bool) bool {
		v, ok := addSizes(*get(a), *get(b), a.KeywordSizes || b.KeywordSizes)
		if ok {
			*get(dst) = v
		}
		return ok
	}

	return p
}

// lerpSizes interpolates two sizes, through calc-size() where either is one or,
// keywords allowing, a sizing keyword: both of one basis, or one a
// length-percentage. Beside a calc-size() a keyword is calc-size() of itself,
// whether keywords are allowed or not.
func lerpSizes(a, b computed.Length, t float32, keywords bool) (computed.Length, bool) {
	fixed := a.Kind == computed.Fixed && b.Kind == computed.Fixed
	if fixed || !a.Sized && !b.Sized {
		if l, ok := lerpLength(a, b, t, false); ok || fixed || !keywords {
			return l, ok
		}
	}
	basis := basisOf(a, b)
	sa, oka := asSized(a, basis)
	sb, okb := asSized(b, basis)
	if !oka || !okb {
		return a, false
	}
	if computed.KeepsCalc(sa) || computed.KeepsCalc(sb) {
		return computed.SummedSizes(basis, sa, sb, float64(1-t), float64(t)), true
	}
	return computed.Length{Kind: basis, Sized: true, Scale: lerpf(sa.Scale, sb.Scale, t),
		Px: lerpf(sa.Px, sb.Px, t), Percent: lerpf(sa.Percent, sb.Percent, t),
		IsPercent: sa.IsPercent || sb.IsPercent}, true
}

// addSizes sums two sizes, through calc-size() where either is one or,
// keywords allowing (interpolate-size: allow-keywords), a sizing keyword:
// both of one basis, or one a length-percentage. Otherwise a keyword adds
// up with nothing, as Chrome has it: the keyframe's value replaces.
func addSizes(a, b computed.Length, keywords bool) (computed.Length, bool) {
	fixed := a.Kind == computed.Fixed && b.Kind == computed.Fixed
	if fixed || !a.Sized && !b.Sized && (!keywords || !sizingKeyword(a) && !sizingKeyword(b)) {
		return addLength(a, b)
	}
	basis := basisOf(a, b)
	sa, oka := asSized(a, basis)
	sb, okb := asSized(b, basis)
	if !oka || !okb {
		return a, false
	}
	if computed.KeepsCalc(sa) || computed.KeepsCalc(sb) {
		return computed.SummedSizes(basis, sa, sb, 1, 1), true
	}

	return computed.Length{Kind: basis, Sized: true, Scale: sa.Scale + sb.Scale, Px: sa.Px + sb.Px,
		Percent: sa.Percent + sb.Percent, IsPercent: sa.IsPercent || sb.IsPercent}, true
}

// basisOf is the basis a and b move on: the keyword one of them names, else a
// length's.
func basisOf(a, b computed.Length) computed.LengthKind {
	if sizingKeyword(a) {
		return a.Kind
	}

	return b.Kind
}

// asSized is l as calc-size() of basis: a keyword its own size, a
// length-percentage no multiple of size; false where it isn't one of either, or
// is a calc-size() of a percentage, whose basis is no keyword's.
func asSized(l computed.Length, basis computed.LengthKind) (computed.Length, bool) {
	switch {
	case l.Sized && l.Kind == basis:
		return l, true
	case l.Sized && l.IsPercent:
		return l, false
	case sizingKeyword(l):
		return computed.Length{Kind: l.Kind, Sized: true, Scale: 1}, l.Kind == basis
	case l.Kind == computed.Fixed && l.Calc == computed.Length{}.Calc:
		return computed.Length{Kind: basis, Sized: true, Px: l.Px, Percent: l.Percent, IsPercent: l.IsPercent}, true
	}
	return l, false
}

// sizingKeyword reports whether l is a sizing keyword calc-size() takes as its
// basis, or calc-size() of one.
func sizingKeyword(l computed.Length) bool {
	switch l.Kind {
	case computed.Auto, computed.MinContent, computed.MaxContent, computed.Stretch:
		return true
	case computed.FitContent:
		return l.Sized || l.Px == 0 && l.Percent == 0
	case computed.Fixed, computed.Fr, computed.None:
	}
	return false
}

// ratios interpolates aspect-ratio by the logarithm of its value, as
// Chrome does: two ratios, both after auto or neither, neither
// degenerate; any other pair flips halfway. Ratios do not add.
//
//nolint:gochecknoglobals // an interpolation, fixed
var ratios = interp[computed.Ratio]{
	lerp: func(a, b computed.Ratio, t float32) (computed.Ratio, bool) {
		if a.Auto != b.Auto || degenerate(a) || degenerate(b) {
			return a, false
		}
		from := math.Log(float64(a.Value()))
		to := math.Log(float64(b.Value()))
		mixed := math.Exp(from + (to-from)*float64(t))
		return computed.Ratio{W: float32(mixed), H: 1, Auto: a.Auto}, true
	},
	equal: same[computed.Ratio],
}

// degenerate reports a ratio with a side of 0, or auto alone.
func degenerate(r computed.Ratio) bool { return r.W == 0 || r.H == 0 }

// tolerances interpolate as lengths, never below zero; normal and
// infinite flip halfway.
//
//nolint:gochecknoglobals // an interpolation, fixed
var tolerances = interp[computed.FitTolerance]{
	lerp: func(a, b computed.FitTolerance, t float32) (computed.FitTolerance, bool) {
		if a.Normal || a.Infinite || b.Normal || b.Infinite {
			return a, false
		}
		l, ok := sizeLength.lerp(a.Length, b.Length, t)
		return computed.FitTolerance{Length: l}, ok
	},
	equal: same[computed.FitTolerance],
	add: func(a, b computed.FitTolerance, accumulate bool) (computed.FitTolerance, bool) {
		if a.Normal || a.Infinite || b.Normal || b.Infinite {
			return a, false
		}
		l, ok := sizeLength.add(a.Length, b.Length, accumulate)
		return computed.FitTolerance{Length: l}, ok
	},
	hold: func(v computed.FitTolerance) computed.FitTolerance {
		v.Length = sizeLength.within(v.Length)

		return v
	},
}
