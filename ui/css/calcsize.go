package css

import (
	"fmt"
	"strconv"
	"strings"
	"unique"

	"github.com/lantervale/ember/ui/internal/computed"
)

// calc-size() (decision 0177): a size keyword's size, the size a box would take
// with it, worked on by a calculation in which size stands for it. ui reads the
// calculations whose size is a sum of a multiple of size and a length-percentage,
// and lays it out in height.

func isCalcSize(c Component) bool {
	return c.Kind == Function && strings.EqualFold(c.Text, "calc-size")
}

// calcSizeArgs is calc-size()'s basis and its calculation, without whitespace.
func calcSizeArgs(c Component) (Component, []Component, bool) {
	args := items(c.Args)
	for i, a := range args {
		if a.Kind == Comma {
			if i != 1 || i+1 >= len(args) {
				return Component{}, nil, false
			}
			return args[0], c.Args[indexAfterComma(c.Args):], true
		}
	}
	return Component{}, nil, false
}

// indexAfterComma is where the arguments after their first comma start.
func indexAfterComma(args []Component) int {
	for i, a := range args {
		if a.Kind == Comma {
			return i + 1
		}
	}
	return len(args)
}

// withSize is a calculation as a calc() with size the length px.
func withSize(calc []Component, px float64) Component {
	return Component{Token: Token{Kind: Function, Text: fnCalc}, Args: substituteSize(calc, px)}
}

func substituteSize(cs []Component, px float64) []Component {
	out := make([]Component, len(cs))
	for i, c := range cs {
		switch {
		case isWord(c, "size"):
			out[i] = Component{Token: Token{Kind: Dimension, Num: px, Unit: "px",
				Text: strconv.FormatFloat(px, 'g', -1, 64)}}
		case len(c.Args) > 0:
			c.Args = substituteSize(c.Args, px)
			out[i] = c
		default:
			out[i] = c
		}
	}
	return out
}

// bentOnSize reports a calculation that is no line through size: size in
// a math function but calc(), which only a calculation layout works out
// whole reads right.
func bentOnSize(cs []Component) bool {
	for _, c := range cs {
		if c.Kind == Function && !strings.EqualFold(c.Text, fnCalc) && mentionsSize(c.Args) {
			return true
		}
		if bentOnSize(c.Args) {
			return true
		}
	}
	return false
}

// sizeAsTerm is a calculation with size the anchor-size() of
// style.CalcSizeName, which layout answers with the basis's size.
func sizeAsTerm(cs []Component) []Component {
	out := make([]Component, len(cs))
	for i, c := range cs {
		switch {
		case isWord(c, "size"):
			out[i] = Component{Token: Token{Kind: Function, Text: computed.CalcSizeName}}
		case len(c.Args) > 0:
			c.Args = sizeAsTerm(c.Args)
			out[i] = c
		default:
			out[i] = c
		}
	}
	return out
}

// sizeTerm is the size of a calc-size() as a term of its calculation.
func sizeTerm() Dim {
	t := mathTerm{factor: 1, op: computed.CalcAnchorSize, anchor: computed.AnchorFn{Size: true,
		Name: computed.CalcSizeName}}
	return Dim{typ: typeLength, pct: true, terms: []mathTerm{t}}
}

func mentionsSize(cs []Component) bool {
	for _, c := range cs {
		if isWord(c, "size") || mentionsSize(c.Args) {
			return true
		}
	}
	return false
}

// calcSizeTerm checks calc-size(): a basis (a sizing keyword, any, a
// length-percentage or another calc-size()) and a calculation of lengths and
// percentages in which size stands for the basis's size, as Chrome 157 reads it.
func calcSizeTerm(c Component) error {
	if !isCalcSize(c) {
		return fmt.Errorf("expected calc-size(), found %q", c.String())
	}
	basis, calc, ok := calcSizeArgs(c)
	if !ok {
		return fmt.Errorf("calc-size() takes a basis and a calculation")
	}
	switch {
	case isWord(basis, "auto", kwMinContent, "max-content", kwFitContent, kwStretch):
	case isWord(basis, "any"):
		if mentionsSize(calc) {
			return fmt.Errorf("calc-size(any, …) has no size to use")
		}
	case isCalcSize(basis):
		if err := calcSizeTerm(basis); err != nil {
			return err
		}
	default:
		if err := sizeLP(basis); err != nil {
			return err
		}
	}
	return lengthPercent(withSize(calc, 1))
}

// contentCalcSize checks a flex-basis's calc-size() of content, the one
// property that takes content as its basis.
func contentCalcSize(c Component) error {
	if !isCalcSize(c) {
		return fmt.Errorf("expected calc-size(), found %q", c.String())
	}
	basis, calc, ok := calcSizeArgs(c)
	if !ok || !isWord(basis, kwContent) {
		return fmt.Errorf("calc-size() takes a basis and a calculation")
	}

	return lengthPercent(withSize(calc, 1))
}

