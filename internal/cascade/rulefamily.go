package cascade

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// resolveRuleList is s on the element, each value by each: a repeat() of a
// number of times written out that many times, a repeat(auto, …) the auto
// run, the values after it trailing.
func resolveRuleList[S any, T comparable](
	x *ctx,
	s values.RuleList[S],
	each func(x *ctx, s S) T,
) computed.RuleList[T] {
	var l computed.RuleList[T]
	for _, entry := range s.Entries {
		if !entry.Repeat {
			l = appendRule(l, each(x, entry.Values[0]))

			continue
		}
		values := make([]T, 0, len(entry.Values))
		for _, v := range entry.Values {
			values = append(values, each(x, v))
		}

		switch {
		case entry.Auto:
			l.Auto = values
		default:
			times := int(x.resolveNumber(entry.Times))
			for range times {
				for _, value := range values {
					l = appendRule(l, value)
				}
			}
		}
	}

	return l
}

// resolveRuleColour is a rule colour on the element, currentcolor the
// element's colour.
func (x *ctx) resolveRuleColour(s values.ColourValue) color.Color {
	return x.resolveColour(s, x.c.Color).c
}

// resolveRuleInset is s on the element.
func (x *ctx) resolveRuleInset(s values.RuleInset) computed.RuleInset {
	if s.OverlapJoin {
		return computed.RuleInset{OverlapJoin: true}
	}

	return computed.RuleInset{Length: x.resolveLength(s.Length)}
}

// ruleWidthList is a gap rule's width longhand: its first value described as
// a width, the whole list value by value.
func ruleWidthList(
	first func(*computed.Computed) *float32,
	list func(*computed.Computed) *computed.RuleList[float32],
) engineProp {
	head := describedOn(first, (*ctx).resolveWidth, widths).engine()

	return movingRuleList(head, list, first, (*ctx).resolveWidth, widths)
}

// ruleColourList is a gap rule's colour longhand: its first value described
// as a colour that may be currentcolor, marked by f, the whole list value by
// value.
func ruleColourList(
	f computed.CurrentColorFields,
	first func(*computed.Computed) *color.Color,
	list func(*computed.Computed) *computed.RuleList[color.Color],
) engineProp {
	head := describedCurrentColor(f, first).engine()

	return movingRuleList(head, list, first, (*ctx).resolveRuleColour, colors)
}

// movingRuleList is the longhand of a gap rule list: first, the described
// prop of its first value, the one a rule is drawn with, placed from the
// list read, and the whole list, each value resolved
// by resolveEach and kept to the range of how, which transitions and animations move by how.
// Two lists of one value each move as first does.
func movingRuleList[S any, T comparable](
	first engineProp,
	list func(*computed.Computed) *computed.RuleList[T],
	firstOf func(*computed.Computed) *T,
	resolveEach func(x *ctx, s S) T,
	how interp[T],
) engineProp {
	lists := ruleLists(how)
	resolveWithin := func(x *ctx, s S) T {
		return how.within(resolveEach(x, s))
	}
	whole := func(c *computed.Computed) computed.RuleList[T] {
		return list(c).Or(*firstOf(c))
	}
	put := func(dst *computed.Computed, l computed.RuleList[T]) {
		*list(dst) = l
		*firstOf(dst) = l.First()
		dst.CurrentColor &^= first.anim.current
	}
	single := func(a, b *computed.Computed) bool {
		return len(whole(a).Leading) == 1 && len(whole(b).Leading) == 1 &&
			len(whole(a).Auto) == 0 && len(whole(b).Auto) == 0
	}

	moves := first.anim
	if first.anim.layer != nil {
		moves.layer = func(dst, under, a, b *computed.Computed, t float32, c composite) bool {
			if !single(a, b) || !single(under, under) {
				return false
			}
			*list(dst) = computed.RuleList[T]{}
			return first.anim.layer(dst, under, a, b, t, c)
		}
	}
	moves.lerp = func(dst, a, b *computed.Computed, t float32) bool {
		if single(a, b) {
			*list(dst) = computed.RuleList[T]{}
			return first.anim.lerp(dst, a, b, t)
		}
		l, ok := lists.lerp(whole(a), whole(b), t)
		if ok {
			put(dst, l)
		}
		return ok
	}
	moves.equal = func(a, b *computed.Computed) bool {
		return lists.equal(whole(a), whole(b))
	}
	moves.add = func(dst, a, b *computed.Computed, accumulate bool) bool {
		if single(a, b) {
			*list(dst) = computed.RuleList[T]{}
			return first.anim.add != nil && first.anim.add(dst, a, b, accumulate)
		}
		l, ok := lists.add(whole(a), whole(b), accumulate)
		if ok {
			put(dst, l)
		}
		return ok
	}

	inherit := func(dst, src *computed.Computed) {
		first.inherit(dst, src)
		*list(dst) = *list(src)
	}
	place := func(x *ctx, specified values.RuleList[S]) {
		first.place(x, specified.First)
		*list(x.c) = resolveRuleList(x, specified, resolveWithin)
	}

	return engineProp{
		inherit: inherit,
		anim:    moves,
		place:   placing(place),
		settle:  settlesTo[values.RuleList[S]],
	}
}

