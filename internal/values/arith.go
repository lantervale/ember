package values

import (
	"math"
	"slices"

	"github.com/lantervale/ember/internal/computed"
)

// Add is d plus o, or minus o for sign -1; false when their types can't
// be added, a flex value among them.
func (d Dim) Add(o Dim, sign float64) (Dim, bool) {
	typ, ok := Unify(d.typ, o.typ)
	if !ok {
		return Dim{}, false
	}
	sum := Dim{
		Num: d.Num + sign*o.Num, Px: d.Px + sign*o.Px, Pct: d.Pct + sign*o.Pct,
		Em: d.Em + sign*o.Em, Rem: d.Rem + sign*o.Rem, Deg: d.Deg + sign*o.Deg,
		rel: d.rel | o.rel, typ: typ, pct: d.pct || o.pct,
	}
	if sum.rel != 0 {
		for i := range sum.Rel {
			sum.Rel[i] = d.Rel[i] + sign*o.Rel[i]
		}
	}
	if len(d.terms)+len(o.terms) > 0 {
		sum.terms = append(slices.Clone(d.terms), o.Scale(sign).terms...)
	}

	return sum, true
}

// Scale is d times f. A part d doesn't have stays 0 when f is infinite,
// but a d that is 0 throughout is NaN times infinity or NaN.
func (d Dim) Scale(f float64) Dim {
	finite := !math.IsInf(f, 0) && !math.IsNaN(f)
	if v, known := d.Constant(); known && v == 0 && !finite {
		return Of(d.typ, math.NaN())
	}
	mul := func(v float64) float64 {
		if v == 0 && !finite {
			return v
		}
		return v * f
	}
	out := Dim{Num: mul(d.Num), Px: mul(d.Px), Pct: mul(d.Pct), Em: mul(d.Em), Rem: mul(d.Rem), Fr: mul(d.Fr),
		Deg: mul(d.Deg), rel: d.rel, typ: d.typ, pct: d.pct}
	if d.rel != 0 {
		for i := range d.Rel {
			out.Rel[i] = mul(d.Rel[i])
		}
	}
	if len(d.terms) > 0 {
		out.terms = slices.Clone(d.terms)
		for i := range out.terms {
			out.terms[i].factor *= f
		}
	}

	return out
}

// Multiply is d times o, or divided by o, worked out at once when it can
// be; false for a flex value.
func (d Dim) Multiply(o Dim, divide bool) (Dim, bool) {
	if d.typ.flex || o.typ.flex {
		return Dim{}, false
	}
	sign, op := int8(1), computed.CalcMul
	if divide {
		sign, op = -1, computed.CalcDiv
	}
	typ := d.typ.Times(o.typ, sign)
	if scaled, ok := scaledProduct(op, []Dim{d, o}); ok {
		return scaled, true
	}

	return Node(op, typ, d, o), true
}

// factor is what multiplying by d scales a value by, or dividing by it;
// false where d is no number known yet.
func (d Dim) factor(divide bool) (float64, bool) {
	v, known := d.Constant()
	if !known || d.typ != Number {
		return 0, false
	}
	if divide {
		return 1 / v, true
	}

	return v, true
}

// scalesBy reports whether each part of d may be scaled by f alone. An
// infinite f over a sum with a channel's name in it may not: the parts
// would be infinities of both signs, NaN once the channel is bound, where
// the sum has a sign of its own.
func (d Dim) scalesBy(f float64) bool {
	finite := !math.IsInf(f, 0) && !math.IsNaN(f)

	return finite || !d.waitsForChannel()
}

// Node is op over args, of type typ: worked out at once when every
// argument is known, a term otherwise.
func Node(op computed.CalcOp, typ Type, args ...Dim) Dim {
	vals := make([]float64, len(args))
	known := true
	for i, a := range args {
		vals[i], known = a.Constant()
		if !known {
			break
		}
	}
	if known {
		return Of(typ, op.Apply(vals))
	}
	out := Dim{terms: []term{{factor: 1, op: op, args: args}}, typ: typ}
	for _, a := range args {
		out.rel |= a.rel
		out.pct = out.pct || a.pct
	}

	return out
}

// Absolute resolves the relative units against u, leaving Px and Pct,
// and works out each math function no percentage is in.
func (d Dim) Absolute(u *Units) Dim {
	if d.Em != 0 || d.Rem != 0 {
		d.Px += d.Em*u.Em + d.Rem*u.Rem
		d.Em, d.Rem = 0, 0
	}
	if d.rel != 0 {
		for i, n := range d.Rel {
			if n != 0 {
				d.Px += n * u.Rel[i]
			}
		}
		d.Rel, d.rel = [RelUnits]float64{}, 0
	}
	if len(d.terms) == 0 {
		return d
	}
	d = d.drawn(u.Random)

	return d.folded(func(a Dim) Dim { return a.Absolute(u) })
}