// calcSize is calc-size()'s value: its calculation's multiple of size and the
// rest, from the calculation worked with size 0 and 1.
func (x *ctx) calcSize(c Component) computed.Length {
	basis, calc, ok := calcSizeArgs(c)
	if !ok {
		return computed.Length{}
	}
	if bentOnSize(calc) && basis.Kind == Ident && !isWord(basis, "any") {
		b := x.length(basis)
		kept := x.length(Component{Token: Token{Kind: Function, Text: fnCalc}, Args: sizeAsTerm(calc)})
		return computed.Length{Kind: b.Kind, Sized: true, Calc: kept.Calc}
	}
	zero, one := x.length(withSize(calc, 0)), x.length(withSize(calc, 1))
	scale := one.Px - zero.Px
	rest := computed.Length{Kind: computed.Fixed, Px: zero.Px, Percent: zero.Percent, IsPercent: zero.IsPercent}
	var b computed.Length
	switch {
	case isWord(basis, "any"):
		return rest
	case basis.Kind == Ident:
		b = x.length(basis)
		b.Sized, b.Scale = true, 1
	default:
		b = x.length(basis)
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

// asSized is l as calc-size() of basis: a keyword its own size when keywords
// interpolate, a length-percentage no multiple of size; false where it isn't
// one of either.
func asSized(l computed.Length, basis computed.LengthKind, keywords bool) (computed.Length, bool) {
	switch {
	case l.Sized:
		return l, l.Kind == basis
	case sizingKeyword(l):
		return computed.Length{Kind: l.Kind, Sized: true, Scale: 1}, keywords && l.Kind == basis
	case l.Kind == computed.Fixed && l.Calc == computed.Length{}.Calc:
		return computed.Length{Kind: basis, Sized: true, Px: l.Px, Percent: l.Percent, IsPercent: l.IsPercent}, true
	}
	return l, false
}

// lerpSizes interpolates two sizes, through calc-size() where either is one or,
// keywords allowing, a sizing keyword: both of one basis, or one a
// length-percentage.
func lerpSizes(a, b computed.Length, t float32, keywords bool) (computed.Length, bool) {
	if !a.Sized && !b.Sized {
		if l, ok := lerpLength(a, b, t, true); ok || !keywords {
			return l, ok
		}
	}
	basis := a.Kind
	if !a.Sized && !sizingKeyword(a) {
		basis = b.Kind
	}
	sa, oka := asSized(a, basis, keywords)
	sb, okb := asSized(b, basis, keywords)
	if !oka || !okb || !sa.Sized && !sb.Sized {
		return a, false
	}
	if keepsCalc(sa) || keepsCalc(sb) {
		return summedSizes(basis, sa, sb, float64(1-t), float64(t)), true
	}
	return computed.Length{Kind: basis, Sized: true, Scale: lerpf(sa.Scale, sb.Scale, t),
		Px: lerpf(sa.Px, sb.Px, t), Percent: lerpf(sa.Percent, sb.Percent, t),
		IsPercent: sa.IsPercent || sb.IsPercent}, true
}

// sizeProp is a size longhand that interpolates through calc-size(), a
// keyword as the interpolate-size of the style it moves to allows.
func sizeProp(get func(*computed.Computed) *computed.Length) prop {
	p := lengthField(get, sizeLength)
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

// keepsCalc reports a calc-size() that keeps its calculation whole.
func keepsCalc(l computed.Length) bool { return l.Sized && l.Calc != (computed.Length{}).Calc }

// sizeCalc is a calc-size()'s calculation as a Calc of its size: the one it
// keeps, or its line's terms.
func sizeCalc(l computed.Length) computed.Calc {
	if keepsCalc(l) {
		return l.Calc.Value()
	}
	size := computed.AnchorFn{Size: true, Name: computed.CalcSizeName}

	return computed.NewCalc([]computed.CalcStep{
		{Op: computed.CalcPush, Px: float64(l.Px), Percent: float64(l.Percent)},
		{Op: computed.CalcAnchorSize, Anchor: size},
		{Op: computed.CalcScale, Px: float64(l.Scale)},
		{Op: computed.CalcSum, N: 2},
	})
}

// summedSizes is fa times a and fb times b, calc-size()s of basis, one
// keeping its calculation: a calc-size() keeping their sum.
func summedSizes(basis computed.LengthKind, a, b computed.Length, fa, fb float64) computed.Length {
	sum := computed.SumCalcs([]computed.Calc{sizeCalc(a), sizeCalc(b)}, []float64{fa, fb})

	return computed.Length{Kind: basis, Sized: true, Calc: unique.Make(sum)}
}

// addSizes sums two sizes, through calc-size() where either is one or,
// keywords allowing (interpolate-size: allow-keywords), a sizing keyword:
// both of one basis, or one a length-percentage. Otherwise a keyword adds
// up with nothing, as Chrome has it: the keyframe's value replaces.
func addSizes(a, b computed.Length, keywords bool) (computed.Length, bool) {
	if !a.Sized && !b.Sized && (!keywords || !sizingKeyword(a) && !sizingKeyword(b)) {
		return addLength(a, b)
	}
	basis := a.Kind
	if !a.Sized && !sizingKeyword(a) {
		basis = b.Kind
	}
	sa, oka := asSized(a, basis, true)
	sb, okb := asSized(b, basis, true)
	if !oka || !okb {
		return a, false
	}
	if keepsCalc(sa) || keepsCalc(sb) {
		return summedSizes(basis, sa, sb, 1, 1), true
	}

	return computed.Length{Kind: basis, Sized: true, Scale: sa.Scale + sb.Scale, Px: sa.Px + sb.Px,
		Percent: sa.Percent + sb.Percent, IsPercent: sa.IsPercent || sb.IsPercent}, true
}
