package css

import (
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

// The gap rules' lists of widths and colours as transitions and
// animations move them (CSS Gaps): each repeat() of a number of times
// written out, both lists repeated to the least common multiple of their
// lengths, then moved value by value. With a repeat(auto, …) in both,
// the values before it and after it must be as many in each, and the
// auto repeats' own go to their least common multiple; a list with one
// and a list without flip halfway.

var (
	_ = writes(propColumnRuleWidth, ruleWidthsText(columnRuleWidths, columnRuleWidth, columnRuleStyle), whileMoving)
	_ = writes(propRowRuleWidth, ruleWidthsText(rowRuleWidths, rowRuleWidth, rowRuleStyle), whileMoving)
	_ = writes("column-rule-color", ruleListText(columnRuleColors, columnRuleColor, colourText), whileMoving)
	_ = writes("row-rule-color", ruleListText(rowRuleColors, rowRuleColor, colourText), whileMoving)
)

func columnRuleWidths(c *computed.Computed) *computed.RuleList[float32] { return &c.ColumnRuleWidths }

func rowRuleWidths(c *computed.Computed) *computed.RuleList[float32] { return &c.RowRuleWidths }

func columnRuleColors(c *computed.Computed) *computed.RuleList[color.Color] {
	return &c.ColumnRuleColors
}

func rowRuleColors(c *computed.Computed) *computed.RuleList[color.Color] { return &c.RowRuleColors }

func columnRuleWidth(c *computed.Computed) *float32 { return &c.ColumnRuleWidth }

func rowRuleWidth(c *computed.Computed) *float32 { return &c.RowRuleWidth }

func columnRuleColor(c *computed.Computed) *color.Color { return &c.ColumnRuleColor }

func rowRuleColor(c *computed.Computed) *color.Color { return &c.RowRuleColor }

func ruleWidthOf(x *ctx, c Component) float32 { return borderWidthOf(x, []Component{c}) }

func ruleColorOf(x *ctx, c Component) color.Color { return x.color(c) }

func columnRuleStyle(c *computed.Computed) computed.BorderStyle { return c.ColumnRuleStyle }

func rowRuleStyle(c *computed.Computed) computed.BorderStyle { return c.RowRuleStyle }

func widthText(w float32) string { return decimal(w) + "px" }

// snappedWidthText is a rule's width snapped as Chrome snaps a border's:
// towards zero to a whole point, a width under one point one, as on a
// display of a pixel a point.
func snappedWidthText(w float32) string {
	var points *measures
	snapped := points.snap(w, true)
	return widthText(snapped)
}

// ruleWidthsText writes the rules' widths list reads, snapped where the
// rules have a style, as Chrome snaps them, and as they move where they
// have none.
func ruleWidthsText(
	list func(*computed.Computed) *computed.RuleList[float32],
	firstOf func(*computed.Computed) *float32,
	styleOf func(*computed.Computed) computed.BorderStyle,
) func(s *computed.Computed) string {
	snapped := ruleListText(list, firstOf, snappedWidthText)
	moving := ruleListText(list, firstOf, widthText)
	return func(s *computed.Computed) string {
		if styleOf(s) == computed.BorderNone {
			return moving(s)
		}
		return snapped(s)
	}
}

func colourText(c color.Color) string {
	write := colourOf(func(*computed.Computed) color.Color { return c })
	return write(nil)
}

// movingRuleList is the longhand of a gap rule list: first, the prop of its
// first value, the one a rule is drawn with, and the whole list, read
// value by value by each, which transitions and animations move by how.
// Two lists of one value each move as first does.
func movingRuleList[T comparable](
	first prop,
	list func(*computed.Computed) *computed.RuleList[T],
	firstOf func(*computed.Computed) *T,
	each func(x *ctx, c Component) T,
	how interp[T],
) prop {
	lists := ruleLists(how)
	whole := func(c *computed.Computed) computed.RuleList[T] {
		return wholeList(*list(c), *firstOf(c))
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

	return prop{
		set: func(x *ctx, v []Component) {
			first.set(x, v)
			*list(x.c) = ruleListOf(x, v, each)
		},
		inherit: func(dst, src *computed.Computed) {
			first.inherit(dst, src)
			*list(dst) = *list(src)
		},
		anim: moves,
	}
}

// wholeList is l, or the list of first alone where l is empty.
func wholeList[T comparable](l computed.RuleList[T], first T) computed.RuleList[T] {
	if l.Empty() {
		return computed.RuleList[T]{Leading: []T{first}}
	}
	return l
}

// ruleListOf reads a gap rule list, each value by each, a repeat() of a
// number of times written out that many times.
func ruleListOf[T comparable](x *ctx, v []Component, each func(x *ctx, c Component) T) computed.RuleList[T] {
	var l computed.RuleList[T]
	for _, part := range splitOn(items(v), isComma) {
		if len(part) != 1 {
			continue
		}
		if !isRepeat(part[0]) {
			l = appendRule(l, each(x, part[0]))
			continue
		}

		r, err := splitRepeat(part[0])
		if err != nil {
			continue
		}
		values := make([]T, 0, len(r.entries))
		for _, entry := range r.entries {
			values = append(values, each(x, entry[0]))
		}
		if r.auto {
			l.Auto = values
			continue
		}
		times := int(x.num(r.count))
		for range times {
			for _, value := range values {
				l = appendRule(l, value)
			}
		}
	}
	return l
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
// value by each.
func ruleLists[T comparable](each interp[T]) interp[computed.RuleList[T]] {
	lists := interp[computed.RuleList[T]]{
		lerp: func(a, b computed.RuleList[T], t float32) (computed.RuleList[T], bool) {
			return pairRuleLists(a, b, func(p, q T) (T, bool) {
				return each.lerp(p, q, t)
			})
		},
		equal: computed.RuleList[T].Equal,
	}
	if each.add != nil {
		lists.add = func(a, b computed.RuleList[T], accumulate bool) (computed.RuleList[T], bool) {
			return pairRuleLists(a, b, func(p, q T) (T, bool) {
				return each.add(p, q, accumulate)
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

// ruleListText writes the gap rule list list reads, or the list of the
// first value alone, each value by write, a repeat(auto, …) as one.
func ruleListText[T comparable](
	list func(*computed.Computed) *computed.RuleList[T],
	firstOf func(*computed.Computed) *T,
	write func(T) string,
) func(s *computed.Computed) string {
	return func(s *computed.Computed) string {
		l := wholeList(*list(s), *firstOf(s))
		parts := writtenEach(l.Leading, write)
		if len(l.Auto) > 0 {
			auto := writtenEach(l.Auto, write)
			parts = append(parts, kwRepeat+"(auto, "+strings.Join(auto, ", ")+")")
		}
		parts = append(parts, writtenEach(l.Trailing, write)...)
		return strings.Join(parts, ", ")
	}
}

func writtenEach[T any](values []T, write func(T) string) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = write(v)
	}
	return out
}