// drawn is d with each random() term's key answered by random, at any
// depth: the term then keeps its number alone. A nil random leaves every
// key waiting.
func (d Dim) drawn(random RandomSource) Dim {
	if random == nil || len(d.terms) == 0 {
		return d
	}
	terms := make([]term, len(d.terms))
	for i, t := range d.terms {
		if t.random != nil && t.random.Key != "" {
			t.random = &Random{N: random.RandomNumber(t.random.Key)}
		}
		args := make([]Dim, len(t.args))
		for j, a := range t.args {
			args[j] = a.drawn(random)
		}
		t.args = args
		terms[i] = t
	}
	d.terms = terms

	return d
}

// Resolve returns d against basis, what 100% stands for, NaN and
// infinities left as they are. The relative units must be resolved
// first (Absolute).
func (d Dim) Resolve(basis float64) float64 {
	v := d.Value()
	if d.Pct != 0 {
		v += d.Pct * basis / 100
	}
	for _, t := range d.terms {
		if t.name != "" {
			continue // a channel's name not bound stands for 0
		}
		vals := make([]float64, len(t.args))
		for i, a := range t.args {
			vals[i] = a.Resolve(basis)
		}
		if isAnchor(t.op) {
			if len(vals) > 0 {
				v += t.factor * vals[0]
			}
			continue
		}
		if t.op == computed.CalcRandom {
			if t.random != nil && t.random.Key == "" {
				v += t.factor * randomValue(t.random.N, vals)
			}
			continue
		}
		v += t.factor * t.op.Apply(vals)
	}

	return v
}

// Bind is d with each channel's name made the number names gives it, at
// any depth, and the terms this leaves with every argument known worked
// out.
func (d Dim) Bind(names map[string]float64) Dim {
	if len(d.terms) == 0 {
		return d
	}
	bound := d
	bound.terms = nil
	for _, t := range d.terms {
		if t.name != "" {
			bound.addValue(t.factor * names[t.name])
			continue
		}
		bound.terms = append(bound.terms, t)
	}

	return bound.folded(func(a Dim) Dim { return a.Bind(names) })
}

// folded is d with each term's arguments made by f, and the terms this
// leaves with every argument known worked out; an anchor and a channel's
// name wait.
func (d Dim) folded(f func(Dim) Dim) Dim {
	terms := d.terms
	d.terms = nil
	for _, t := range terms {
		args := make([]Dim, len(t.args))
		vals := make([]float64, len(t.args))
		known := !isAnchor(t.op) && t.name == ""
		for i, a := range t.args {
			args[i] = f(a)
			var ok bool
			vals[i], ok = args[i].Constant()
			known = known && ok
		}
		if t.op == computed.CalcRandom {
			d = d.withRandom(term{factor: t.factor, op: t.op, args: args, random: t.random})
			continue
		}
		if known {
			d.addValue(t.factor * t.op.Apply(vals))
			continue
		}
		if product, scaled := scaledProduct(t.op, args); scaled {
			if sum, ok := d.Add(product.Scale(t.factor), 1); ok {
				d = sum
				continue
			}
		}
		d.terms = append(d.terms, term{factor: t.factor, op: t.op, args: args, anchor: t.anchor, name: t.name})
	}

	return d
}

// scaledProduct is op over args, a product or a quotient whose number is known by now,
// as the other side scaled by it: 100% * sign(1em) is 100%. False for any other.
func scaledProduct(op computed.CalcOp, args []Dim) (Dim, bool) {
	divide := op == computed.CalcDiv
	if op != computed.CalcMul && !divide {
		return Dim{}, false
	}

	left, right := args[0], args[1]
	if factor, ok := right.factor(divide); ok && left.scalesBy(factor) {
		return left.Scale(factor), true
	}
	if factor, ok := left.factor(false); ok && !divide && right.scalesBy(factor) {
		return right.Scale(factor), true
	}

	return Dim{}, false
}

// withRandom is d plus the random() term t, its arguments worked out
// already: what the term folds to (randomFolded) where its number is
// known, the term kept otherwise.
func (d Dim) withRandom(t term) Dim {
	folded, known := randomFolded(t, d.typ)
	if !known {
		d.terms = append(d.terms, t)
		return d
	}
	sum, ok := d.Add(folded.Scale(t.factor), 1)
	if !ok {
		d.terms = append(d.terms, t)
		return d
	}

	return sum
}