// appendRule is l with value after its last: before or after its auto
// repeat, as l has one yet.
func appendRule[T comparable](l computed.RuleList[T], value T) computed.RuleList[T] {
	if len(l.Auto) > 0 {
		l.Trailing = append(l.Trailing, value)
		return l
	}
	l.Leading = append(l.Leading, value)
	return l
}

// ruleLists interpolates and adds gap rule lists value by value, each
// value by each and kept to its range.
func ruleLists[T comparable](each interp[T]) interp[computed.RuleList[T]] {
	lists := interp[computed.RuleList[T]]{
		lerp: func(a, b computed.RuleList[T], t float32) (computed.RuleList[T], bool) {
			return pairRuleLists(a, b, func(p, q T) (T, bool) {
				return each.kept(p, q, t)
			})
		},
		equal: computed.RuleList[T].Equal,
	}
	if each.add != nil {
		lists.add = func(a, b computed.RuleList[T], accumulate bool) (computed.RuleList[T], bool) {
			return pairRuleLists(a, b, func(p, q T) (T, bool) {
				sum, ok := each.add(p, q, accumulate)

				return each.within(sum), ok
			})
		}
	}
	return lists
}

// pairRuleLists combines a's values with b's, one by one: false where
// one has a repeat(auto, …) and the other not, or where the values
// before or after it are not as many in both.
func pairRuleLists[T comparable](
	a, b computed.RuleList[T],
	combine func(p, q T) (T, bool),
) (computed.RuleList[T], bool) {
	aAuto := len(a.Auto) > 0
	bAuto := len(b.Auto) > 0
	if aAuto != bAuto {
		return computed.RuleList[T]{}, false
	}
	if !aAuto {
		leading, ok := pairCycled(a.Leading, b.Leading, combine)
		return computed.RuleList[T]{Leading: leading}, ok
	}
	if len(a.Leading) != len(b.Leading) || len(a.Trailing) != len(b.Trailing) {
		return computed.RuleList[T]{}, false
	}

	leading, leadingOK := pairCycled(a.Leading, b.Leading, combine)
	auto, autoOK := pairCycled(a.Auto, b.Auto, combine)
	trailing, trailingOK := pairCycled(a.Trailing, b.Trailing, combine)
	out := computed.RuleList[T]{Leading: leading, Auto: auto, Trailing: trailing}
	return out, leadingOK && autoOK && trailingOK
}

// pairCycled combines a's values with b's, both repeated to the least
// common multiple of their lengths; nil where both are empty.
func pairCycled[T any](a, b []T, combine func(p, q T) (T, bool)) ([]T, bool) {
	if len(a) == 0 || len(b) == 0 {
		return nil, len(a) == len(b)
	}
	out := make([]T, lcm(len(a), len(b)))
	for i := range out {
		v, ok := combine(a[i%len(a)], b[i%len(b)])
		if !ok {
			return nil, false
		}
		out[i] = v
	}
	return out, true
}

// ruleInsetField is one inset longhand, read from the field get finds.
func ruleInsetField(get func(*computed.Computed) *computed.RuleInset) engineProp {
	return describedOn(get, (*ctx).resolveRuleInset, insets).engine()
}

// insets interpolate as lengths; overlap-join flips halfway.
//
//nolint:gochecknoglobals // an interpolation, fixed
var insets = interp[computed.RuleInset]{
	lerp: func(a, b computed.RuleInset, t float32) (computed.RuleInset, bool) {
		if a.OverlapJoin || b.OverlapJoin {
			return a, false
		}
		l, ok := anyLength.lerp(a.Length, b.Length, t)
		return computed.RuleInset{Length: l}, ok
	},
	equal: same[computed.RuleInset],
	add: func(a, b computed.RuleInset, accumulate bool) (computed.RuleInset, bool) {
		if a.OverlapJoin || b.OverlapJoin {
			return a, false
		}
		l, ok := anyLength.add(a.Length, b.Length, accumulate)
		return computed.RuleInset{Length: l}, ok
	},
}