// Simplified is d with each function worked out whose arguments are
// known but for a percentage of nothing, as Chrome works
// hypot(0% + 3px, 0% + 4px) out to calc(5px); a trigonometric function,
// whose argument is an angle in another unit, stays. It is the form a
// computed value is written in.
func (d Dim) Simplified() Dim {
	var kept []term
	for _, t := range d.terms {
		if (t.op == computed.CalcMin || t.op == computed.CalcMax) && len(t.args) == 1 {
			// the least or the most of one value is that value
			only := t.args[0].Simplified()
			d.Pct += t.factor * only.Pct
			d.addValue(t.factor * only.Value())
			d.pct = d.pct || only.pct
			for _, inner := range only.terms {
				inner.factor *= t.factor
				kept = append(kept, inner)
			}
			continue
		}
		vals, known := knownArgs(t)
		if !known || !foldable(t.op) {
			kept = append(kept, t)
			continue
		}
		d.addValue(t.factor * t.op.Apply(vals))
		d.pct = true
	}
	d.terms = kept

	return d
}

// Percentage is d worked out as one percentage, false where it holds anything else at
// any depth. Chrome works min(10%, 20%) or abs(10%) out alone, and leaves it beside a
// length.
func (d Dim) Percentage() (float64, bool) {
	if !d.pct || d.Value() != 0 {
		return 0, false
	}

	sum := d.Pct
	for _, t := range d.terms {
		if !keepsLength(t.op) {
			return 0, false
		}
		percents := make([]float64, len(t.args))
		for i, arg := range t.args {
			percent, whole := arg.Percentage()
			if !whole {
				return 0, false
			}
			percents[i] = percent
		}
		sum += t.factor * t.op.Apply(percents)
	}

	return sum, true
}

// knownArgs are the values of a function's arguments, known when none
// holds a function or a percentage of anything.
func knownArgs(t term) ([]float64, bool) {
	vals := make([]float64, len(t.args))
	for i, a := range t.args {
		if len(a.terms) > 0 || a.Pct != 0 || !a.pct {
			return nil, false
		}
		vals[i] = a.Value()
	}

	return vals, true
}

// foldable reports a function worked out on its arguments' values as they
// are: not the trigonometric ones, which read their angle in radians, nor
// an anchor.
func foldable(op computed.CalcOp) bool {
	switch op {
	case computed.CalcMin, computed.CalcMax, computed.CalcClamp, computed.CalcHypot, computed.CalcAbs, computed.CalcSign,
		computed.CalcMod,
		computed.CalcRem,
		computed.CalcRoundNearest, computed.CalcRoundUp, computed.CalcRoundDown, computed.CalcRoundToZero, computed.CalcPow,
		computed.CalcSqrt, computed.CalcExp, computed.CalcLog:
		return true
	case computed.CalcPush, computed.CalcScale, computed.CalcSum, computed.CalcMul, computed.CalcDiv, computed.CalcSin,
		computed.CalcCos,
		computed.CalcTan, computed.CalcAsin, computed.CalcAcos, computed.CalcAtan, computed.CalcAtan2, computed.CalcAnchor,
		computed.CalcAnchorSize, computed.CalcRandom:
	}

	return false
}

// Steps adds to steps those that leave d's value on the stack of a
// computed.Calc, as layout reads it: d absolute, with its terms left.
func (d Dim) Steps(steps []computed.CalcStep) []computed.CalcStep {
	summed := 0
	if v := d.Value(); v != 0 || d.Pct != 0 || len(d.terms) == 0 {
		steps = append(steps, computed.CalcStep{Op: computed.CalcPush, Px: v, Percent: d.Pct})
		summed++
	}
	for _, t := range d.terms {
		if t.op == computed.CalcRandom {
			// a random() left with its key waits for an element layout
			// never meets: it counts for nothing
			steps = append(steps, computed.CalcStep{Op: computed.CalcPush})
			summed++
			continue
		}
		for _, a := range t.args {
			steps = a.Steps(steps)
		}
		steps = append(steps, computed.CalcStep{Op: t.op, N: len(t.args), Anchor: t.anchor})
		if t.factor != 1 {
			steps = append(steps, computed.CalcStep{Op: computed.CalcScale, Px: t.factor})
		}
		summed++
	}
	if summed > 1 {
		steps = append(steps, computed.CalcStep{Op: computed.CalcSum, N: summed})
	}

	return steps
}
